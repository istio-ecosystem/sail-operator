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

package istiorevision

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
	"github.com/istio-ecosystem/sail-operator/pkg/constants"
	"github.com/istio-ecosystem/sail-operator/pkg/helm"
	"github.com/istio-ecosystem/sail-operator/pkg/istioversion"
	sharedreconcile "github.com/istio-ecosystem/sail-operator/pkg/reconcile"
	"github.com/istio-ecosystem/sail-operator/pkg/reconciler"
	"github.com/istio-ecosystem/sail-operator/pkg/scheme"
	"github.com/istio-ecosystem/sail-operator/pkg/test/podwatch"
	. "github.com/onsi/gomega"
	"helm.sh/helm/v4/pkg/release"
	releasecommon "helm.sh/helm/v4/pkg/release/common"
	releasev1 "helm.sh/helm/v4/pkg/release/v1"
	admissionv1 "k8s.io/api/admissionregistration/v1"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	discoveryv1 "k8s.io/api/discovery/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
)

func TestReconcile(t *testing.T) {
	cfg := newReconcilerTestConfig(t)

	t.Run("returns error for EOL version", func(t *testing.T) {
		rev := &v1.IstioRevision{
			Name: "default",
			Spec: v1.IstioRevisionSpec{
				Version:   "v1.28.10",
				Namespace: "istio-system",
				Values: &v1.Values{
					Global: &v1.GlobalConfig{
						IstioNamespace: new("istio-system"),
					},
				},
			},
		}

		cl := fake.NewClientBuilder().
			WithScheme(scheme.Scheme).
			WithStatusSubresource(&v1.IstioRevision{}).
			WithObjects(rev).
			Build()
		r := NewReconciler(cfg, cl, scheme.Scheme, nil)

		_, err := r.Reconcile(context.TODO(), rev)
		if err == nil {
			t.Errorf("Expected an error, but got nil")
		}

		revKey := types.NamespacedName{Name: rev.Name}
		if err := cl.Get(context.TODO(), revKey, rev); err != nil {
			t.Fatalf("Failed to get IstioRevision: %v", err)
		}

		reconciledCond := rev.Status.GetCondition(v1.IstioRevisionConditionReconciled)
		if reconciledCond.Status != metav1.ConditionFalse {
			t.Errorf("Expected Reconciled condition status to be %q, but got %q", metav1.ConditionFalse, reconciledCond.Status)
		}

		if !strings.Contains(reconciledCond.Message, "is EOL and cannot be installed") {
			t.Errorf("Expected Reconciled condition message to contain %q, but got %q", "is EOL and cannot be installed", reconciledCond.Message)
		}
	})

	t.Run("returns error for unknown version", func(t *testing.T) {
		rev := &v1.IstioRevision{
			Name: "default",
			Spec: v1.IstioRevisionSpec{
				Version:   "my-version",
				Namespace: "istio-system",
				Values: &v1.Values{
					Global: &v1.GlobalConfig{
						IstioNamespace: new("istio-system"),
					},
				},
			},
		}

		cl := fake.NewClientBuilder().
			WithScheme(scheme.Scheme).
			WithStatusSubresource(&v1.IstioRevision{}).
			WithObjects(rev).
			Build()
		r := NewReconciler(cfg, cl, scheme.Scheme, nil)

		_, err := r.Reconcile(context.TODO(), rev)
		if err == nil {
			t.Errorf("Expected an error, but got nil")
		}

		revKey := types.NamespacedName{Name: rev.Name}
		if err := cl.Get(context.TODO(), revKey, rev); err != nil {
			t.Fatalf("Failed to get IstioRevision: %v", err)
		}

		reconciledCond := rev.Status.GetCondition(v1.IstioRevisionConditionReconciled)
		if reconciledCond.Status != metav1.ConditionFalse {
			t.Errorf("Expected Reconciled condition status to be %q, but got %q", metav1.ConditionFalse, reconciledCond.Status)
		}

		if !strings.Contains(reconciledCond.Message, "failed to resolve Istio version") {
			t.Errorf("Expected Reconciled condition message to contain %q, but got %q", "failed to resolve Istio version", reconciledCond.Message)
		}
	})
}

