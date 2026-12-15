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
	"reflect"
	"time"

	"github.com/go-logr/logr"
	v1 "github.com/istio-ecosystem/sail-operator/api/v1"
	"github.com/istio-ecosystem/sail-operator/pkg/chartdrift"
	"github.com/istio-ecosystem/sail-operator/pkg/chartstate"
	"github.com/istio-ecosystem/sail-operator/pkg/config"
	"github.com/istio-ecosystem/sail-operator/pkg/constants"
	"github.com/istio-ecosystem/sail-operator/pkg/enqueuelogger"
	"github.com/istio-ecosystem/sail-operator/pkg/errlist"
	"github.com/istio-ecosystem/sail-operator/pkg/helm"
	"github.com/istio-ecosystem/sail-operator/pkg/istioversion"
	predicate2 "github.com/istio-ecosystem/sail-operator/pkg/predicate"
	sharedreconcile "github.com/istio-ecosystem/sail-operator/pkg/reconcile"
	"github.com/istio-ecosystem/sail-operator/pkg/reconciler"
	"github.com/istio-ecosystem/sail-operator/pkg/revision"
	"github.com/istio-ecosystem/sail-operator/pkg/validation"
	"github.com/istio-ecosystem/sail-operator/pkg/watches"
	admissionv1 "k8s.io/api/admissionregistration/v1"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	discoveryv1 "k8s.io/api/discovery/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/predicate"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
)

const (
	istioCniName = "default"
	ztunnelName  = "default"
)

// Reconciler reconciles an IstioRevision object
type Reconciler struct {
	client.Client
	Config       config.ReconcilerConfig
	Scheme       *runtime.Scheme
	ChartManager helm.ChartReconciler

	chartState *chartstate.StateStore
}

func NewReconciler(cfg config.ReconcilerConfig, client client.Client, scheme *runtime.Scheme, chartManager helm.ChartReconciler) *Reconciler {
	return &Reconciler{
		Config:       cfg,
		Client:       client,
		Scheme:       scheme,
		ChartManager: chartManager,
		chartState:   chartstate.NewStateStore(chartstate.DefaultBackstopInterval),
	}
}

// +kubebuilder:rbac:groups=sailoperator.io,resources=istiorevisions,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=sailoperator.io,resources=istiorevisions/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=sailoperator.io,resources=istiorevisions/finalizers,verbs=update
// +kubebuilder:rbac:groups="discovery.k8s.io",resources=endpointslices,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="apiextensions.k8s.io",resources=customresourcedefinitions,verbs=get;list;watch

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
//
// For more details, check Reconcile and its Result here:
// - https://pkg.go.dev/sigs.k8s.io/controller-runtime@v0.14.1/pkg/reconcile
func (r *Reconciler) Reconcile(ctx context.Context, rev *v1.IstioRevision) (ctrl.Result, error) {
	log := logf.FromContext(ctx)

	result, reconcileErr := r.doReconcile(ctx, rev)

	log.Info("Reconciliation done. Updating status.")
	statusErr := r.updateStatus(ctx, rev, reconcileErr)

	return result, errors.Join(reconcileErr, statusErr)
}

