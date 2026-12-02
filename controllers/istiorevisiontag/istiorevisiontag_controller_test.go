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
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
	"testing"
	"testing/fstest"

	v1 "github.com/istio-ecosystem/sail-operator/api/v1"
	"github.com/istio-ecosystem/sail-operator/pkg/chartstate"
	"github.com/istio-ecosystem/sail-operator/pkg/config"
	"github.com/istio-ecosystem/sail-operator/pkg/helm"
	"github.com/istio-ecosystem/sail-operator/pkg/scheme"
	. "github.com/onsi/gomega"
	"helm.sh/helm/v4/pkg/release"
	releasecommon "helm.sh/helm/v4/pkg/release/common"
	releasev1 "helm.sh/helm/v4/pkg/release/v1"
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
			_, _, err := r.doReconcile(ctx, tc.tag)
			if tc.expectedErrMessage != "" {
				g.Expect(err).To(HaveOccurred())
				g.Expect(err.Error()).To(ContainSubstring(tc.expectedErrMessage))
			} else {
				g.Expect(err).NotTo(HaveOccurred())
			}
		})
	}
}

// TestReconcileChartApply covers the decision the reconciler takes about the Helm charts.
func TestReconcileChartApply(t *testing.T) {
	const version = "v1.31.4"

	newTestReconciler := func() (*Reconciler, *v1.IstioRevisionTag, *countingChartReconciler) {
		rev := &v1.IstioRevision{
			ObjectMeta: metav1.ObjectMeta{Name: revName},
			Spec: v1.IstioRevisionSpec{
				Version:   version,
				Namespace: "istio-system",
			},
		}
		tag := &v1.IstioRevisionTag{
			ObjectMeta: metav1.ObjectMeta{Name: "default"},
			Spec: v1.IstioRevisionTagSpec{
				TargetRef: v1.TargetReference{Kind: v1.IstioRevisionKind, Name: revName},
			},
		}
		cfg := config.ReconcilerConfig{
			ResourceFS: fstest.MapFS{
				version + "/charts/revisiontags/Chart.yaml": &fstest.MapFile{Data: []byte("name: revisiontags\n")},
				version + "/charts/base/Chart.yaml":         &fstest.MapFile{Data: []byte("name: base\n")},
			},
			Platform:                config.PlatformKubernetes,
			MaxConcurrentReconciles: 1,
		}
		cl := fake.NewClientBuilder().
			WithScheme(scheme.Scheme).
			WithStatusSubresource(&v1.IstioRevisionTag{}).
			WithObjects(rev, tag, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "istio-system"}}).
			Build()
		chartManager := newCountingChartReconciler()
		return NewReconciler(cfg, cl, scheme.Scheme, chartManager), tag, chartManager
	}

	t.Run("installs on the first reconciliation", func(t *testing.T) {
		g := NewWithT(t)
		r, tag, chartManager := newTestReconciler()

		result, err := r.Reconcile(context.TODO(), tag)

		g.Expect(err).NotTo(HaveOccurred())
		g.Expect(chartManager.installs).To(Equal(2), "revisiontags and base charts")
		g.Expect(result.RequeueAfter).To(Equal(chartstate.DefaultBackstopInterval))
	})

	t.Run("does not install again when nothing changed", func(t *testing.T) {
		g := NewWithT(t)
		r, tag, chartManager := newTestReconciler()

		_, err := r.Reconcile(context.TODO(), tag)
		g.Expect(err).NotTo(HaveOccurred())
		installs := chartManager.installs

		result, err := r.Reconcile(context.TODO(), tag)

		g.Expect(err).NotTo(HaveOccurred())
		g.Expect(chartManager.installs).To(Equal(installs))
		g.Expect(result.RequeueAfter).To(BeNumerically(">", 0))
	})

	t.Run("installs again when a chart-owned resource changed", func(t *testing.T) {
		g := NewWithT(t)
		r, tag, chartManager := newTestReconciler()

		_, err := r.Reconcile(context.TODO(), tag)
		g.Expect(err).NotTo(HaveOccurred())
		installs := chartManager.installs

		r.chartState.MarkDirty(tag.Name)
		_, err = r.Reconcile(context.TODO(), tag)

		g.Expect(err).NotTo(HaveOccurred())
		g.Expect(chartManager.installs).To(BeNumerically(">", installs))
	})

	t.Run("retries after a failed install", func(t *testing.T) {
		g := NewWithT(t)
		r, tag, chartManager := newTestReconciler()
		chartManager.err = errors.New("apiserver is down")

		_, err := r.Reconcile(context.TODO(), tag)
		g.Expect(err).To(HaveOccurred())
		installs := chartManager.installs

		chartManager.err = nil
		_, err = r.Reconcile(context.TODO(), tag)

		g.Expect(err).NotTo(HaveOccurred())
		g.Expect(chartManager.installs).To(BeNumerically(">", installs))
	})

	t.Run("reinstalls a missing release", func(t *testing.T) {
		g := NewWithT(t)
		r, tag, chartManager := newTestReconciler()

		_, err := r.Reconcile(context.TODO(), tag)
		g.Expect(err).NotTo(HaveOccurred())
		installs := chartManager.installs
		chartManager.releases = map[string]bool{}

		_, err = r.Reconcile(context.TODO(), tag)

		g.Expect(err).NotTo(HaveOccurred())
		g.Expect(chartManager.installs).To(BeNumerically(">", installs))
	})
}

type countingChartReconciler struct {
	installs int
	err      error
	status   releasecommon.Status
	releases map[string]bool
}

func newCountingChartReconciler() *countingChartReconciler {
	return &countingChartReconciler{status: releasecommon.StatusDeployed, releases: map[string]bool{}}
}

func (c *countingChartReconciler) UpgradeOrInstallChart(
	_ context.Context, _ fs.FS, _ string, _ helm.Values, namespace, releaseName string, _ *metav1.OwnerReference,
) (release.Releaser, error) {
	if c.err != nil {
		return nil, c.err
	}
	c.installs++
	c.releases[namespace+"/"+releaseName] = true
	return c.release(), nil
}

func (c *countingChartReconciler) UninstallChart(_ context.Context, releaseName, namespace string) (*release.UninstallReleaseResponse, error) {
	delete(c.releases, namespace+"/"+releaseName)
	return &release.UninstallReleaseResponse{}, nil
}

func (c *countingChartReconciler) GetRelease(_ context.Context, namespace, releaseName string) (release.Releaser, error) {
	if !c.releases[namespace+"/"+releaseName] {
		return nil, nil
	}
	return c.release(), nil
}

func (c *countingChartReconciler) release() *releasev1.Release {
	return &releasev1.Release{Info: &releasev1.Info{Status: c.status}}
}
