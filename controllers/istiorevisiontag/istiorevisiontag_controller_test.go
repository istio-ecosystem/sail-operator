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

package istiorevisiontag

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"

	v1 "github.com/istio-ecosystem/sail-operator/api/v1"
	"github.com/istio-ecosystem/sail-operator/pkg/config"
	"github.com/istio-ecosystem/sail-operator/pkg/scheme"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
)

const revName = "istio-revision"

func TestDetermineInUseCondition(t *testing.T) {
	cfg := newReconcilerTestConfig(t)

	testCases := []struct {
		podLabels           map[string]string
		podAnnotations      map[string]string
		nsLabels            map[string]string
		podPhase            corev1.PodPhase
		enableAllNamespaces bool
		interceptors        interceptor.Funcs
		matchesTag          string
		expectUnknownState  bool
	}{
		// no labels on namespace or pod
		{
			nsLabels:   map[string]string{},
			podLabels:  map[string]string{},
			matchesTag: "",
		},

		// pod annotations only
		{
			podAnnotations: map[string]string{"istio.io/rev": "default"},
		},

		// namespace labels only
		{
			nsLabels:   map[string]string{"istio-injection": "enabled"},
			matchesTag: "default",
		},
		{
			nsLabels:   map[string]string{"istio.io/rev": "default"},
			matchesTag: "default",
		},
		{
			nsLabels:   map[string]string{"istio.io/rev": "my-rev"},
			matchesTag: "my-rev",
		},
		{
			nsLabels:   map[string]string{"istio.io/rev": "default", "istio-injection": "enabled"},
			matchesTag: "default",
		},
		{
			nsLabels:   map[string]string{"istio.io/rev": "my-rev", "istio-injection": "enabled"},
			matchesTag: "default",
		},

		// pod labels only
		{
			podLabels:  map[string]string{"istio.io/rev": "default"},
			matchesTag: "default",
		},
		{
			podLabels:  map[string]string{"istio.io/rev": "my-rev"},
			matchesTag: "my-rev",
		},
		{
			podLabels:  map[string]string{"sidecar.istio.io/inject": "true"},
			matchesTag: "default",
		},
		{
			podLabels:  map[string]string{"sidecar.istio.io/inject": "true", "istio.io/rev": "my-rev"},
			matchesTag: "my-rev",
		},

		// pod succeeded: a terminal pod must not keep the tag in use
		{
			podLabels:  map[string]string{"istio.io/rev": "default"},
			podPhase:   corev1.PodSucceeded,
			matchesTag: "",
		},

		// pod failed: a terminal pod must not keep the tag in use
		{
			podLabels:  map[string]string{"istio.io/rev": "default"},
			podPhase:   corev1.PodFailed,
			matchesTag: "",
		},

		// a terminal pod does not stop an injection-labeled namespace from keeping the tag in use
		{
			nsLabels:   map[string]string{"istio-injection": "enabled"},
			podLabels:  map[string]string{"istio.io/rev": "default"},
			podPhase:   corev1.PodFailed,
			matchesTag: "default",
		},

		// ns and pod labels
		{
			nsLabels:   map[string]string{"istio.io/rev": "my-rev"},
			podLabels:  map[string]string{"sidecar.istio.io/inject": "true"},
			matchesTag: "my-rev",
		},
		{
			nsLabels:   map[string]string{"istio-injection": "enabled"},
			podLabels:  map[string]string{"istio.io/rev": "default"},
			matchesTag: "default",
		},
		{
			nsLabels:   map[string]string{"istio-injection": "enabled"},
			podLabels:  map[string]string{"istio.io/rev": "my-rev"},
			matchesTag: "default",
		},
		{
			nsLabels:   map[string]string{"istio.io/rev": "default"},
			podLabels:  map[string]string{"istio.io/rev": "default"},
			matchesTag: "default",
		},
		{
			nsLabels:   map[string]string{"istio.io/rev": "default"},
			podLabels:  map[string]string{"istio.io/rev": "my-rev"},
			matchesTag: "default",
		},
		{
			nsLabels:   map[string]string{"istio.io/rev": "my-rev"},
			podLabels:  map[string]string{"istio.io/rev": "default"},
			matchesTag: "my-rev",
		},
		{
			nsLabels:   map[string]string{"istio.io/rev": "my-rev"},
			podLabels:  map[string]string{"istio.io/rev": "my-rev"},
			matchesTag: "my-rev",
		},
		{
			nsLabels:   map[string]string{"istio.io/rev": "default", "istio-injection": "enabled"},
			podLabels:  map[string]string{"istio.io/rev": "default"},
			matchesTag: "default",
		},
		{
			nsLabels:   map[string]string{"istio.io/rev": "default", "istio-injection": "enabled"},
			podLabels:  map[string]string{"istio.io/rev": "my-rev"},
			matchesTag: "default",
		},
		{
			nsLabels:   map[string]string{"istio.io/rev": "my-rev", "istio-injection": "enabled"},
			podLabels:  map[string]string{"istio.io/rev": "default"},
			matchesTag: "default",
		},
		{
			nsLabels:   map[string]string{"istio.io/rev": "my-rev", "istio-injection": "enabled"},
			podLabels:  map[string]string{"istio.io/rev": "my-rev"},
			matchesTag: "default",
		},

		// special case: mismatch between pod annotation and label. revision tag controller should only look at label
		{
			podLabels:      map[string]string{"istio.io/rev": revName},
			podAnnotations: map[string]string{"istio.io/rev": "default"},
		},

		// special case: when Values.sidecarInjectorWebhook.enableNamespacesByDefault is true, all pods should match the default revision
		// unless they are in one of the system namespaces ("kube-system","kube-public","kube-node-lease","local-path-storage")
		{
			enableAllNamespaces: true,
			matchesTag:          "default",
		},
		{
			interceptors: interceptor.Funcs{
				List: func(ctx context.Context, client client.WithWatch, list client.ObjectList, opts ...client.ListOption) error {
					return fmt.Errorf("simulated error")
				},
			},
			expectUnknownState: true,
		},
	}

	for _, tagName := range []string{"default", "my-rev"} {
		for _, tc := range testCases {
			nameBuilder := strings.Builder{}
			nameBuilder.WriteString(tagName + ":")
			if len(tc.nsLabels) == 0 && len(tc.podLabels) == 0 {
				nameBuilder.WriteString("no labels")
			}
			if len(tc.nsLabels) > 0 {
				nameBuilder.WriteString("NS:")
				for k, v := range tc.nsLabels {
					nameBuilder.WriteString(k + ":" + v + ",")
				}
			}
			if len(tc.podLabels) > 0 {
				nameBuilder.WriteString("POD:")
				for k, v := range tc.podLabels {
					nameBuilder.WriteString(k + ":" + v + ",")
				}
			}
			if len(tc.podPhase) > 0 {
				nameBuilder.WriteString("Phase:" + string(tc.podPhase) + ",")
			}
			name := strings.TrimSuffix(nameBuilder.String(), ",")

			t.Run(name, func(t *testing.T) {
				g := NewWithT(t)
				rev := &v1.IstioRevision{
					Name: revName,
				}
				if tc.enableAllNamespaces {
					rev.Spec.Values = &v1.Values{
						SidecarInjectorWebhook: &v1.SidecarInjectorConfig{
							EnableNamespacesByDefault: new(true),
						},
					}
				}
				tag := &v1.IstioRevisionTag{
					Name: tagName,
					Spec: v1.IstioRevisionTagSpec{
						TargetRef: v1.TargetReference{
							Kind: "IstioRevision",
							Name: rev.Name,
						},
					},
				}

				namespace := "bookinfo"
				ns := &corev1.Namespace{
					Name:   namespace,
					Labels: tc.nsLabels,
				}

				pod := &corev1.Pod{
					Name:        "some-pod",
					Namespace:   namespace,
					Labels:      tc.podLabels,
					Annotations: tc.podAnnotations,
					Status: corev1.PodStatus{
						Phase: tc.podPhase,
					},
				}

				cl := fake.NewClientBuilder().
					WithScheme(scheme.Scheme).
					WithObjects(rev, tag, ns, pod).
					WithInterceptorFuncs(tc.interceptors).
					Build()

				r := NewReconciler(cfg, cl, scheme.Scheme, nil)

				result, _ := r.determineInUseCondition(context.TODO(), tag)
				g.Expect(result.Type).To(Equal(v1.IstioRevisionTagConditionInUse))

				if tc.expectUnknownState {
					g.Expect(result.Status).To(Equal(metav1.ConditionUnknown))
					g.Expect(result.Reason).To(Equal(v1.IstioRevisionTagReasonUsageCheckFailed))
				} else {
					if tagName == tc.matchesTag {
						g.Expect(result.Status).To(Equal(metav1.ConditionTrue),
							fmt.Sprintf("RevisionTag %s should be in use, but isn't\n"+
								"revisiontag: %s\nexpected revisiontag: %s\nnamespace labels: %+v\npod labels: %+v",
								tagName, tagName, tc.matchesTag, tc.nsLabels, tc.podLabels))
					} else {
						g.Expect(result.Status).To(Equal(metav1.ConditionFalse),
							fmt.Sprintf("RevisionTag %s should not be in use\n"+
								"revisiontag: %s\nexpected revisiontag: %s\nnamespace labels: %+v\npod labels: %+v\n"+
								"message: %s",
								tagName, tagName, tc.matchesTag, tc.nsLabels, tc.podLabels, result.Message))
					}
				}
			})
		}
	}
}