func (r *Reconciler) doReconcile(ctx context.Context, rev *v1.IstioRevision) (ctrl.Result, error) {
	log := logf.FromContext(ctx)
	istiodReconciler := r.newIstiodReconciler()

	// CRD-specific validations
	if err := r.validateRevisionConsistency(rev); err != nil {
		return ctrl.Result{}, err
	}
	if err := r.validateNoTagConflict(ctx, rev); err != nil {
		return ctrl.Result{}, err
	}

	revVersion, err := istioversion.Resolve(rev.Spec.Version)
	if err != nil {
		if istioversion.IsEOLVersion(rev.Spec.Version) {
			return ctrl.Result{}, reconciler.NewValidationError(fmt.Sprintf("IstioRevision version %q is EOL and cannot be installed", rev.Spec.Version))
		}
		return ctrl.Result{}, fmt.Errorf("failed to resolve Istio version %s: %w", rev.Spec.Version, err)
	}

	// General validations
	if err := istiodReconciler.Validate(ctx, revVersion, rev.Spec.Namespace, rev.Spec.Values); err != nil {
		return ctrl.Result{}, err
	}

	decision, err := r.decideChartApply(ctx, rev)
	if err != nil {
		return ctrl.Result{}, err
	}
	if !decision.Apply {
		// Nothing that determines the rendered charts has changed and no resource they own
		// has reported an event, so rendering them again cannot produce anything new. Status
		// is still recomputed by the caller; only the Helm work is skipped.
		log.V(2).Info("Skipping Helm chart installation; no change since last apply")
		return ctrl.Result{RequeueAfter: decision.RequeueAfter}, nil
	}

	log.Info("Installing Helm chart", "reason", decision.Reason)
	ownerReference := metav1.OwnerReference{
		APIVersion:         v1.GroupVersion.String(),
		Kind:               v1.IstioRevisionKind,
		Name:               rev.Name,
		UID:                rev.UID,
		Controller:         new(true),
		BlockOwnerDeletion: new(true),
	}
	if err := istiodReconciler.Install(ctx, revVersion, rev.Spec.Namespace, rev.Spec.Values, rev.Name, &ownerReference); err != nil {
		return ctrl.Result{}, err
	}

	// Only a successful install retires the attempt. A failed one leaves the recorded state
	// untouched, so the next reconciliation decides to apply again for the same reason.
	r.chartState.RecordSuccess(decision, time.Now())
	return ctrl.Result{RequeueAfter: chartstate.DefaultBackstopInterval}, nil
}

func (r *Reconciler) decideChartApply(ctx context.Context, rev *v1.IstioRevision) (chartstate.Decision, error) {
	decision := r.chartState.Decide(time.Now(), chartstate.RefOf(rev))
	if decision.Apply {
		return decision, nil
	}

	reason, err := chartstate.ReleaseApplyReason(ctx, r.ChartManager, releasesForRevision(r.Config.OperatorNamespace, rev))
	if err != nil {
		return chartstate.Decision{}, err
	}
	if reason != chartstate.ReasonNone {
		return decision.ApplyFor(reason), nil
	}
	return decision, nil
}

func (r *Reconciler) Finalize(ctx context.Context, rev *v1.IstioRevision) error {
	istiodReconciler := r.newIstiodReconciler()
	if err := istiodReconciler.Uninstall(ctx, rev.Spec.Namespace, rev.Name); err != nil {
		return err
	}
	r.chartState.Forget(rev.Name)
	return nil
}

func (r *Reconciler) newIstiodReconciler() *sharedreconcile.IstiodReconciler {
	return sharedreconcile.NewIstiodReconciler(sharedreconcile.Config{
		ResourceFS:        r.Config.ResourceFS,
		Platform:          r.Config.Platform,
		OCPVersion:        r.Config.OCPVersion,
		DefaultProfile:    r.Config.DefaultProfile,
		OperatorNamespace: r.Config.OperatorNamespace,
		ChartManager:      r.ChartManager,
	}, r.Client)
}

// validateRevisionConsistency validates that the IstioRevision CR fields are consistent
// with the Helm values. This is CRD-specific validation.
func (r *Reconciler) validateRevisionConsistency(rev *v1.IstioRevision) error {
	values := rev.Spec.Values
	if values == nil {
		return nil // values nil check is done in general validation
	}

	// Validate revision name consistency
	revName := values.Revision
	if rev.Name == v1.DefaultRevision && (revName != nil && *revName != "") {
		return reconciler.NewValidationError(fmt.Sprintf("values.revision must be \"\" when revision name is %s", v1.DefaultRevision))
	} else if rev.Name != v1.DefaultRevision && (revName == nil || *revName != rev.Name) {
		return reconciler.NewValidationError("values.revision does not match revision name")
	}

	// Validate namespace consistency
	if values.Global == nil || values.Global.IstioNamespace == nil || *values.Global.IstioNamespace != rev.Spec.Namespace {
		return reconciler.NewValidationError("values.global.istioNamespace does not match namespace")
	}

	return nil
}

// validateNoTagConflict checks that no IstioRevisionTag exists with the same name
// as this IstioRevision. This is CRD-specific validation.
func (r *Reconciler) validateNoTagConflict(ctx context.Context, rev *v1.IstioRevision) error {
	tag := v1.IstioRevisionTag{}
	if err := r.Client.Get(ctx, types.NamespacedName{Name: rev.Name}, &tag); err == nil {
		if validation.ResourceTakesPrecedence(&tag.ObjectMeta, &rev.ObjectMeta) {
			return reconciler.NewNameAlreadyExistsError("an IstioRevisionTag exists with this name", nil)
		}
	} else if !apierrors.IsNotFound(err) {
		return err
	}
	return nil
}

