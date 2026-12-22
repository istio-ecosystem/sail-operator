//go:build e2e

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

package library

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/istio-ecosystem/sail-operator/chart"
	"github.com/istio-ecosystem/sail-operator/pkg/install"
	"github.com/istio-ecosystem/sail-operator/pkg/istioversion"
	. "github.com/istio-ecosystem/sail-operator/pkg/test/util/ginkgo"
	"github.com/istio-ecosystem/sail-operator/resources"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/yaml"
)

const (
	testCRDName = "virtualservices.networking.istio.io"
)

var crdGVR = schema.GroupVersionResource{
	Group:    "apiextensions.k8s.io",
	Version:  "v1",
	Resource: "customresourcedefinitions",
}

func loadCRDFromChart(name string) *unstructured.Unstructured {
	entries, err := fs.ReadDir(chart.CRDsFS, ".")
	Expect(err).NotTo(HaveOccurred())

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".yaml") {
			continue
		}
		data, err := fs.ReadFile(chart.CRDsFS, entry.Name())
		Expect(err).NotTo(HaveOccurred())

		var obj unstructured.Unstructured
		Expect(yaml.Unmarshal(data, &obj.Object)).To(Succeed())
		if obj.GetName() == name {
			return &obj
		}
	}
	Fail(fmt.Sprintf("CRD %s not found in chart", name))
	return nil
}

func findCRDInfo(crds []install.CRDInfo, name string) *install.CRDInfo {
	for i := range crds {
		if crds[i].Name == name {
			return &crds[i]
		}
	}
	return nil
}

func forEachChartCRD(fn func(obj *unstructured.Unstructured)) {
	entries, err := fs.ReadDir(chart.CRDsFS, ".")
	Expect(err).NotTo(HaveOccurred())

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".yaml") {
			continue
		}
		data, err := fs.ReadFile(chart.CRDsFS, entry.Name())
		Expect(err).NotTo(HaveOccurred())

		var obj unstructured.Unstructured
		if err := yaml.Unmarshal(data, &obj.Object); err != nil {
			continue
		}
		if obj.GetName() == "" {
			continue
		}
		group, _, _ := unstructured.NestedString(obj.Object, "spec", "group")
		if !strings.HasSuffix(group, ".istio.io") {
			continue
		}
		fn(&obj)
	}
}

func deleteAllIstioCRDs(ctx context.Context) {
	var names []string
	forEachChartCRD(func(obj *unstructured.Unstructured) {
		names = append(names, obj.GetName())
	})

	// The apiserver's CRD finalizer can hang for minutes if its unpaginated list of a CRD's
	// instances fails with "storage is (re)initializing", so wait until that list succeeds.
	Eventually(func(g Gomega) {
		crds := &apiextensionsv1.CustomResourceDefinitionList{}
		g.Expect(cl.List(ctx, crds)).To(Succeed())
		errs := make([]error, len(crds.Items))
		var wg sync.WaitGroup
		for i, crd := range crds.Items {
			for _, v := range crd.Spec.Versions {
				if v.Storage && slices.Contains(names, crd.Name) {
					gvr := schema.GroupVersionResource{Group: crd.Spec.Group, Version: v.Name, Resource: crd.Spec.Names.Plural}
					wg.Go(func() { _, errs[i] = dynamicClient.Resource(gvr).List(ctx, metav1.ListOptions{}) })
				}
			}
		}
		wg.Wait()
		g.Expect(errors.Join(errs...)).NotTo(HaveOccurred())
	}).Should(Succeed())

	for _, name := range names {
		err := dynamicClient.Resource(crdGVR).Delete(ctx, name, metav1.DeleteOptions{})
		if err != nil && !apierrors.IsNotFound(err) {
			GinkgoWriter.Printf("Warning: failed to delete CRD %s: %v\n", name, err)
		}
	}

	// CRC nodes run close to their memory limit, so the apiextensions finalizer can
	// leave these CRDs Terminating past the suite's 3 minute wait. Leave that
	// finalizer in place so custom resources are deleted with the CRD. A timeout
	// includes the objects that are still present.
	Eventually(func(g Gomega) {
		crds := &apiextensionsv1.CustomResourceDefinitionList{}
		g.Expect(cl.List(ctx, crds)).To(Succeed())
		var still []string
		for _, crd := range crds.Items {
			if !slices.Contains(names, crd.Name) {
				continue
			}
			raw, err := yaml.Marshal(crd)
			g.Expect(err).NotTo(HaveOccurred())
			still = append(still, string(raw))
		}
		g.Expect(still).To(BeEmpty(), "CRDs still exist (may still be terminating):\n%s", strings.Join(still, "---\n"))
	}).WithTimeout(6 * time.Minute).Should(Succeed())
}