func newReconcilerTestConfig(t *testing.T) config.ReconcilerConfig {
	return config.ReconcilerConfig{
		ResourceFS:              os.DirFS(t.TempDir()),
		Platform:                config.PlatformKubernetes,
		DefaultProfile:          "",
		MaxConcurrentReconciles: 1,
	}
}

func TestMapPodToReconcileRequest(t *testing.T) {
	testCases := []struct {
		name     string
		labels   map[string]string
		phase    corev1.PodPhase
		expected []reconcile.Request
	}{
		{
			name:     "running pod referencing a tag",
			labels:   map[string]string{"istio.io/rev": "my-tag"},
			phase:    corev1.PodRunning,
			expected: []reconcile.Request{{Name: "my-tag"}},
		},
		{
			name:     "terminal pod referencing a tag still enqueues",
			labels:   map[string]string{"istio.io/rev": "my-tag"},
			phase:    corev1.PodFailed,
			expected: []reconcile.Request{{Name: "my-tag"}},
		},
		{
			name:     "pod without istio labels",
			phase:    corev1.PodRunning,
			expected: nil,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			cl := fake.NewClientBuilder().WithScheme(scheme.Scheme).Build()
			r := NewReconciler(newReconcilerTestConfig(t), cl, scheme.Scheme, nil)

			pod := &corev1.Pod{
				Name:      "pod",
				Namespace: "test",
				Labels:    tc.labels,
				Status:    corev1.PodStatus{Phase: tc.phase},
			}

			got := r.mapPodToReconcileRequest(context.Background(), pod)

			g := NewWithT(t)
			g.Expect(got).To(HaveLen(len(tc.expected)))
			g.Expect(got).To(ContainElements(tc.expected))
		})
	}
}