func (r *Reconciler) mapEndpointSliceToReconcileRequests(ctx context.Context, obj client.Object) []reconcile.Request {
	// EndpointSlices may be owned by an Endpoints resource (if mirrored) which is in turn owned
	// by an IstioRevision, or in the future, EndpointSlices may be owned directly by an IstioRevision.

	controller := metav1.GetControllerOf(obj)
	if controller == nil {
		return nil
	}
	if controller.APIVersion == v1.GroupVersion.String() && controller.Kind == v1.IstioRevisionKind {
		return []reconcile.Request{
			{Name: controller.Name},
		}
	}
	if controller.APIVersion == corev1.SchemeGroupVersion.String() && controller.Kind == "Endpoints" {
		// nolint:staticcheck
		ep := &corev1.Endpoints{}
		if err := r.Client.Get(ctx, types.NamespacedName{Namespace: obj.GetNamespace(), Name: controller.Name}, ep); err != nil {
			return nil
		}

		controller := metav1.GetControllerOf(ep)
		if controller != nil && controller.APIVersion == v1.GroupVersion.String() && controller.Kind == v1.IstioRevisionKind {
			return []reconcile.Request{
				{Name: controller.Name},
			}
		}
	}

	return nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *Reconciler) SetupWithManager(mgr ctrl.Manager) error {
	logger := mgr.GetLogger().WithName("ctrlr").WithName("istiorev")

	// mainObjectHandler handles the IstioRevision watch events
	mainObjectHandler := wrapEventHandler(logger, &handler.EnqueueRequestForObject{})

	// ownedResourceHandler handles resources that are owned by the IstioRevision CR.
	// These are the resources the Helm charts create, so besides enqueueing the owning
	// revision, an event here is the signal that the charts have to be applied again to
	// repair whatever changed.
	ownedResourceHandler := chartdrift.NewMarkingHandler(
		wrapEventHandler(logger,
			handler.EnqueueRequestForOwner(r.Scheme, r.RESTMapper(), &v1.IstioRevision{}, handler.OnlyControllerOwner())),
		chartdrift.ControllerOwnerNames(v1.GroupVersion.String(), v1.IstioRevisionKind),
		r.chartState.MarkDirty)

	// nsHandler triggers reconciliation in two cases:
	// - when a namespace that is referenced in IstioRevision.spec.namespace is
	//   created, so that the control plane is installed immediately.
	// - when a namespace that references the IstioRevision CR via the istio.io/rev
	//   or istio-injection labels is updated, so that the InUse condition of
	//   the IstioRevision CR is updated.
	nsHandler := wrapEventHandler(logger, handler.EnqueueRequestsFromMapFunc(r.mapNamespaceToReconcileRequest))

	// podHandler handles pods that reference the IstioRevision CR via the istio.io/rev or sidecar.istio.io/inject labels.
	// The handler triggers the reconciliation of the referenced IstioRevision CR so that its InUse condition is updated.
	podHandler := wrapEventHandler(logger, handler.EnqueueRequestsFromMapFunc(r.mapPodToReconcileRequest))

	// revisionTagHandler handles IstioRevisionTags that reference the IstioRevision CR via their targetRef.
	// The handler triggers the reconciliation of the referenced IstioRevision CR so that its InUse condition is updated.
	revisionTagHandler := wrapEventHandler(logger, handler.EnqueueRequestsFromMapFunc(r.mapRevisionTagToReconcileRequest))

	istioCniHandler := wrapEventHandler(logger, handler.EnqueueRequestsFromMapFunc(r.mapIstioCniToReconcileRequests))

	ztunnelHandler := wrapEventHandler(logger, handler.EnqueueRequestsFromMapFunc(r.mapZTunnelToReconcileRequests))

	// endpointSliceHandler triggers reconciliation if the EndpointSlice is owned directly by an IstioRevision,
	// or if it's owned by an Endpoints object which in turn is owned by an IstioRevision.
	// EndpointSlices are created by the istiod chart, so like the other owned resources their
	// events mark the revision for a Helm apply.
	endpointSliceHandler := chartdrift.NewMarkingHandler(
		wrapEventHandler(logger, handler.EnqueueRequestsFromMapFunc(r.mapEndpointSliceToReconcileRequests)),
		chartdrift.RequestNames(r.mapEndpointSliceToReconcileRequests),
		r.chartState.MarkDirty)

	b := ctrl.NewControllerManagedBy(mgr).
		WithOptions(controller.Options{
			LogConstructor: func(req *reconcile.Request) logr.Logger {
				log := logger
				if req != nil {
					log = log.WithValues("IstioRevision", req.Name)
				}
				return log
			},
			MaxConcurrentReconciles: r.Config.MaxConcurrentReconciles,
		}).
		// we use the Watches function instead of For(), so that we can wrap the handler so that events that cause the object to be enqueued are logged
		Watches(&v1.IstioRevision{}, mainObjectHandler).
		Named("istiorevision")

	// +lint-watches:ignore: Endpoints (older versions of istiod chart create Endpoints for remote installs, but this controller watches EndpointSlices)
	// +lint-watches:ignore: EndpointSlice (istiod chart creates Endpoints for remote installs, but this controller watches EndpointSlices)
	handlerOverrides := map[reflect.Type]handler.EventHandler{
		reflect.TypeFor[*discoveryv1.EndpointSlice](): endpointSliceHandler,
	}
	watches.RegisterOwnedWatches(b, watches.IstiodWatches, ownedResourceHandler, handlerOverrides, predicate2.IgnoreUpdateWhenAnnotation())

	return b.
		// +lint-watches:ignore: Namespace (not found in charts, but must be watched to reconcile IstioRevision when its namespace is created)
		Watches(&corev1.Namespace{}, nsHandler,
			builder.WithPredicates(watches.AsPredicate(watches.IgnoreStatusChanges()), predicate2.IgnoreUpdateWhenAnnotation())).
		// +lint-watches:ignore: Pod (not found in charts, but must be watched to reconcile IstioRevision when a pod references it)
		Watches(&corev1.Pod{}, podHandler, builder.WithPredicates(podWatchPredicate())).
		Watches(&v1.IstioRevisionTag{}, revisionTagHandler).
		Watches(&v1.IstioCNI{}, istioCniHandler).
		Watches(&v1.ZTunnel{}, ztunnelHandler).
		// +lint-watches:ignore: CustomResourceDefinition (prevents `make lint-watches` from bugging us about CRDs)
		Complete(reconciler.NewStandardReconcilerWithFinalizer[*v1.IstioRevision](r.Client, r.Reconcile, r.Finalize, constants.FinalizerName))
}

