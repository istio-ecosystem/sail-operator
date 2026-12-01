//go:build integration

// Copyright Istio Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package integration

import (
	"context"
	"time"

	v1 "github.com/istio-ecosystem/sail-operator/api/v1"
	"github.com/istio-ecosystem/sail-operator/pkg/istioversion"
	. "github.com/istio-ecosystem/sail-operator/pkg/test/util/ginkgo"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// This suite runs against a real API server and the real Helm chart manager, which is the
// point of it: the resources the charts create come back carrying everything the API server
// defaulted and everything Helm stamped on them, and none of that is in the rendered
// manifest. A fake client defaults nothing, so it cannot tell a converged control plane
// from a drifted one.
var _ = Describe("IstioRevision Helm chart reconciliation", Label("istiorevision"), Ordered, func() {
	SetDefaultEventuallyPollingInterval(time.Second)
	SetDefaultEventuallyTimeout(30 * time.Second)

	ctx := context.Background()

	istioNamespace := "chart-apply-test"
	revName := "chart-apply"
	revKey := client.ObjectKey{Name: revName}
	istiodKey := client.ObjectKey{Name: "istiod-" + revName, Namespace: istioNamespace}
	namespace := &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: istioNamespace}}

	rev := &v1.IstioRevision{
		ObjectMeta: metav1.ObjectMeta{Name: revName},
		Spec: v1.IstioRevisionSpec{
			Version:   istioversion.Default,
			Namespace: istioNamespace,
			Values: &v1.Values{
				Revision: new(revName),
				Global:   &v1.GlobalConfig{IstioNamespace: new(istioNamespace)},
			},
		},
	}

	BeforeAll(func() {
		Step("Creating the Namespace to perform the tests")
		Expect(k8sClient.Create(ctx, namespace)).To(Succeed())

		Step("Creating the IstioRevision")
		Expect(k8sClient.Create(ctx, rev)).To(Succeed())
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, istiodKey, &appsv1.Deployment{})).To(Succeed())
		}).Should(Succeed(), "istiod Deployment was not created")
	})

	AfterAll(func() {
		deleteAllIstioRevisions(ctx)
		Step("Deleting the Namespace to perform the tests")
		Expect(k8sClient.Delete(ctx, namespace)).To(Succeed())
	})

	It("doesn't re-apply the charts when nothing changed", func() {
		waitForInFlightReconcileToFinish()

		// Reconciliations keep arriving from the watches this controller has on the
		// resources the charts own; none of them can change what the charts render.
		expectNoChartApply(func() {
			forceReconcile(ctx, revKey)
			waitForInFlightReconcileToFinish()
		})
	})

	It("doesn't re-apply the charts on workload churn", func() {
		waitForInFlightReconcileToFinish()

		expectNoChartApply(func() {
			pod := createPod(ctx, "churn-pod", istioNamespace, map[string]string{"istio.io/rev": revName})
			expectCondition(ctx, revName, v1.IstioRevisionConditionInUse, metav1.ConditionTrue)
			deletePod(ctx, pod)
			waitForInFlightReconcileToFinish()
		})
	})

	It("re-applies the charts when the spec changes", func() {
		waitForInFlightReconcileToFinish()
		before := chartApplies.count()

		Step("Changing the revision's values")
		Eventually(func(g Gomega) {
			latest := &v1.IstioRevision{}
			g.Expect(k8sClient.Get(ctx, revKey, latest)).To(Succeed())
			latest.Spec.Values.MeshConfig = &v1.MeshConfig{TrustDomain: new("example.com")}
			g.Expect(k8sClient.Update(ctx, latest)).To(Succeed())
		}).Should(Succeed())

		Eventually(func(g Gomega) {
			g.Expect(chartApplies.count()).To(BeNumerically(">", before))
		}).Should(Succeed(), "a spec change must re-render and re-apply the charts")
	})

	It("restores a deleted chart-owned resource", func() {
		waitForInFlightReconcileToFinish()

		Step("Deleting the istiod Service")
		service := &corev1.Service{}
		serviceKey := client.ObjectKey{Name: "istiod-" + revName, Namespace: istioNamespace}
		Expect(k8sClient.Get(ctx, serviceKey, service)).To(Succeed())
		Expect(k8sClient.Delete(ctx, service)).To(Succeed())

		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, serviceKey, &corev1.Service{})).To(Succeed())
		}).Should(Succeed(), "a deleted chart-owned resource must be recreated")
	})

	It("restores an edited chart-owned resource", func() {
		waitForInFlightReconcileToFinish()

		// A ConfigMap has no generation and no status of its own, so nothing about this
		// edit is visible to a filter that watches metadata.generation. It also happens to
		// hold the mesh configuration, which makes it the edit that matters most.
		Step("Editing the istiod ConfigMap")
		configMapKey := client.ObjectKey{Name: "istio-" + revName, Namespace: istioNamespace}
		configMap := &corev1.ConfigMap{}
		Expect(k8sClient.Get(ctx, configMapKey, configMap)).To(Succeed())
		original := configMap.Data["mesh"]
		configMap.Data["mesh"] = "trustDomain: tampered.example.com\n"
		Expect(k8sClient.Update(ctx, configMap)).To(Succeed())

		Eventually(func(g Gomega) {
			latest := &corev1.ConfigMap{}
			g.Expect(k8sClient.Get(ctx, configMapKey, latest)).To(Succeed())
			g.Expect(latest.Data["mesh"]).To(Equal(original))
		}).Should(Succeed(), "an edited chart-owned resource must be restored")
	})

	It("restores an edited chart-owned Deployment", func() {
		waitForInFlightReconcileToFinish()

		// The image, not the replica count: the chart renders spec.replicas only when
		// autoscaling is off, so with the default values Helm does not manage it and an
		// out-of-band scale is not drift at all.
		Step("Changing the istiod image out of band")
		istiod := &appsv1.Deployment{}
		Expect(k8sClient.Get(ctx, istiodKey, istiod)).To(Succeed())
		original := istiod.Spec.Template.Spec.Containers[0].Image
		istiod.Spec.Template.Spec.Containers[0].Image = "example.com/tampered:latest"
		Expect(k8sClient.Update(ctx, istiod)).To(Succeed())

		Eventually(func(g Gomega) {
			latest := &appsv1.Deployment{}
			g.Expect(k8sClient.Get(ctx, istiodKey, latest)).To(Succeed())
			g.Expect(latest.Spec.Template.Spec.Containers[0].Image).To(Equal(original))
		}).Should(Succeed(), "an edited chart-owned Deployment must be restored")
	})

	It("settles instead of re-applying forever", func() {
		// Every apply writes to the resources the charts own, and those writes come back as
		// events that mark the revision again. That has to converge: one apply that changes
		// nothing, and then quiet. If it does not, the controller sits in a loop rendering
		// and applying the charts at full speed.
		Eventually(func(g Gomega) {
			before := chartApplies.count()
			time.Sleep(5 * time.Second)
			g.Expect(chartApplies.count()).To(Equal(before))
		}).WithTimeout(90*time.Second).Should(Succeed(), "chart applies never settled")
	})
})

// expectNoChartApply asserts that the action, and the reconciliations it triggers, perform
// no Helm render or apply.
func expectNoChartApply(action func()) {
	before := chartApplies.count()

	action()

	Consistently(func(g Gomega) {
		g.Expect(chartApplies.count()).To(Equal(before))
	}, 5*time.Second).Should(Succeed(), "the Helm charts were applied when they shouldn't have been")
}

// forceReconcile triggers a reconciliation without changing anything that determines the
// rendered charts, the way a watch on an unrelated resource would.
func forceReconcile(ctx context.Context, key client.ObjectKey) {
	Eventually(func(g Gomega) {
		latest := &v1.IstioRevision{}
		g.Expect(k8sClient.Get(ctx, key, latest)).To(Succeed())
		if latest.Labels == nil {
			latest.Labels = map[string]string{}
		}
		latest.Labels["test.sailoperator.io/nudge"] = metav1.Now().Format("150405.000000000")
		g.Expect(k8sClient.Update(ctx, latest)).To(Succeed())
	}).Should(Succeed())
}