func TestMapOperatorResourceToReconcileRequest(t *testing.T) {
	testCases := []struct {
		name         string
		obj          client.Object
		tags         []v1.IstioRevisionTag
		istios       []v1.Istio
		interceptors interceptor.Funcs
		expected     []reconcile.Request
	}{
		{
			name: "IstioRevision matches tag status.istioRevision",
			obj:  &v1.IstioRevision{ObjectMeta: metav1.ObjectMeta{Name: "rev-1"}},
			tags: []v1.IstioRevisionTag{
				{
					ObjectMeta: metav1.ObjectMeta{Name: "tag-1"},
					Spec:       v1.IstioRevisionTagSpec{TargetRef: v1.TargetReference{Kind: v1.IstioRevisionKind, Name: "rev-1"}},
					Status:     v1.IstioRevisionTagStatus{IstioRevision: "rev-1"},
				},
				{
					ObjectMeta: metav1.ObjectMeta{Name: "tag-other"},
					Spec:       v1.IstioRevisionTagSpec{TargetRef: v1.TargetReference{Kind: v1.IstioRevisionKind, Name: "rev-other"}},
					Status:     v1.IstioRevisionTagStatus{IstioRevision: "rev-other"},
				},
			},
			expected: []reconcile.Request{{Name: "tag-1"}},
		},
		{
			name: "IstioRevision matches unreconciled tag via spec.targetRef",
			obj:  &v1.IstioRevision{ObjectMeta: metav1.ObjectMeta{Name: "rev-2"}},
			tags: []v1.IstioRevisionTag{
				{
					ObjectMeta: metav1.ObjectMeta{Name: "tag-new"},
					Spec:       v1.IstioRevisionTagSpec{TargetRef: v1.TargetReference{Kind: v1.IstioRevisionKind, Name: "rev-2"}},
				},
			},
			expected: []reconcile.Request{{Name: "tag-new"}},
		},
		{
			name: "IstioRevision matches tag with stale status.istioRevision after spec.targetRef change",
			obj:  &v1.IstioRevision{ObjectMeta: metav1.ObjectMeta{Name: "rev-2"}},
			tags: []v1.IstioRevisionTag{
				{
					ObjectMeta: metav1.ObjectMeta{Name: "tag-updated"},
					Spec:       v1.IstioRevisionTagSpec{TargetRef: v1.TargetReference{Kind: v1.IstioRevisionKind, Name: "rev-2"}},
					Status:     v1.IstioRevisionTagStatus{IstioRevision: "rev-1"},
				},
			},
			expected: []reconcile.Request{{Name: "tag-updated"}},
		},
		{
			name: "IstioRevision still matches stale status.istioRevision when targetRef changed",
			obj:  &v1.IstioRevision{ObjectMeta: metav1.ObjectMeta{Name: "rev-1"}},
			tags: []v1.IstioRevisionTag{
				{
					ObjectMeta: metav1.ObjectMeta{Name: "tag-updated"},
					Spec:       v1.IstioRevisionTagSpec{TargetRef: v1.TargetReference{Kind: v1.IstioRevisionKind, Name: "rev-2"}},
					Status:     v1.IstioRevisionTagStatus{IstioRevision: "rev-1"},
				},
			},
			expected: []reconcile.Request{{Name: "tag-updated"}},
		},
		{
			name: "IstioRevision matches tag targeting Istio with stale status.istioRevision",
			obj:  &v1.IstioRevision{ObjectMeta: metav1.ObjectMeta{Name: "rev-2"}},
			istios: []v1.Istio{
				{
					ObjectMeta: metav1.ObjectMeta{Name: "default"},
					Status:     v1.IstioStatus{ActiveRevisionName: "rev-2"},
				},
			},
			tags: []v1.IstioRevisionTag{
				{
					ObjectMeta: metav1.ObjectMeta{Name: "tag-istio"},
					Spec:       v1.IstioRevisionTagSpec{TargetRef: v1.TargetReference{Kind: v1.IstioKind, Name: "default"}},
					Status:     v1.IstioRevisionTagStatus{IstioRevision: "rev-1"},
				},
				{
					ObjectMeta: metav1.ObjectMeta{Name: "tag-missing-istio"},
					Spec:       v1.IstioRevisionTagSpec{TargetRef: v1.TargetReference{Kind: v1.IstioKind, Name: "nonexistent"}},
				},
			},
			expected: []reconcile.Request{{Name: "tag-istio"}},
		},
		{
			name: "Istio update matches tag via spec.targetRef even when status.istioRevision is stale or empty",
			obj: &v1.Istio{
				ObjectMeta: metav1.ObjectMeta{Name: "default"},
				Status:     v1.IstioStatus{ActiveRevisionName: "rev-2"},
			},
			tags: []v1.IstioRevisionTag{
				{
					ObjectMeta: metav1.ObjectMeta{Name: "tag-istio-stale"},
					Spec:       v1.IstioRevisionTagSpec{TargetRef: v1.TargetReference{Kind: v1.IstioKind, Name: "default"}},
					Status:     v1.IstioRevisionTagStatus{IstioRevision: "rev-1"},
				},
				{
					ObjectMeta: metav1.ObjectMeta{Name: "tag-istio-empty"},
					Spec:       v1.IstioRevisionTagSpec{TargetRef: v1.TargetReference{Kind: v1.IstioKind, Name: "default"}},
				},
				{
					ObjectMeta: metav1.ObjectMeta{Name: "tag-rev-matching-status"},
					Spec:       v1.IstioRevisionTagSpec{TargetRef: v1.TargetReference{Kind: v1.IstioRevisionKind, Name: "rev-2"}},
					Status:     v1.IstioRevisionTagStatus{IstioRevision: "rev-2"},
				},
				{
					ObjectMeta: metav1.ObjectMeta{Name: "tag-other-istio"},
					Spec:       v1.IstioRevisionTagSpec{TargetRef: v1.TargetReference{Kind: v1.IstioKind, Name: "other"}},
					Status:     v1.IstioRevisionTagStatus{IstioRevision: "rev-other"},
				},
			},
			expected: []reconcile.Request{
				{Name: "tag-istio-stale"},
				{Name: "tag-istio-empty"},
				{Name: "tag-rev-matching-status"},
			},
		},
		{
			name: "Istio without active revision matches referencing tag but not empty status tags",
			obj:  &v1.Istio{ObjectMeta: metav1.ObjectMeta{Name: "default"}},
			tags: []v1.IstioRevisionTag{
				{
					ObjectMeta: metav1.ObjectMeta{Name: "tag-istio"},
					Spec:       v1.IstioRevisionTagSpec{TargetRef: v1.TargetReference{Kind: v1.IstioKind, Name: "default"}},
				},
				{
					ObjectMeta: metav1.ObjectMeta{Name: "tag-unrelated"},
					Spec:       v1.IstioRevisionTagSpec{TargetRef: v1.TargetReference{Kind: v1.IstioRevisionKind, Name: "rev-1"}},
				},
			},
			expected: []reconcile.Request{{Name: "tag-istio"}},
		},
		{
			name: "unsupported object type returns nil",
			obj:  &corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: "pod", Namespace: "default"}},
			tags: []v1.IstioRevisionTag{
				{
					ObjectMeta: metav1.ObjectMeta{Name: "tag-1"},
					Spec:       v1.IstioRevisionTagSpec{TargetRef: v1.TargetReference{Kind: v1.IstioRevisionKind, Name: "rev-1"}},
				},
			},
			expected: nil,
		},
		{
			name: "list error returns nil",
			obj:  &v1.IstioRevision{ObjectMeta: metav1.ObjectMeta{Name: "rev-1"}},
			interceptors: interceptor.Funcs{
				List: func(ctx context.Context, client client.WithWatch, list client.ObjectList, opts ...client.ListOption) error {
					return fmt.Errorf("simulated list error")
				},
			},
			expected: nil,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			objs := make([]client.Object, 0, len(tc.tags)+len(tc.istios))
			for i := range tc.tags {
				objs = append(objs, &tc.tags[i])
			}
			for i := range tc.istios {
				objs = append(objs, &tc.istios[i])
			}

			cl := fake.NewClientBuilder().
				WithScheme(scheme.Scheme).
				WithObjects(objs...).
				WithInterceptorFuncs(tc.interceptors).
				Build()
			r := NewReconciler(newReconcilerTestConfig(t), cl, scheme.Scheme, nil)

			got := r.mapOperatorResourceToReconcileRequest(context.Background(), tc.obj)

			g := NewWithT(t)
			g.Expect(got).To(HaveLen(len(tc.expected)))
			if len(tc.expected) > 0 {
				g.Expect(got).To(ContainElements(tc.expected))
			}
		})
	}
}