func TestValidate(t *testing.T) {
	cfg := newReconcilerTestConfig(t)

	ns := &corev1.Namespace{
		Name: "istio-system",
	}

	testCases := []struct {
		name         string
		rev          *v1.IstioRevision
		objects      []client.Object
		interceptors interceptor.Funcs
		expectErr    string
	}{
		{
			name: "success",
			rev: &v1.IstioRevision{
				Name: "default",
				Spec: v1.IstioRevisionSpec{
					Version:   istioversion.Default,
					Namespace: "istio-system",
					Values: &v1.Values{
						Global: &v1.GlobalConfig{
							IstioNamespace: new("istio-system"),
						},
					},
				},
			},
			objects:   []client.Object{ns},
			expectErr: "",
		},
		{
			name: "no version",
			rev: &v1.IstioRevision{
				Name: "default",
				Spec: v1.IstioRevisionSpec{
					Namespace: "istio-system",
				},
			},
			objects:   []client.Object{ns},
			expectErr: "version not set",
		},
		{
			name: "no namespace",
			rev: &v1.IstioRevision{
				Name: "default",
				Spec: v1.IstioRevisionSpec{
					Version: istioversion.Default,
				},
			},
			objects:   []client.Object{ns},
			expectErr: "namespace not set",
		},
		{
			name: "namespace not found",
			rev: &v1.IstioRevision{
				Name: "default",
				Spec: v1.IstioRevisionSpec{
					Version:   istioversion.Default,
					Namespace: "istio-system",
					Values: &v1.Values{
						Global: &v1.GlobalConfig{
							IstioNamespace: new("istio-system"),
						},
					},
				},
			},
			objects:   []client.Object{},
			expectErr: `namespace "istio-system" doesn't exist`,
		},
		{
			name: "no values",
			rev: &v1.IstioRevision{
				Name: "default",
				Spec: v1.IstioRevisionSpec{
					Version:   istioversion.Default,
					Namespace: "istio-system",
				},
			},
			objects:   []client.Object{ns},
			expectErr: "values not set",
		},
		{
			name: "invalid istioNamespace",
			rev: &v1.IstioRevision{
				Name: "default",
				Spec: v1.IstioRevisionSpec{
					Version:   istioversion.Default,
					Namespace: "istio-system",
					Values: &v1.Values{
						Global: &v1.GlobalConfig{
							IstioNamespace: new("other-namespace"),
						},
					},
				},
			},
			objects:   []client.Object{ns},
			expectErr: "values.global.istioNamespace does not match namespace",
		},
		{
			name: "invalid revision default",
			rev: &v1.IstioRevision{
				Name: "default",
				Spec: v1.IstioRevisionSpec{
					Version:   istioversion.Default,
					Namespace: "istio-system",
					Values: &v1.Values{
						Revision: new("my-revision"),
						Global: &v1.GlobalConfig{
							IstioNamespace: new("other-namespace"),
						},
					},
				},
			},
			objects:   []client.Object{ns},
			expectErr: `values.revision must be "" when revision name is default`,
		},
		{
			name: "invalid revision non-default",
			rev: &v1.IstioRevision{
				Name: "my-revision",
				Spec: v1.IstioRevisionSpec{
					Version:   istioversion.Default,
					Namespace: "istio-system",
					Values: &v1.Values{
						Revision: new("other-revision"),
						Global: &v1.GlobalConfig{
							IstioNamespace: new("other-namespace"),
						},
					},
				},
			},
			objects:   []client.Object{ns},
			expectErr: `values.revision does not match revision name`,
		},
		{
			name: "tag conflict check fails with transient error",
			rev: &v1.IstioRevision{
				Name: "default",
				Spec: v1.IstioRevisionSpec{
					Version:   istioversion.Default,
					Namespace: "istio-system",
					Values: &v1.Values{
						Global: &v1.GlobalConfig{
							IstioNamespace: new("istio-system"),
						},
					},
				},
			},
			objects: []client.Object{ns},
			interceptors: interceptor.Funcs{
				Get: func(ctx context.Context, cl client.WithWatch, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
					if _, ok := obj.(*v1.IstioRevisionTag); ok {
						return fmt.Errorf("simulated error")
					}
					return cl.Get(ctx, key, obj, opts...)
				},
			},
			expectErr: "simulated error",
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			g := NewWithT(t)
			cl := fake.NewClientBuilder().WithScheme(scheme.Scheme).WithObjects(tc.objects...).WithInterceptorFuncs(tc.interceptors).Build()

			// Create controller reconciler for CRD-specific validations
			reconciler := &Reconciler{
				Client: cl,
				Config: cfg,
			}

			// Run CRD-specific validations (same order as doReconcile)
			var err error
			if err = reconciler.validateRevisionConsistency(tc.rev); err == nil {
				if err = reconciler.validateNoTagConflict(context.TODO(), tc.rev); err == nil {
					// Run general validations
					istiodReconciler := sharedreconcile.NewIstiodReconciler(sharedreconcile.Config{
						ResourceFS:        cfg.ResourceFS,
						Platform:          cfg.Platform,
						DefaultProfile:    cfg.DefaultProfile,
						OperatorNamespace: cfg.OperatorNamespace,
					}, cl)
					err = istiodReconciler.Validate(context.TODO(), tc.rev.Spec.Version, tc.rev.Spec.Namespace, tc.rev.Spec.Values)
				}
			}

			if tc.expectErr == "" {
				g.Expect(err).ToNot(HaveOccurred())
			} else {
				g.Expect(err).To(HaveOccurred())
				g.Expect(err.Error()).To(ContainSubstring(tc.expectErr))
			}
		})
	}
}