// podWatchPredicate limits pod events to those that can change InUse: a pod starts or stops
// referencing the revision, or crosses the running/terminal boundary. Create events are
// admitted because a new pod may start counting; terminal-pod deletions are not because the
// pod already stopped counting.
func podWatchPredicate() predicate.Predicate {
	return predicate.And(
		watches.AsPredicate(watches.PodReferencesRevision()),
		predicate.Or(
			watches.AsPredicate(watches.PodRevisionChanges()),
			watches.AsPredicate(watches.PodTerminationChanges()),
		),
		watches.IgnoreTerminalPodDeletes(),
		predicate2.IgnoreUpdateWhenAnnotation(),
	)
}

func (r *Reconciler) determineStatus(ctx context.Context, rev *v1.IstioRevision, reconcileErr error) (v1.IstioRevisionStatus, error) {
	var errs errlist.Builder
	reconciledCondition := r.determineReconciledCondition(reconcileErr)
	readyCondition, err := r.determineReadyCondition(ctx, rev)
	errs.Add(err)
	dependenciesHealthyCondition, err := r.determineDependenciesHealthyCondition(ctx, rev)
	errs.Add(err)

	inUseCondition, err := r.determineInUseCondition(ctx, rev)
	errs.Add(err)

	status := *rev.Status.DeepCopy()
	status.ObservedGeneration = rev.Generation
	status.SetCondition(reconciledCondition)
	status.SetCondition(readyCondition)
	status.SetCondition(dependenciesHealthyCondition)
	status.SetCondition(inUseCondition)
	status.State = reconciler.DeriveState(v1.IstioRevisionReasonHealthy, reconciledCondition, readyCondition, dependenciesHealthyCondition)
	return status, errs.Error()
}