func TestValidation(t *testing.T) {
	testCases := []struct {
		name string
		tag  *v1.IstioRevisionTag
		objs []client.Object

		expectedErrMessage string
	}{
		{
			name: "targetRef not set",
			tag: &v1.IstioRevisionTag{
				Name: "default",
				Spec: v1.IstioRevisionTagSpec{
					TargetRef: v1.TargetReference{},
				},
			},
			expectedErrMessage: "spec.targetRef not set",
		},
		// TODO: add other validation tests
		{
			name: "remote IstioRevision",
			tag: &v1.IstioRevisionTag{
				Name: "default",
				Spec: v1.IstioRevisionTagSpec{
					TargetRef: v1.TargetReference{
						Kind: "IstioRevision",
						Name: revName,
					},
				},
			},
			objs: []client.Object{
				&v1.IstioRevision{
					Name: revName,
					Spec: v1.IstioRevisionSpec{
						Values: &v1.Values{
							Profile: new("remote"),
						},
					},
				},
			},
			expectedErrMessage: "IstioRevisionTag cannot reference a remote IstioRevision",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			g := NewWithT(t)
			cfg := newReconcilerTestConfig(t)

			cl := fake.NewClientBuilder().
				WithScheme(scheme.Scheme).
				WithObjects(append(tc.objs, tc.tag)...).
				Build()

			r := NewReconciler(cfg, cl, scheme.Scheme, nil)

			ctx := context.TODO()
			_, err := r.doReconcile(ctx, tc.tag)
			if tc.expectedErrMessage != "" {
				g.Expect(err).To(HaveOccurred())
				g.Expect(err.Error()).To(ContainSubstring(tc.expectedErrMessage))
			} else {
				g.Expect(err).NotTo(HaveOccurred())
			}
		})
	}
}