func TestMapEndpointSliceToReconcileRequests(t *testing.T) {
	testCases := []struct {
		endpointSlice *discoveryv1.EndpointSlice
		objs          []client.Object
		expected      []reconcile.Request
	}{
		{
			endpointSlice: &discoveryv1.EndpointSlice{
				OwnerReferences: []metav1.OwnerReference{
					{
						APIVersion: v1.GroupVersion.String(),
						Kind:       v1.IstioRevisionKind,
						Name:       "direct-istiorevision-owner",
						Controller: new(true),
					},
				},
			},
			expected: []reconcile.Request{
				{Name: "direct-istiorevision-owner"},
			},
		},
		{
			endpointSlice: &discoveryv1.EndpointSlice{
				Namespace: "istio-system",
				Name:      "endpointslice-1",
				OwnerReferences: []metav1.OwnerReference{
					{
						APIVersion: corev1.SchemeGroupVersion.String(),
						Kind:       "Endpoints",
						Name:       "endpoints-owner",
						Controller: new(true),
					},
				},
			},
			objs: []client.Object{
				// nolint:staticcheck
				&corev1.Endpoints{
					Namespace: "istio-system",
					Name:      "endpoints-owner",
					OwnerReferences: []metav1.OwnerReference{
						{
							APIVersion: v1.GroupVersion.String(),
							Kind:       v1.IstioRevisionKind,
							Name:       "indirect-istiorevision-owner",
							Controller: new(true),
						},
					},
				},
			},
			expected: []reconcile.Request{
				{Name: "indirect-istiorevision-owner"},
			},
		},
		{
			endpointSlice: &discoveryv1.EndpointSlice{
				OwnerReferences: []metav1.OwnerReference{
					{
						APIVersion: v1.GroupVersion.String(),
						Kind:       "SomeOtherKind",
						Name:       "not-istiorevision-owner",
						Controller: new(true),
					},
				},
			},
			expected: nil,
		},
		{
			endpointSlice: &discoveryv1.EndpointSlice{
				OwnerReferences: []metav1.OwnerReference{
					{
						APIVersion: v1.GroupVersion.String(),
						Kind:       v1.IstioRevisionKind,
						Name:       "not-controller-owner",
						Controller: new(false),
					},
				},
			},
			expected: nil,
		},
		{
			endpointSlice: &discoveryv1.EndpointSlice{
				Namespace: "istio-system",
				Name:      "endpointslice-1",
				OwnerReferences: []metav1.OwnerReference{
					{
						APIVersion: corev1.SchemeGroupVersion.String(),
						Kind:       "Endpoints",
						Name:       "endpoints-owner",
						Controller: new(true),
					},
				},
			},
			objs: []client.Object{
				// nolint:staticcheck
				&corev1.Endpoints{
					Namespace: "istio-system",
					Name:      "endpoints-owner",
					OwnerReferences: []metav1.OwnerReference{
						{
							APIVersion: "some-other-group-version",
							Kind:       "some-other-group-kind",
							Name:       "indirect-istiorevision-owner",
							Controller: new(true),
						},
					},
				},
			},
			expected: nil,
		},
		{
			endpointSlice: &discoveryv1.EndpointSlice{
				Namespace: "istio-system",
				Name:      "endpointslice-1",
				OwnerReferences: []metav1.OwnerReference{
					{
						APIVersion: corev1.SchemeGroupVersion.String(),
						Kind:       "Endpoints",
						Name:       "endpoints-owner-does-not-exist",
						Controller: new(true),
					},
				},
			},
			expected: nil,
		},
	}

	for _, tc := range testCases {
		cl := fake.NewClientBuilder().WithScheme(scheme.Scheme).WithObjects(tc.objs...).Build()
		r := NewReconciler(newReconcilerTestConfig(t), cl, scheme.Scheme, nil)

		got := r.mapEndpointSliceToReconcileRequests(context.Background(), tc.endpointSlice)

		g := NewWithT(t)
		g.Expect(got).To(HaveLen(len(tc.expected)))
		g.Expect(got).To(ContainElements(tc.expected))
	}
}

func TestMapPodToReconcileRequest(t *testing.T) {
	testCases := []struct {
		name        string
		labels      map[string]string
		annotations map[string]string
		phase       corev1.PodPhase
		expected    []reconcile.Request
	}{
		{
			name:     "running pod with rev label",
			labels:   map[string]string{"istio.io/rev": "my-rev"},
			phase:    corev1.PodRunning,
			expected: []reconcile.Request{{Name: "my-rev"}},
		},
		{
			name:        "running pod with injected rev annotation",
			annotations: map[string]string{"istio.io/rev": "my-rev"},
			phase:       corev1.PodRunning,
			expected:    []reconcile.Request{{Name: "my-rev"}},
		},
		{
			name:     "pod without istio labels or annotations",
			phase:    corev1.PodRunning,
			expected: nil,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			cl := fake.NewClientBuilder().WithScheme(scheme.Scheme).Build()
			r := NewReconciler(newReconcilerTestConfig(t), cl, scheme.Scheme, nil)

			pod := &corev1.Pod{
				Name:        "pod",
				Namespace:   "test",
				Labels:      tc.labels,
				Annotations: tc.annotations,
				Status:      corev1.PodStatus{Phase: tc.phase},
			}

			got := r.mapPodToReconcileRequest(context.Background(), pod)

			g := NewWithT(t)
			g.Expect(got).To(HaveLen(len(tc.expected)))
			g.Expect(got).To(ContainElements(tc.expected))
		})
	}
}

func TestDeriveState(t *testing.T) {
	testCases := []struct {
		name          string
		conditions    []v1.StatusCondition
		expectedState v1.IstioRevisionConditionReason
	}{
		{
			name: "healthy",
			conditions: []v1.StatusCondition{
				newCondition(v1.IstioRevisionConditionReconciled, metav1.ConditionTrue, ""),
				newCondition(v1.IstioRevisionConditionReady, metav1.ConditionTrue, ""),
				newCondition(v1.IstioRevisionConditionDependenciesHealthy, metav1.ConditionTrue, ""),
			},
			expectedState: v1.IstioRevisionReasonHealthy,
		},
		{
			name: "not reconciled",
			conditions: []v1.StatusCondition{
				newCondition(v1.IstioRevisionConditionReconciled, metav1.ConditionFalse, v1.IstioRevisionReasonReconcileError),
				newCondition(v1.IstioRevisionConditionReady, metav1.ConditionTrue, ""),
				newCondition(v1.IstioRevisionConditionDependenciesHealthy, metav1.ConditionTrue, ""),
			},
			expectedState: v1.IstioRevisionReasonReconcileError,
		},
		{
			name: "not ready",
			conditions: []v1.StatusCondition{
				newCondition(v1.IstioRevisionConditionReconciled, metav1.ConditionTrue, ""),
				newCondition(v1.IstioRevisionConditionReady, metav1.ConditionFalse, v1.IstioRevisionReasonIstiodNotReady),
				newCondition(v1.IstioRevisionConditionDependenciesHealthy, metav1.ConditionTrue, ""),
			},
			expectedState: v1.IstioRevisionReasonIstiodNotReady,
		},
		{
			name: "readiness unknown",
			conditions: []v1.StatusCondition{
				newCondition(v1.IstioRevisionConditionReconciled, metav1.ConditionTrue, ""),
				newCondition(v1.IstioRevisionConditionReady, metav1.ConditionUnknown, v1.IstioRevisionReasonReadinessCheckFailed),
				newCondition(v1.IstioRevisionConditionDependenciesHealthy, metav1.ConditionTrue, ""),
			},
			expectedState: v1.IstioRevisionReasonReadinessCheckFailed,
		},
		{
			name: "not reconciled nor ready",
			conditions: []v1.StatusCondition{
				newCondition(v1.IstioRevisionConditionReconciled, metav1.ConditionFalse, v1.IstioRevisionReasonReconcileError),
				newCondition(v1.IstioRevisionConditionReady, metav1.ConditionFalse, v1.IstioRevisionReasonIstiodNotReady),
				newCondition(v1.IstioRevisionConditionDependenciesHealthy, metav1.ConditionTrue, ""),
			},
			expectedState: v1.IstioRevisionReasonReconcileError, // reconcile reason takes precedence over ready reason
		},
		{
			name: "dependencies not ready",
			conditions: []v1.StatusCondition{
				newCondition(v1.IstioRevisionConditionReconciled, metav1.ConditionTrue, ""),
				newCondition(v1.IstioRevisionConditionReady, metav1.ConditionTrue, ""),
				newCondition(v1.IstioRevisionConditionDependenciesHealthy, metav1.ConditionFalse, v1.IstioRevisionReasonIstioCNINotHealthy),
			},
			expectedState: v1.IstioRevisionReasonIstioCNINotHealthy,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			g := NewWithT(t)
			result := reconciler.DeriveState(v1.IstioRevisionReasonHealthy, tc.conditions...)
			g.Expect(result).To(Equal(tc.expectedState))
		})
	}
}