// waitForCRDsReady waits until every CRD reported by the library is Established.
// Deleting CRDs whose storage is still initializing can leave them stuck terminating.
func waitForCRDsReady(lib *install.Library) {
	Eventually(func(g Gomega) {
		status := lib.Status()
		g.Expect(status.CRDs).NotTo(BeEmpty())
		g.Expect(status.CRDState).To(Equal(install.CRDManagementStateReady), status.CRDMessage)
	}).Should(Succeed())
}

func createAllIstioCRDs(ctx context.Context) {
	forEachChartCRD(func(obj *unstructured.Unstructured) {
		_, err := dynamicClient.Resource(crdGVR).Create(ctx, obj, metav1.CreateOptions{})
		if err != nil && !apierrors.IsAlreadyExists(err) {
			GinkgoWriter.Printf("Warning: failed to restore CRD %s: %v\n", obj.GetName(), err)
		}
	})
}

var _ = Describe("CRD Ownership", Label("library", "crd-ownership", "crc"), Ordered, func() {
	SetDefaultEventuallyTimeout(3 * time.Minute)
	SetDefaultEventuallyPollingInterval(time.Second)

	ctx := context.Background()

	BeforeAll(func() {
		deleteAllIstioCRDs(ctx)
		Expect(k.CreateNamespace(libraryNamespace)).To(Succeed())
		Success("Created namespace " + libraryNamespace)
	})

	When("OLM-managed CRDs exist before the library starts", func() {
		var lib *install.Library

		BeforeAll(func() {
			crd := loadCRDFromChart(testCRDName)
			labels := crd.GetLabels()
			if labels == nil {
				labels = map[string]string{}
			}
			labels[install.OLMManagedLabel] = "fake-olm"
			crd.SetLabels(labels)

			_, err := dynamicClient.Resource(crdGVR).Create(ctx, crd, metav1.CreateOptions{})
			Expect(err).NotTo(HaveOccurred())
			Success("Created OLM-labeled CRD: " + testCRDName)

			Eventually(func(g Gomega) {
				got, err := dynamicClient.Resource(crdGVR).Get(ctx, testCRDName, metav1.GetOptions{})
				g.Expect(err).NotTo(HaveOccurred())
				conditions, _, _ := unstructured.NestedSlice(got.Object, "status", "conditions")
				for _, c := range conditions {
					cond, ok := c.(map[string]any)
					if !ok {
						continue
					}
					if cond["type"] == "Established" && cond["status"] == "True" {
						return
					}
				}
				g.Expect(false).To(BeTrue(), "CRD not yet Established")
			}).Should(Succeed())
			Success("CRD is Established")

			lib, err = install.New(kubeConfig, resources.FS, chart.CRDsFS)
			Expect(err).NotTo(HaveOccurred())

			_, err = lib.Start(ctx)
			Expect(err).NotTo(HaveOccurred())

			err = lib.Apply(install.Options{
				Namespace:      libraryNamespace,
				Version:        istioversion.Default,
				Revision:       "crdtest",
				ManageCRDs:     true,
				IncludeAllCRDs: true,
			})
			Expect(err).NotTo(HaveOccurred())

			waitForCRDsReady(lib)
			Success("Library reconciled CRDs")
		})

		It("does not overwrite the OLM-managed CRD", func() {
			got, err := dynamicClient.Resource(crdGVR).Get(ctx, testCRDName, metav1.GetOptions{})
			Expect(err).NotTo(HaveOccurred())

			labels := got.GetLabels()
			Expect(labels).To(HaveKey(install.OLMManagedLabel))
			Expect(labels).NotTo(HaveKeyWithValue("app.kubernetes.io/managed-by", "sail-library"))
			Success("OLM CRD labels preserved")
		})

		It("reports OLM CRD as not managed by library", func() {
			info := findCRDInfo(lib.Status().CRDs, testCRDName)
			Expect(info).NotTo(BeNil())
			Expect(info.Managed).To(BeFalse())
			Expect(info.Ready).To(BeTrue())
			Success("OLM CRD reported as unmanaged")
		})

		It("manages other CRDs normally", func() {
			var otherName string
			for _, info := range lib.Status().CRDs {
				if info.Name != testCRDName {
					otherName = info.Name
					break
				}
			}
			Expect(otherName).NotTo(BeEmpty(), "expected at least one non-OLM CRD")
			info := findCRDInfo(lib.Status().CRDs, otherName)
			Expect(info).NotTo(BeNil())
			Expect(info.Managed).To(BeTrue(), "CRD %s should be managed", otherName)
			Success("CRD " + otherName + " is managed by library")
		})

		AfterAll(func() {
			lib.Stop()
			deleteAllIstioCRDs(ctx)
			Success("Cleaned up scenario 1")
		})
	})

	When("library creates CRDs first and then OLM adopts one", func() {
		var lib *install.Library

		BeforeAll(func() {
			var err error
			lib, err = install.New(kubeConfig, resources.FS, chart.CRDsFS)
			Expect(err).NotTo(HaveOccurred())

			_, err = lib.Start(ctx)
			Expect(err).NotTo(HaveOccurred())

			err = lib.Apply(install.Options{
				Namespace:      libraryNamespace,
				Version:        istioversion.Default,
				Revision:       "crdtest",
				ManageCRDs:     true,
				IncludeAllCRDs: true,
			})
			Expect(err).NotTo(HaveOccurred())

			Eventually(func() bool {
				info := findCRDInfo(lib.Status().CRDs, testCRDName)
				return info != nil && info.Managed
			}).Should(BeTrue())
			waitForCRDsReady(lib)
			Success("Library created and manages " + testCRDName)
		})

		It("initially manages the CRD", func() {
			info := findCRDInfo(lib.Status().CRDs, testCRDName)
			Expect(info).NotTo(BeNil())
			Expect(info.Managed).To(BeTrue())
			Success("CRD is initially managed by library")
		})

		It("stops managing the CRD after OLM adopts it", func() {
			patch := []byte(fmt.Sprintf(`{"metadata":{"labels":{%q:"fake-olm"}}}`, install.OLMManagedLabel))
			_, err := dynamicClient.Resource(crdGVR).Patch(ctx, testCRDName, types.MergePatchType, patch, metav1.PatchOptions{})
			Expect(err).NotTo(HaveOccurred())
			Success("Patched CRD with OLM label")

			Eventually(func() bool {
				info := findCRDInfo(lib.Status().CRDs, testCRDName)
				return info != nil && !info.Managed
			}).Should(BeTrue())
			Success("Library stopped managing OLM-adopted CRD")
		})

		AfterAll(func() {
			lib.Stop()
			Success("Cleaned up scenario 2")
		})
	})

	When("OverwriteOLMManagedCRD func allows overwriting", func() {
		var lib *install.Library

		BeforeAll(func() {
			deleteAllIstioCRDs(ctx)

			crd := loadCRDFromChart(testCRDName)
			labels := crd.GetLabels()
			if labels == nil {
				labels = map[string]string{}
			}
			labels[install.OLMManagedLabel] = "fake-olm"
			crd.SetLabels(labels)

			_, err := dynamicClient.Resource(crdGVR).Create(ctx, crd, metav1.CreateOptions{})
			Expect(err).NotTo(HaveOccurred())
			Success("Created OLM-labeled CRD: " + testCRDName)

			Eventually(func(g Gomega) {
				got, err := dynamicClient.Resource(crdGVR).Get(ctx, testCRDName, metav1.GetOptions{})
				g.Expect(err).NotTo(HaveOccurred())
				conditions, _, _ := unstructured.NestedSlice(got.Object, "status", "conditions")
				for _, c := range conditions {
					cond, ok := c.(map[string]any)
					if !ok {
						continue
					}
					if cond["type"] == "Established" && cond["status"] == "True" {
						return
					}
				}
				g.Expect(false).To(BeTrue(), "CRD not yet Established")
			}).Should(Succeed())
			Success("CRD is Established")

			lib, err = install.New(kubeConfig, resources.FS, chart.CRDsFS)
			Expect(err).NotTo(HaveOccurred())

			_, err = lib.Start(ctx)
			Expect(err).NotTo(HaveOccurred())

			err = lib.Apply(install.Options{
				Namespace:      libraryNamespace,
				Version:        istioversion.Default,
				Revision:       "crdtest",
				ManageCRDs:     true,
				IncludeAllCRDs: true,
				OverwriteOLMManagedCRD: func(_ context.Context, _ *apiextensionsv1.CustomResourceDefinition) bool {
					return true
				},
			})
			Expect(err).NotTo(HaveOccurred())

			waitForCRDsReady(lib)
			Success("Library reconciled CRDs with overwrite func")
		})

		It("overwrites the OLM-managed CRD", func() {
			Eventually(func(g Gomega) {
				got, err := dynamicClient.Resource(crdGVR).Get(ctx, testCRDName, metav1.GetOptions{})
				g.Expect(err).NotTo(HaveOccurred())
				labels := got.GetLabels()
				g.Expect(labels).To(HaveKeyWithValue("app.kubernetes.io/managed-by", "sail-library"))
			}).Should(Succeed())
			Success("Library took ownership of OLM CRD")
		})

		It("reports OLM CRD as managed by library", func() {
			Eventually(func() bool {
				info := findCRDInfo(lib.Status().CRDs, testCRDName)
				return info != nil && info.Managed
			}).Should(BeTrue())
			Success("OLM CRD reported as managed")
		})

		AfterAll(func() {
			lib.Stop()
			deleteAllIstioCRDs(ctx)
			Success("Cleaned up scenario 3")
		})
	})

	AfterAll(func() {
		lib, err := install.New(kubeConfig, resources.FS, chart.CRDsFS)
		if err == nil {
			_ = lib.Uninstall(ctx, libraryNamespace, "crdtest")
		}
		deleteAllIstioCRDs(ctx)
		createAllIstioCRDs(ctx)
		k.Delete("namespace", libraryNamespace)
		Success("Final cleanup complete")
	})
})