func (r *Reconciler) updateStatus(ctx context.Context, rev *v1.IstioRevision, reconcileErr error) error {
	status, err := r.determineStatus(ctx, rev, reconcileErr)
	return reconciler.UpdateStatus(ctx, r.Client, rev, rev.Status, status, err)
}

func (r *Reconciler) determineReconciledCondition(err error) v1.StatusCondition {
	c := v1.StatusCondition{Type: v1.IstioRevisionConditionReconciled}
	if err == nil {
		c.Status = metav1.ConditionTrue
		c.Reason = v1.ConditionReason(v1.IstioRevisionConditionReconciled)
	} else {
		c.Status = metav1.ConditionFalse
		switch {
		case reconciler.IsNameAlreadyExistsError(err):
			c.Reason = v1.IstioRevisionReasonNameAlreadyExists
			c.Message = err.Error()
		default:
			c.Reason = v1.IstioRevisionReasonReconcileError
			c.Message = fmt.Sprintf("error reconciling resource: %v", err)
		}
	}
	return c
}

func (r *Reconciler) determineReadyCondition(ctx context.Context, rev *v1.IstioRevision) (v1.StatusCondition, error) {
	c := v1.StatusCondition{
		Type:   v1.IstioRevisionConditionReady,
		Status: metav1.ConditionFalse,
	}

	if !revision.IsUsingRemoteControlPlane(rev) {
		istiod := appsv1.Deployment{}
		if err := r.Client.Get(ctx, istiodDeploymentKey(rev), &istiod); err == nil {
			if istiod.Status.Replicas == 0 {
				c.Reason = v1.IstioRevisionReasonIstiodNotReady
				c.Message = "istiod Deployment is scaled to zero replicas"
			} else if istiod.Status.ReadyReplicas < istiod.Status.Replicas {
				c.Reason = v1.IstioRevisionReasonIstiodNotReady
				c.Message = "not all istiod pods are ready"
			} else {
				c.Status = metav1.ConditionTrue
				c.Reason = v1.ConditionReason(v1.IstioRevisionConditionReady)
			}
		} else if apierrors.IsNotFound(err) {
			c.Reason = v1.IstioRevisionReasonIstiodNotReady
			c.Message = "istiod Deployment not found"
		} else {
			c.Status = metav1.ConditionUnknown
			c.Reason = v1.IstioRevisionReasonReadinessCheckFailed
			c.Message = fmt.Sprintf("failed to get readiness: %v", err)
			return c, fmt.Errorf("get failed: %w", err)
		}
	} else {
		webhook := admissionv1.MutatingWebhookConfiguration{}
		webhookKey := injectionWebhookKey(rev)
		if err := r.Client.Get(ctx, webhookKey, &webhook); err == nil {
			switch webhook.Annotations[constants.WebhookReadinessStatusAnnotationKey] {
			case "true":
				c.Status = metav1.ConditionTrue
				c.Reason = v1.ConditionReason(v1.IstioRevisionConditionReady)
			case "false":
				c.Reason = v1.IstioRevisionReasonRemoteIstiodNotReady
				c.Message = webhookNotReadyMessage(webhook.Annotations)
			default:
				c.Reason = v1.IstioRevisionReasonRemoteIstiodNotReady
				c.Message = fmt.Sprintf("invalid or missing annotation %s on MutatingWebhookConfiguration %s",
					constants.WebhookReadinessStatusAnnotationKey, webhookKey.Name)
			}
		} else if apierrors.IsNotFound(err) {
			c.Reason = v1.IstioRevisionReasonRemoteIstiodNotReady
			c.Message = fmt.Sprintf("MutatingWebhookConfiguration %s not found", webhookKey.Name)
		} else {
			c.Status = metav1.ConditionUnknown
			c.Reason = v1.IstioRevisionReasonReadinessCheckFailed
			c.Message = fmt.Sprintf("failed to get readiness: %v", err)
			return c, fmt.Errorf("get failed: %w", err)
		}
	}
	return c, nil
}

// webhookNotReadyMessage derives a human-readable message from the webhook configuration's
// readiness annotations, falling back to a generic message.
func webhookNotReadyMessage(annotations map[string]string) string {
	if reason := annotations[constants.WebhookReadinessReasonAnnotationKey]; reason != "" {
		return reason
	}
	return "remote istiod is not ready"
}