func newCondition(
	conditionType v1.IstioRevisionConditionType, status metav1.ConditionStatus, reason v1.IstioRevisionConditionReason,
) v1.StatusCondition {
	return v1.StatusCondition{
		Type:   conditionType,
		Status: status,
		Reason: reason,
	}
}

func TestDetermineReadyCondition(t *testing.T) {
	cfg := newReconcilerTestConfig(t)

	testCases := []struct {
		name          string
		values        *v1.Values
		clientObjects []client.Object
		interceptors  interceptor.Funcs
		expected      v1.StatusCondition
		expectErr     bool
	}{
		{
			name:   "Istiod ready",
			values: nil,
			clientObjects: []client.Object{
				&appsv1.Deployment{
					Name:      "istiod",
					Namespace: "istio-system",
					Status: appsv1.DeploymentStatus{
						Replicas:          2,
						ReadyReplicas:     2,
						AvailableReplicas: 2,
					},
				},
			},
			expected: v1.StatusCondition{
				Type:   v1.IstioRevisionConditionReady,
				Status: metav1.ConditionTrue,
				Reason: v1.ConditionReason(v1.IstioRevisionConditionReady),
			},
		},
		{
			name:   "Istiod not ready",
			values: nil,
			clientObjects: []client.Object{
				&appsv1.Deployment{
					Name:      "istiod",
					Namespace: "istio-system",
					Status: appsv1.DeploymentStatus{
						Replicas:          2,
						ReadyReplicas:     1,
						AvailableReplicas: 1,
					},
				},
			},
			expected: v1.StatusCondition{
				Type:    v1.IstioRevisionConditionReady,
				Status:  metav1.ConditionFalse,
				Reason:  v1.IstioRevisionReasonIstiodNotReady,
				Message: "not all istiod pods are ready",
			},
		},
		{
			name:   "Istiod scaled to zero",
			values: nil,
			clientObjects: []client.Object{
				&appsv1.Deployment{
					Name:      "istiod",
					Namespace: "istio-system",
					Status: appsv1.DeploymentStatus{
						Replicas:          0,
						ReadyReplicas:     0,
						AvailableReplicas: 0,
					},
				},
			},
			expected: v1.StatusCondition{
				Type:    v1.IstioRevisionConditionReady,
				Status:  metav1.ConditionFalse,
				Reason:  v1.IstioRevisionReasonIstiodNotReady,
				Message: "istiod Deployment is scaled to zero replicas",
			},
		},
		{
			name:          "Istiod not found",
			values:        nil,
			clientObjects: []client.Object{},
			expected: v1.StatusCondition{
				Type:    v1.IstioRevisionConditionReady,
				Status:  metav1.ConditionFalse,
				Reason:  v1.IstioRevisionReasonIstiodNotReady,
				Message: "istiod Deployment not found",
			},
		},
		{
			name: "Non-default revision",
			values: &v1.Values{
				Revision: new("my-revision"),
			},
			clientObjects: []client.Object{
				&appsv1.Deployment{
					Name:      "istiod-my-revision",
					Namespace: "istio-system",
					Status: appsv1.DeploymentStatus{
						Replicas:          2,
						ReadyReplicas:     2,
						AvailableReplicas: 2,
					},
				},
			},
			expected: v1.StatusCondition{
				Type:   v1.IstioRevisionConditionReady,
				Status: metav1.ConditionTrue,
				Reason: v1.ConditionReason(v1.IstioRevisionConditionReady),
			},
		},
		{
			name:          "client error on get",
			clientObjects: []client.Object{},
			interceptors: interceptor.Funcs{
				Get: func(_ context.Context, _ client.WithWatch, _ client.ObjectKey, obj client.Object, _ ...client.GetOption) error {
					return fmt.Errorf("simulated error")
				},
			},
			expected: v1.StatusCondition{
				Type:    v1.IstioRevisionConditionReady,
				Status:  metav1.ConditionUnknown,
				Reason:  v1.IstioRevisionReasonReadinessCheckFailed,
				Message: "failed to get readiness: simulated error",
			},
			expectErr: true,
		},
		{
			name:   "Istiod-remote ready",
			values: &v1.Values{Profile: new("remote")},
			clientObjects: []client.Object{
				&admissionv1.MutatingWebhookConfiguration{
					Name: "istio-sidecar-injector",
					Annotations: map[string]string{
						constants.WebhookReadinessStatusAnnotationKey: "true",
					},
				},
			},
			expected: v1.StatusCondition{
				Type:   v1.IstioRevisionConditionReady,
				Status: metav1.ConditionTrue,
				Reason: v1.ConditionReason(v1.IstioRevisionConditionReady),
			},
		},
		{
			name:   "Istiod-remote not ready",
			values: &v1.Values{Profile: new("remote")},
			clientObjects: []client.Object{
				&admissionv1.MutatingWebhookConfiguration{
					Name: "istio-sidecar-injector",
					Annotations: map[string]string{
						constants.WebhookReadinessStatusAnnotationKey: "false",
					},
				},
			},
			expected: v1.StatusCondition{
				Type:    v1.IstioRevisionConditionReady,
				Status:  metav1.ConditionFalse,
				Reason:  v1.IstioRevisionReasonRemoteIstiodNotReady,
				Message: "remote istiod is not ready",
			},
		},
		{
			name:   "Istiod-remote not ready with reason annotation",
			values: &v1.Values{Profile: new("remote")},
			clientObjects: []client.Object{
				&admissionv1.MutatingWebhookConfiguration{
					Name: "istio-sidecar-injector",
					Annotations: map[string]string{
						constants.WebhookReadinessStatusAnnotationKey: "false",
						constants.WebhookReadinessReasonAnnotationKey: "webhooks[].clientConfig.caBundle hasn't been set; check if the remote istiod can access this cluster",
					},
				},
			},
			expected: v1.StatusCondition{
				Type:    v1.IstioRevisionConditionReady,
				Status:  metav1.ConditionFalse,
				Reason:  v1.IstioRevisionReasonRemoteIstiodNotReady,
				Message: "webhooks[].clientConfig.caBundle hasn't been set; check if the remote istiod can access this cluster",
			},
		},
		{
			name:   "Istiod-remote no readiness probe status annotation",
			values: &v1.Values{Profile: new("remote")},
			clientObjects: []client.Object{
				&admissionv1.MutatingWebhookConfiguration{
					Name:        "istio-sidecar-injector",
					Annotations: map[string]string{},
				},
			},
			expected: v1.StatusCondition{
				Type:    v1.IstioRevisionConditionReady,
				Status:  metav1.ConditionFalse,
				Reason:  v1.IstioRevisionReasonRemoteIstiodNotReady,
				Message: "invalid or missing annotation sailoperator.io/readiness.status on MutatingWebhookConfiguration istio-sidecar-injector",
			},
		},
		{
			name:          "Istiod-remote webhook config not found",
			values:        &v1.Values{Profile: new("remote")},
			clientObjects: []client.Object{},
			expected: v1.StatusCondition{
				Type:    v1.IstioRevisionConditionReady,
				Status:  metav1.ConditionFalse,
				Reason:  v1.IstioRevisionReasonRemoteIstiodNotReady,
				Message: "MutatingWebhookConfiguration istio-sidecar-injector not found",
			},
		},
		{
			name:          "Istiod-remote client error on get",
			values:        &v1.Values{Profile: new("remote")},
			clientObjects: []client.Object{},
			interceptors: interceptor.Funcs{
				Get: func(_ context.Context, _ client.WithWatch, _ client.ObjectKey, obj client.Object, _ ...client.GetOption) error {
					return fmt.Errorf("simulated error")
				},
			},
			expected: v1.StatusCondition{
				Type:    v1.IstioRevisionConditionReady,
				Status:  metav1.ConditionUnknown,
				Reason:  v1.IstioRevisionReasonReadinessCheckFailed,
				Message: "failed to get readiness: simulated error",
			},
			expectErr: true,
		},
	}

	for _, tt := range testCases {
		t.Run(tt.name, func(t *testing.T) {
			g := NewWithT(t)

			cl := fake.NewClientBuilder().WithScheme(scheme.Scheme).WithObjects(tt.clientObjects...).WithInterceptorFuncs(tt.interceptors).Build()

			r := NewReconciler(cfg, cl, scheme.Scheme, nil)

			rev := &v1.IstioRevision{
				Name: "my-istio",
				Spec: v1.IstioRevisionSpec{
					Namespace: "istio-system",
					Values:    tt.values,
				},
			}

			result, err := r.determineReadyCondition(context.TODO(), rev)
			if tt.expectErr {
				g.Expect(err).To(HaveOccurred())
			} else {
				g.Expect(err).ToNot(HaveOccurred())
			}
			g.Expect(result.Type).To(Equal(tt.expected.Type))
			g.Expect(result.Status).To(Equal(tt.expected.Status))
			g.Expect(result.Reason).To(Equal(tt.expected.Reason))
			g.Expect(result.Message).To(Equal(tt.expected.Message))
		})
	}
}

func TestDetermineInUseCondition(t *testing.T) {
	cfg := newReconcilerTestConfig(t)

	testCases := []struct {
		podLabels           map[string]string
		podAnnotations      map[string]string
		nsLabels            map[string]string
		podPhase            corev1.PodPhase
		enableAllNamespaces bool
		interceptors        interceptor.Funcs
		matchesRevision     string
		expectUnknownState  bool
	}{
		// no labels on namespace or pod
		{
			nsLabels:        map[string]string{},
			podLabels:       map[string]string{},
			matchesRevision: "",
		},

		// pod annotations only
		{
			podAnnotations:  map[string]string{"istio.io/rev": "default"},
			matchesRevision: "default",
		},

		// pod succeeded
		{
			podAnnotations:  map[string]string{"istio.io/rev": "default"},
			podPhase:        corev1.PodSucceeded,
			matchesRevision: "",
		},

		// pod failed: a terminal pod must not keep the revision in use
		{
			podAnnotations:  map[string]string{"istio.io/rev": "default"},
			podPhase:        corev1.PodFailed,
			matchesRevision: "",
		},

		// namespace labels only
		{
			nsLabels:        map[string]string{"istio-injection": "enabled"},
			matchesRevision: "default",
		},
		{
			nsLabels:        map[string]string{"istio.io/rev": "default"},
			matchesRevision: "default",
		},
		{
			nsLabels:        map[string]string{"istio.io/rev": "my-rev"},
			matchesRevision: "my-rev",
		},
		{
			nsLabels:        map[string]string{"istio.io/rev": "default", "istio-injection": "enabled"},
			matchesRevision: "default",
		},
		{
			nsLabels:        map[string]string{"istio.io/rev": "my-rev", "istio-injection": "enabled"},
			matchesRevision: "default",
		},

		// pod labels only
		{
			podLabels:       map[string]string{"istio.io/rev": "default"},
			matchesRevision: "default",
		},
		{
			podLabels:       map[string]string{"istio.io/rev": "my-rev"},
			matchesRevision: "my-rev",
		},
		{
			podLabels:       map[string]string{"sidecar.istio.io/inject": "true"},
			matchesRevision: "default",
		},
		{
			podLabels:       map[string]string{"sidecar.istio.io/inject": "true", "istio.io/rev": "my-rev"},
			matchesRevision: "my-rev",
		},

		// ns and pod labels
		{
			nsLabels:        map[string]string{"istio.io/rev": "my-rev"},
			podLabels:       map[string]string{"sidecar.istio.io/inject": "true"},
			matchesRevision: "my-rev",
		},
		{
			nsLabels:        map[string]string{"istio-injection": "enabled"},
			podLabels:       map[string]string{"istio.io/rev": "default"},
			matchesRevision: "default",
		},
		{
			nsLabels:        map[string]string{"istio-injection": "enabled"},
			podLabels:       map[string]string{"istio.io/rev": "my-rev"},
			matchesRevision: "default",
		},
		{
			nsLabels:        map[string]string{"istio.io/rev": "default"},
			podLabels:       map[string]string{"istio.io/rev": "default"},
			matchesRevision: "default",
		},
		{
			nsLabels:        map[string]string{"istio.io/rev": "default"},
			podLabels:       map[string]string{"istio.io/rev": "my-rev"},
			matchesRevision: "default",
		},
		{
			nsLabels:        map[string]string{"istio.io/rev": "my-rev"},
			podLabels:       map[string]string{"istio.io/rev": "default"},
			matchesRevision: "my-rev",
		},
		{
			nsLabels:        map[string]string{"istio.io/rev": "my-rev"},
			podLabels:       map[string]string{"istio.io/rev": "my-rev"},
			matchesRevision: "my-rev",
		},
		{
			nsLabels:        map[string]string{"istio.io/rev": "default", "istio-injection": "enabled"},
			podLabels:       map[string]string{"istio.io/rev": "default"},
			matchesRevision: "default",
		},
		{
			nsLabels:        map[string]string{"istio.io/rev": "default", "istio-injection": "enabled"},
			podLabels:       map[string]string{"istio.io/rev": "my-rev"},
			matchesRevision: "default",
		},
		{
			nsLabels:        map[string]string{"istio.io/rev": "my-rev", "istio-injection": "enabled"},
			podLabels:       map[string]string{"istio.io/rev": "default"},
			matchesRevision: "default",
		},
		{
			nsLabels:        map[string]string{"istio.io/rev": "my-rev", "istio-injection": "enabled"},
			podLabels:       map[string]string{"istio.io/rev": "my-rev"},
			matchesRevision: "default",
		},

		// special case: when Values.sidecarInjectorWebhook.enableNamespacesByDefault is true, all pods should match the default revision
		// unless they are in one of the system namespaces ("kube-system","kube-public","kube-node-lease","local-path-storage")
		{
			enableAllNamespaces: true,
			matchesRevision:     "default",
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

	for _, revName := range []string{"default", "my-rev"} {
		for _, tc := range testCases {
			nameBuilder := strings.Builder{}
			nameBuilder.WriteString(revName + ":")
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
					Spec: v1.IstioRevisionSpec{
						Namespace: "istio-system",
						Version:   "my-version",
					},
				}
				if tc.enableAllNamespaces {
					rev.Spec.Values = &v1.Values{
						SidecarInjectorWebhook: &v1.SidecarInjectorConfig{
							EnableNamespacesByDefault: new(true),
						},
					}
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
					WithObjects(rev, ns, pod).
					WithInterceptorFuncs(tc.interceptors).
					Build()

				r := NewReconciler(cfg, cl, scheme.Scheme, nil)

				result, _ := r.determineInUseCondition(context.TODO(), rev)
				g.Expect(result.Type).To(Equal(v1.IstioRevisionConditionInUse))

				if tc.expectUnknownState {
					g.Expect(result.Status).To(Equal(metav1.ConditionUnknown))
					g.Expect(result.Reason).To(Equal(v1.IstioRevisionReasonUsageCheckFailed))
				} else {
					if revName == tc.matchesRevision {
						g.Expect(result.Status).To(Equal(metav1.ConditionTrue),
							fmt.Sprintf("Revision %s should be in use, but isn't\n"+
								"revision: %s\nexpected revision: %s\nnamespace labels: %+v\npod labels: %+v",
								revName, revName, tc.matchesRevision, tc.nsLabels, tc.podLabels))
					} else {
						g.Expect(result.Status).To(Equal(metav1.ConditionFalse),
							fmt.Sprintf("Revision %s should not be in use\n"+
								"revision: %s\nexpected revision: %s\nnamespace labels: %+v\npod labels: %+v",
								revName, revName, tc.matchesRevision, tc.nsLabels, tc.podLabels))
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

func TestPodWatchPredicate(t *testing.T) {
	podwatch.Run(t, podWatchPredicate(), map[string]bool{
		"pod referencing a revision is created": true,

		// Metadata the platform writes over a pod lifecycle.
		"the pod is bound to a node":                    false,
		"CNI writes the pod-network annotation":         false,
		"Multus writes the network-status annotation":   false,
		"job controller removes its tracking finalizer": false,
		"pod is marked for deletion":                    false,
		"pod is adopted by a ReplicaSet":                false,
		"the app label changes":                         false,
		"the prometheus.io/scrape annotation is added":  false,
		"a container restarts":                          false,

		// Terminal pods no longer count toward their revision, so entering a terminal
		// phase must wake the controller despite being a status-only update.
		"pod starts running": false,
		"completed pod is recorded as failed (terminal state to terminal state)": false,
		"injected pod completes":                  true,
		"injected pod fails":                      true,
		"pod with injection label only completes": true,

		// Pods with only the injected annotation still count toward their revision until they complete.
		"pod with injected annotation only completes": true,
		"pod loses its injected annotation":           true,
		"pod's injected annotation changes":           true,

		// Which revision a pod references.
		"pod is moved to another revision": true,
		"pod loses its injection label":    true,
		"pod opts out of injection":        true,
		"pod joins a revision":             true,
		"pod loses all injection metadata": true,

		// Ignore status-only completion updates from pods outside the mesh, as they never affect revisions.
		"pod with no injection metadata completes":          false,
		"pod with no injection metadata is bound to a node": false,
		"istiod pod fails": false,

		// Ignore removals of already-terminal pods; they no longer affect InUse (e.g., CronJob pruning).
		"running pod is deleted":                                true,
		"failed pod is deleted":                                 false,
		"completed pod is deleted":                              false,
		"completed pod is deleted but its final state was lost": true,
	})
}

// TestPodWatchPredicateHonorsIgnoreAnnotation covers the opt-out, which is specific to this
// controller rather than shared with other pod watches.
func TestPodWatchPredicateHonorsIgnoreAnnotation(t *testing.T) {
	g := NewWithT(t)

	oldPod := podwatch.InjectedPod()
	newPod := oldPod.DeepCopy()
	newPod.Annotations["sailoperator.io/ignore"] = "true"
	newPod.Status.Phase = corev1.PodSucceeded

	result := podWatchPredicate().Update(event.UpdateEvent{ObjectOld: oldPod, ObjectNew: newPod})
	g.Expect(result).To(BeFalse(), "the opt-out annotation must suppress an otherwise relevant event")
}

// TestReconcileChartApply covers the decision the reconciler takes about the Helm charts.
// The decision logic itself is specified in TestChartStateStore; this is about the
// reconciler honoring it, and about the result it returns so the backstop actually fires.
func TestReconcileChartApply(t *testing.T) {
	const version = "v1.31.4"

	newTestReconciler := func() (*Reconciler, *v1.IstioRevision, *countingChartReconciler) {
		rev := &v1.IstioRevision{
			ObjectMeta: metav1.ObjectMeta{Name: "default"},
			Spec: v1.IstioRevisionSpec{
				Version:   version,
				Namespace: "istio-system",
				Values: &v1.Values{
					Revision: new(""),
					Global:   &v1.GlobalConfig{IstioNamespace: new("istio-system")},
				},
			},
		}
		cfg := config.ReconcilerConfig{
			ResourceFS: fstest.MapFS{
				version + "/charts/istiod/Chart.yaml": &fstest.MapFile{Data: []byte("name: istiod\n")},
				version + "/charts/base/Chart.yaml":   &fstest.MapFile{Data: []byte("name: base\n")},
			},
			Platform:                config.PlatformKubernetes,
			MaxConcurrentReconciles: 1,
		}
		cl := fake.NewClientBuilder().
			WithScheme(scheme.Scheme).
			WithStatusSubresource(&v1.IstioRevision{}).
			WithObjects(rev, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "istio-system"}}).
			Build()
		chartManager := newCountingChartReconciler()
		return NewReconciler(cfg, cl, scheme.Scheme, chartManager), rev, chartManager
	}

	t.Run("installs on the first reconciliation", func(t *testing.T) {
		g := NewWithT(t)
		r, rev, chartManager := newTestReconciler()

		result, err := r.Reconcile(context.TODO(), rev)

		g.Expect(err).NotTo(HaveOccurred())
		g.Expect(chartManager.installs).To(Equal(2), "istiod and base charts")
		// Without this the backstop would never fire for a revision that nothing ever
		// touches again.
		g.Expect(result.RequeueAfter).To(Equal(chartstate.DefaultBackstopInterval))
	})

	t.Run("does not install again when nothing changed", func(t *testing.T) {
		g := NewWithT(t)
		r, rev, chartManager := newTestReconciler()

		_, err := r.Reconcile(context.TODO(), rev)
		g.Expect(err).NotTo(HaveOccurred())
		installs := chartManager.installs

		// Stands in for every reconciliation triggered by workload churn: a pod event
		// reaches this controller, the InUse condition is recomputed, and no Helm work is
		// done.
		result, err := r.Reconcile(context.TODO(), rev)

		g.Expect(err).NotTo(HaveOccurred())
		g.Expect(chartManager.installs).To(Equal(installs), "an unchanged reconciliation must not render or apply the charts")
		g.Expect(result.RequeueAfter).To(BeNumerically(">", 0), "the backstop must stay scheduled")
		g.Expect(result.RequeueAfter).To(BeNumerically("<=", chartstate.DefaultBackstopInterval))
	})

	t.Run("installs again when the spec changed", func(t *testing.T) {
		g := NewWithT(t)
		r, rev, chartManager := newTestReconciler()

		_, err := r.Reconcile(context.TODO(), rev)
		g.Expect(err).NotTo(HaveOccurred())
		installs := chartManager.installs

		// The API server bumps the generation when the spec changes; that bump is what the
		// controller tracks, so the test has to reproduce it along with the edit.
		rev.Spec.Values.MeshConfig = &v1.MeshConfig{TrustDomain: new("example.com")}
		rev.Generation++
		_, err = r.Reconcile(context.TODO(), rev)

		g.Expect(err).NotTo(HaveOccurred())
		g.Expect(chartManager.installs).To(BeNumerically(">", installs))
	})

	t.Run("installs again when a chart-owned resource changed", func(t *testing.T) {
		g := NewWithT(t)
		r, rev, chartManager := newTestReconciler()

		_, err := r.Reconcile(context.TODO(), rev)
		g.Expect(err).NotTo(HaveOccurred())
		installs := chartManager.installs

		// What the watch does when someone edits or deletes a resource the charts own.
		r.chartState.MarkDirty(rev.Name)
		_, err = r.Reconcile(context.TODO(), rev)

		g.Expect(err).NotTo(HaveOccurred())
		g.Expect(chartManager.installs).To(BeNumerically(">", installs))
	})

	t.Run("retries after a failed install", func(t *testing.T) {
		g := NewWithT(t)
		r, rev, chartManager := newTestReconciler()
		chartManager.err = errors.New("apiserver is down")

		_, err := r.Reconcile(context.TODO(), rev)
		g.Expect(err).To(HaveOccurred())
		installs := chartManager.installs

		// A failed install must not be recorded as done, or the charts would not be
		// installed until the backstop an hour later.
		chartManager.err = nil
		_, err = r.Reconcile(context.TODO(), rev)

		g.Expect(err).NotTo(HaveOccurred())
		g.Expect(chartManager.installs).To(BeNumerically(">", installs))
	})

	// A Helm release can be left missing, stuck pending or failed by something other than
	// this controller: Helm keeps releases in Secrets that carry no owner reference back to
	// the revision, so no watch can report it. Nothing about the revision or its resources
	// has changed in any of these cases, so only looking at the release itself finds them,
	// and applying is what repairs them.
	releaseStates := map[string]struct {
		status  releasecommon.Status
		missing bool
	}{
		"a missing release is reinstalled":          {missing: true},
		"a release stuck pending-install is healed": {status: releasecommon.StatusPendingInstall},
		"a release stuck pending-upgrade is healed": {status: releasecommon.StatusPendingUpgrade},
		"a release stuck uninstalling is healed":    {status: releasecommon.StatusUninstalling},
		"a failed release is healed":                {status: releasecommon.StatusFailed},
	}
	for name, state := range releaseStates {
		t.Run(name, func(t *testing.T) {
			g := NewWithT(t)
			r, rev, chartManager := newTestReconciler()

			_, err := r.Reconcile(context.TODO(), rev)
			g.Expect(err).NotTo(HaveOccurred())
			installs := chartManager.installs

			// Corrupt the release out of band, leaving everything else untouched.
			if state.missing {
				chartManager.releases = map[string]bool{}
			} else {
				chartManager.status = state.status
			}

			_, err = r.Reconcile(context.TODO(), rev)

			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(chartManager.installs).To(BeNumerically(">", installs))
		})
	}

	t.Run("reinstalls for a revision recreated under the same name", func(t *testing.T) {
		g := NewWithT(t)
		r, rev, chartManager := newTestReconciler()
		rev.UID = "11111111-1111-1111-1111-111111111111"

		_, err := r.Reconcile(context.TODO(), rev)
		g.Expect(err).NotTo(HaveOccurred())
		installs := chartManager.installs

		// A delete and recreate of the same spec: the generation restarts, so only the UID
		// distinguishes the new object from the one whose charts were applied. Its owner
		// reference differs too, so the charts really do render differently.
		rev.UID = "22222222-2222-2222-2222-222222222222"
		_, err = r.Reconcile(context.TODO(), rev)

		g.Expect(err).NotTo(HaveOccurred())
		g.Expect(chartManager.installs).To(BeNumerically(">", installs))
	})
}

func TestReleasesForRevision(t *testing.T) {
	revision := func(name string) *v1.IstioRevision {
		return &v1.IstioRevision{
			ObjectMeta: metav1.ObjectMeta{Name: name},
			Spec:       v1.IstioRevisionSpec{Namespace: "istio-system"},
		}
	}

	t.Run("the default revision also owns the base release", func(t *testing.T) {
		g := NewWithT(t)
		// The base chart is installed into the operator namespace alongside istiod, and only
		// for the default revision, so only then can its release state force an apply.
		g.Expect(releasesForRevision("sail-operator", revision("default"))).To(ConsistOf(
			chartstate.Release{Namespace: "istio-system", Name: "default-istiod"},
			chartstate.Release{Namespace: "sail-operator", Name: "default-base"},
		))
	})

	t.Run("a named revision owns only its istiod release", func(t *testing.T) {
		g := NewWithT(t)
		g.Expect(releasesForRevision("sail-operator", revision("my-rev"))).To(ConsistOf(
			chartstate.Release{Namespace: "istio-system", Name: "my-rev-istiod"},
		))
	})
}

// countingChartReconciler counts chart installs and keeps just enough release state for the
// reconciler's release health probe: an installed chart reports a deployed release, as the
// real Helm storage would.
type countingChartReconciler struct {
	installs int
	err      error
	// status of the releases this reconciler reports; deployed unless a test says otherwise.
	status releasecommon.Status
	// releases that have been installed, keyed by namespace/name.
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