func (r *Reconciler) determineDependenciesHealthyCondition(ctx context.Context, rev *v1.IstioRevision) (v1.StatusCondition, error) {
	if revision.DependsOnIstioCNI(rev, r.Config) {
		cni := v1.IstioCNI{}
		if err := r.Client.Get(ctx, client.ObjectKey{Name: istioCniName}, &cni); err != nil {
			if apierrors.IsNotFound(err) {
				return v1.StatusCondition{
					Type:    v1.IstioRevisionConditionDependenciesHealthy,
					Status:  metav1.ConditionFalse,
					Reason:  v1.IstioRevisionReasonIstioCNINotFound,
					Message: "IstioCNI resource does not exist",
				}, nil
			}

			return v1.StatusCondition{
				Type:    v1.IstioRevisionConditionDependenciesHealthy,
				Status:  metav1.ConditionUnknown,
				Reason:  v1.IstioRevisionDependencyCheckFailed,
				Message: fmt.Sprintf("failed to get IstioCNI status: %v", err),
			}, fmt.Errorf("get failed: %w", err)
		}

		if cni.Status.State != v1.IstioCNIReasonHealthy {
			return v1.StatusCondition{
				Type:    v1.IstioRevisionConditionDependenciesHealthy,
				Status:  metav1.ConditionFalse,
				Reason:  v1.IstioRevisionReasonIstioCNINotHealthy,
				Message: "IstioCNI resource status indicates that the component is not healthy",
			}, nil
		}
	}

	if revision.DependsOnZTunnel(rev, r.Config) {
		ztunnel := v1.ZTunnel{}
		if err := r.Client.Get(ctx, client.ObjectKey{Name: ztunnelName}, &ztunnel); err != nil {
			if apierrors.IsNotFound(err) {
				return v1.StatusCondition{
					Type:    v1.IstioRevisionConditionDependenciesHealthy,
					Status:  metav1.ConditionFalse,
					Reason:  v1.IstioRevisionReasonZTunnelNotFound,
					Message: "ZTunnel resource does not exist",
				}, nil
			}

			return v1.StatusCondition{
				Type:    v1.IstioRevisionConditionDependenciesHealthy,
				Status:  metav1.ConditionUnknown,
				Reason:  v1.IstioRevisionDependencyCheckFailed,
				Message: fmt.Sprintf("failed to get ZTunnel status: %v", err),
			}, fmt.Errorf("get failed: %w", err)
		}

		if ztunnel.Status.State != v1.ZTunnelReasonHealthy {
			return v1.StatusCondition{
				Type:    v1.IstioRevisionConditionDependenciesHealthy,
				Status:  metav1.ConditionFalse,
				Reason:  v1.IstioRevisionReasonZTunnelNotHealthy,
				Message: "ZTunnel resource status indicates that the component is not healthy",
			}, nil
		}
	}

	return v1.StatusCondition{
		Type:   v1.IstioRevisionConditionDependenciesHealthy,
		Status: metav1.ConditionTrue,
		Reason: v1.ConditionReason(v1.IstioRevisionConditionDependenciesHealthy),
	}, nil
}

func (r *Reconciler) determineInUseCondition(ctx context.Context, rev *v1.IstioRevision) (v1.StatusCondition, error) {
	c := v1.StatusCondition{Type: v1.IstioRevisionConditionInUse}

	isReferenced, err := r.isRevisionReferenced(ctx, rev)
	if err == nil {
		if isReferenced {
			c.Status = metav1.ConditionTrue
			c.Reason = v1.IstioRevisionReasonReferencedByWorkloads
			c.Message = "Referenced by at least one pod or namespace"
		} else {
			c.Status = metav1.ConditionFalse
			c.Reason = v1.IstioRevisionReasonNotReferenced
			c.Message = "Not referenced by any pod or namespace"
		}
		return c, nil
	}
	c.Status = metav1.ConditionUnknown
	c.Reason = v1.IstioRevisionReasonUsageCheckFailed
	c.Message = fmt.Sprintf("failed to determine if revision is in use: %v", err)
	return c, fmt.Errorf("failed to determine if IstioRevision is in use: %w", err)
}

func (r *Reconciler) isRevisionReferenced(ctx context.Context, rev *v1.IstioRevision) (bool, error) {
	log := logf.FromContext(ctx)
	// if an IstioRevision is referenced by a revisionTag, it's considered as InUse
	revisionTagList := v1.IstioRevisionTagList{}
	if err := r.Client.List(ctx, &revisionTagList); err != nil {
		return false, fmt.Errorf("failed to list IstioRevisionTags: %w", err)
	}
	for _, tag := range revisionTagList.Items {
		if tag.Status.IstioRevision == rev.Name {
			log.V(2).Info("Revision is referenced by IstioRevisionTag", "IstioRevisionTag", tag.Name)
			return true, nil
		}
	}

	nsMap, err := revision.ListNamespacesReferencingRevisions(ctx, r.Client)
	if err != nil {
		return false, err
	}
	for _, ns := range nsMap {
		if namespaceReferencesRevision(ns, rev) {
			log.V(2).Info("Revision is referenced by Namespace", "Namespace", ns.Name)
			return true, nil
		}
	}

	podList := corev1.PodList{}
	if err := r.Client.List(ctx, &podList); err != nil {
		return false, fmt.Errorf("failed to list pods: %w", err)
	}
	for _, pod := range podList.Items {
		// Succeeded and Failed pods are terminal. They no longer run the revision,
		// so they must not keep the InUse condition true.
		if pod.Status.Phase == corev1.PodSucceeded || pod.Status.Phase == corev1.PodFailed {
			continue
		}
		// nsMap only contains namespaces that carry an injection label. A pod in any other
		// namespace maps to the zero-value Namespace (no labels), which podReferencesRevision
		// treats as a namespace that doesn't reference a revision - the correct behavior.
		ns := nsMap[pod.Namespace]
		if podReferencesRevision(pod, ns, rev) {
			log.V(2).Info("Revision is referenced by Pod", "Pod", client.ObjectKeyFromObject(&pod))
			return true, nil
		}
	}

	if rev.Name == v1.DefaultRevision && rev.Spec.Values != nil &&
		rev.Spec.Values.SidecarInjectorWebhook != nil &&
		rev.Spec.Values.SidecarInjectorWebhook.EnableNamespacesByDefault != nil &&
		*rev.Spec.Values.SidecarInjectorWebhook.EnableNamespacesByDefault {
		return true, nil
	}

	log.V(2).Info("Revision is not referenced by any Pod or Namespace")
	return false, nil
}

func namespaceReferencesRevision(ns corev1.Namespace, rev *v1.IstioRevision) bool {
	return rev.Name == revision.GetReferencedRevisionFromNamespace(ns.Labels)
}

func podReferencesRevision(pod corev1.Pod, ns corev1.Namespace, rev *v1.IstioRevision) bool {
	if rev.Name == revision.GetInjectedRevisionFromPod(pod.GetAnnotations()) {
		return true
	}
	if revision.GetReferencedRevisionFromNamespace(ns.Labels) == "" &&
		rev.Name == revision.GetReferencedRevisionFromPod(pod.GetLabels()) {
		return true
	}
	return false
}

func istiodDeploymentKey(rev *v1.IstioRevision) client.ObjectKey {
	name := "istiod"
	if rev.Spec.Values != nil && rev.Spec.Values.Revision != nil && *rev.Spec.Values.Revision != "" {
		name += "-" + *rev.Spec.Values.Revision
	}

	return client.ObjectKey{
		Namespace: rev.Spec.Namespace,
		Name:      name,
	}
}

func injectionWebhookKey(rev *v1.IstioRevision) client.ObjectKey {
	name := "istio-sidecar-injector"
	if rev.Spec.Values != nil && rev.Spec.Values.Revision != nil && *rev.Spec.Values.Revision != "" {
		name += "-" + *rev.Spec.Values.Revision
	}
	if rev.Spec.Namespace != "istio-system" {
		name += "-" + rev.Spec.Namespace
	}
	return client.ObjectKey{
		Name: name,
	}
}

func (r *Reconciler) mapNamespaceToReconcileRequest(ctx context.Context, ns client.Object) []reconcile.Request {
	log := logf.FromContext(ctx)
	var requests []reconcile.Request

	// Check if any IstioRevision references this namespace in .spec.namespace
	revList := v1.IstioRevisionList{}
	if err := r.Client.List(ctx, &revList); err != nil {
		log.Error(err, "failed to list IstioRevisions")
		return nil
	}
	for _, rev := range revList.Items {
		if rev.Spec.Namespace == ns.GetName() {
			requests = append(requests, reconcile.Request{Name: rev.Name})
		}
	}

	// Check if the namespace references an IstioRevision in its labels
	revisionName := revision.GetReferencedRevisionFromNamespace(ns.GetLabels())
	if revisionName != "" {
		requests = append(requests, reconcile.Request{Name: revisionName})
	}
	return requests
}

// mapPodToReconcileRequest will collect all referenced revisions from a pod and trigger reconciliation if there are any
func (r *Reconciler) mapPodToReconcileRequest(ctx context.Context, pod client.Object) []reconcile.Request {
	revisionNames := []string{}
	revisionName := revision.GetInjectedRevisionFromPod(pod.GetAnnotations())
	if revisionName != "" {
		revisionNames = append(revisionNames, revisionName)
	} else {
		revisionName = revision.GetReferencedRevisionFromPod(pod.GetLabels())
		if revisionName != "" {
			revisionNames = append(revisionNames, revisionName)
		}
	}

	if len(revisionNames) > 0 {
		reqs := []reconcile.Request{}
		for _, revName := range revisionNames {
			reqs = append(reqs, reconcile.Request{Name: revName})
		}
		return reqs
	}
	return nil
}

func (r *Reconciler) mapRevisionTagToReconcileRequest(ctx context.Context, revisionTag client.Object) []reconcile.Request {
	tag, ok := revisionTag.(*v1.IstioRevisionTag)
	if ok && tag.Status.IstioRevision != "" {
		return []reconcile.Request{{Name: tag.Status.IstioRevision}}
	}
	return nil
}

// mapIstioCniToReconcileRequests returns reconcile requests for all IstioRevisions that depend on IstioCNI
func (r *Reconciler) mapIstioCniToReconcileRequests(ctx context.Context, _ client.Object) []reconcile.Request {
	list := v1.IstioRevisionList{}
	if err := r.Client.List(ctx, &list); err != nil {
		return nil
	}
	var reqs []reconcile.Request
	for _, rev := range list.Items {
		if revision.DependsOnIstioCNI(&rev, r.Config) {
			reqs = append(reqs, reconcile.Request{Name: rev.Name})
		}
	}
	return reqs
}

// mapZTunnelToReconcileRequests returns reconcile requests for all IstioRevisions that depend on ZTunnel
func (r *Reconciler) mapZTunnelToReconcileRequests(ctx context.Context, _ client.Object) []reconcile.Request {
	list := v1.IstioRevisionList{}
	if err := r.Client.List(ctx, &list); err != nil {
		return nil
	}
	var reqs []reconcile.Request
	for _, rev := range list.Items {
		if revision.DependsOnZTunnel(&rev, r.Config) {
			reqs = append(reqs, reconcile.Request{Name: rev.Name})
		}
	}
	return reqs
}

func wrapEventHandler(logger logr.Logger, handler handler.EventHandler) handler.EventHandler {
	return enqueuelogger.WrapIfNecessary(v1.IstioRevisionKind, logger, handler)
}

// TODO: find a better way to obtain the releases of a revision. This duplicates the rules
// that IstiodReconciler.Install and Uninstall apply, so every change to which charts a
// revision manages has to be mirrored here. Getting it wrong is silent: a release this
// function omits is never probed and its damage waits for the backstop, while one it lists
// but Install no longer creates reads as permanently missing and makes every reconciliation
// apply. Options are to have Install report the releases it touched and record them with the
// apply, or to drive Install, Uninstall and this function from one declarative list.
func releasesForRevision(operatorNamespace string, rev *v1.IstioRevision) []chartstate.Release {
	releases := []chartstate.Release{{
		Namespace: rev.Spec.Namespace,
		Name:      sharedreconcile.GetReleaseName(rev.Name, constants.IstiodChartName),
	}}
	if rev.Name == v1.DefaultRevision {
		releases = append(releases, chartstate.Release{
			Namespace: operatorNamespace,
			Name:      sharedreconcile.GetReleaseName(rev.Name, constants.BaseChartName),
		})
	}
	return releases
}
