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
	"path"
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
	"github.com/istio-ecosystem/sail-operator/pkg/reconciler"
	"github.com/istio-ecosystem/sail-operator/pkg/revision"
	"github.com/istio-ecosystem/sail-operator/pkg/validation"
	"github.com/istio-ecosystem/sail-operator/pkg/watches"
	admissionv1 "k8s.io/api/admissionregistration/v1"
	corev1 "k8s.io/api/core/v1"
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
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
)

const (
	revisionTagsChartName = "revisiontags"
)

// Reconciler reconciles an IstioRevisionTag object
type Reconciler struct {
	client.Client
	Scheme       *runtime.Scheme
	Config       config.ReconcilerConfig
	ChartManager helm.ChartReconciler

	// chartState decides whether a reconciliation has to render and apply the Helm charts.
	chartState *chartstate.StateStore
	// chartFingerprints hashes the chart directories shipped in the operator image.
	chartFingerprints *chartstate.FingerprintCache
}

func NewReconciler(reconcilerCfg config.ReconcilerConfig, client client.Client, scheme *runtime.Scheme, chartManager helm.ChartReconciler) *Reconciler {
	return &Reconciler{
		Client:            client,
		Scheme:            scheme,
		Config:            reconcilerCfg,
		ChartManager:      chartManager,
		chartState:        chartstate.NewStateStore(chartstate.DefaultBackstopInterval),
		chartFingerprints: chartstate.NewFingerprintCache(reconcilerCfg.ResourceFS),
	}
}

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
//
// For more details, check Reconcile and its Result here:
// - https://pkg.go.dev/sigs.k8s.io/controller-runtime@v0.14.1/pkg/reconcile
func (r *Reconciler) Reconcile(ctx context.Context, tag *v1.IstioRevisionTag) (ctrl.Result, error) {
	log := logf.FromContext(ctx).WithValues("IstioRevisionTag", tag.Name)

	rev, result, reconcileErr := r.doReconcile(ctx, tag)

	log.Info("Reconciliation done. Updating status.")
	statusErr := r.updateStatus(ctx, tag, rev, reconcileErr)

	return result, errors.Join(reconcileErr, statusErr)
}

func (r *Reconciler) doReconcile(ctx context.Context, tag *v1.IstioRevisionTag) (*v1.IstioRevision, ctrl.Result, error) {
	log := logf.FromContext(ctx).WithValues("IstioRevisionTag", tag.Name)
	if err := r.validate(ctx, tag); err != nil {
		return nil, ctrl.Result{}, err
	}

	log.Info("Retrieving referenced IstioRevision for IstioRevisionTag")
	rev, err := revision.GetIstioRevisionFromTargetReference(ctx, r.Client, tag.Spec.TargetRef)
	if rev == nil || err != nil {
		return nil, ctrl.Result{}, err
	}

	if revision.IsUsingRemoteControlPlane(rev) {
		return nil, ctrl.Result{}, reconciler.NewValidationError("IstioRevisionTag cannot reference a remote IstioRevision")
	}

	// if the IstioRevision's namespace changes, we need to completely reinstall the tag
	if tag.Status.IstiodNamespace != "" && tag.Status.IstiodNamespace != rev.Spec.Namespace {
		if err := r.uninstallHelmCharts(ctx, tag); err != nil {
			return nil, ctrl.Result{}, err
		}
	}

	decision, err := r.decideChartApply(ctx, tag, rev)
	if err != nil {
		return nil, ctrl.Result{}, err
	}
	if !decision.Apply {
		log.V(2).Info("Skipping Helm chart installation; no change since last apply")
		return rev, ctrl.Result{RequeueAfter: decision.RequeueAfter}, nil
	}

	log.Info("Installing Helm chart", "reason", decision.Reason)
	if err := r.installHelmCharts(ctx, tag, rev); err != nil {
		return nil, ctrl.Result{}, err
	}
	r.chartState.RecordSuccess(decision, time.Now())
	return rev, ctrl.Result{RequeueAfter: chartstate.DefaultBackstopInterval}, nil
}

func (r *Reconciler) Finalize(ctx context.Context, tag *v1.IstioRevisionTag) error {
	r.chartState.Forget(tag.Name)
	return r.uninstallHelmCharts(ctx, tag)
}

func (r *Reconciler) validate(ctx context.Context, tag *v1.IstioRevisionTag) error {
	if tag.Spec.TargetRef.Kind == "" || tag.Spec.TargetRef.Name == "" {
		return reconciler.NewValidationError("spec.targetRef not set")
	}
	rev := v1.IstioRevision{}
	if err := r.Client.Get(ctx, types.NamespacedName{Name: tag.Name}, &rev); err == nil {
		if validation.ResourceTakesPrecedence(&rev.ObjectMeta, &tag.ObjectMeta) {
			return reconciler.NewNameAlreadyExistsError("an IstioRevision exists with this name", nil)
		}
	} else if !apierrors.IsNotFound(err) {
		return err
	}
	if tag.Spec.TargetRef.Kind == v1.IstioKind {
		i := v1.Istio{}
		if err := r.Client.Get(ctx, types.NamespacedName{Name: tag.Spec.TargetRef.Name}, &i); err != nil {
			if apierrors.IsNotFound(err) {
				return reconciler.NewReferenceNotFoundError("referenced Istio resource does not exist", err)
			}
			return reconciler.NewValidationError("failed to get referenced Istio resource: " + err.Error())
		}
	} else if tag.Spec.TargetRef.Kind == v1.IstioRevisionKind {
		if err := r.Client.Get(ctx, types.NamespacedName{Name: tag.Spec.TargetRef.Name}, &rev); err != nil {
			if apierrors.IsNotFound(err) {
				return reconciler.NewReferenceNotFoundError("referenced IstioRevision resource does not exist", err)
			}
			return reconciler.NewValidationError("failed to get referenced IstioRevision resource: " + err.Error())
		}
	}
	return nil
}

func (r *Reconciler) installHelmCharts(ctx context.Context, tag *v1.IstioRevisionTag, rev *v1.IstioRevision) error {
	ownerReference := metav1.OwnerReference{
		APIVersion:         v1.GroupVersion.String(),
		Kind:               v1.IstioRevisionTagKind,
		Name:               tag.Name,
		UID:                tag.UID,
		Controller:         new(true),
		BlockOwnerDeletion: new(true),
	}

	values, err := valuesForTag(tag, rev)
	if err != nil {
		return err
	}

	_, err = r.ChartManager.UpgradeOrInstallChart(ctx, r.Config.ResourceFS, r.getChartPath(rev, revisionTagsChartName),
		values, rev.Spec.Namespace, getReleaseName(tag, revisionTagsChartName), &ownerReference)
	if err != nil {
		return fmt.Errorf("failed to install/update Helm chart %q: %w", revisionTagsChartName, err)
	}
	if tag.Name == v1.DefaultRevisionTag {
		if err := values.Set("defaultRevision", rev.Name); err != nil {
			return err
		}
		_, err := r.ChartManager.UpgradeOrInstallChart(ctx, r.Config.ResourceFS, r.getChartPath(rev, constants.BaseChartName),
			values, r.Config.OperatorNamespace, getReleaseName(tag, constants.BaseChartName), &ownerReference)
		if err != nil {
			return fmt.Errorf("failed to install/update Helm chart %q: %w", constants.BaseChartName, err)
		}
	}
	return nil
}

type chartRenderInputs struct {
	TagName           string         `json:"tagName"`
	RevisionName      string         `json:"revisionName"`
	Version           string         `json:"version"`
	Namespace         string         `json:"namespace"`
	OperatorNamespace string         `json:"operatorNamespace"`
	Values            map[string]any `json:"values"`
	ChartFingerprint  string         `json:"chartFingerprint"`
}

func chartRenderInputsForTag(cfg config.ReconcilerConfig, tag *v1.IstioRevisionTag, rev *v1.IstioRevision, chartFingerprint string) (chartRenderInputs, error) {
	values, err := valuesForTag(tag, rev)
	if err != nil {
		return chartRenderInputs{}, err
	}

	return chartRenderInputs{
		TagName:           tag.Name,
		RevisionName:      rev.Name,
		Version:           rev.Spec.Version,
		Namespace:         rev.Spec.Namespace,
		OperatorNamespace: cfg.OperatorNamespace,
		Values:            values,
		ChartFingerprint:  chartFingerprint,
	}, nil
}

func valuesForTag(tag *v1.IstioRevisionTag, rev *v1.IstioRevision) (helm.Values, error) {
	values := helm.FromValues(rev.Spec.Values)
	if values == nil {
		values = helm.Values{}
	}
	if err := values.SetStringSlice("revisionTags", []string{tag.Name}); err != nil {
		return nil, err
	}
	if tag.Name == v1.DefaultRevisionTag {
		if err := values.Set("defaultRevision", rev.Name); err != nil {
			return nil, err
		}
	}
	return values, nil
}

func chartPathsForTag(rev *v1.IstioRevision, tag *v1.IstioRevisionTag) []string {
	paths := []string{path.Join(rev.Spec.Version, "charts", revisionTagsChartName)}
	if tag.Name == v1.DefaultRevisionTag {
		paths = append(paths, path.Join(rev.Spec.Version, "charts", constants.BaseChartName))
	}
	return paths
}

func releasesForTag(operatorNamespace string, tag *v1.IstioRevisionTag, rev *v1.IstioRevision) []chartstate.Release {
	releases := []chartstate.Release{{
		Namespace: rev.Spec.Namespace,
		Name:      getReleaseName(tag, revisionTagsChartName),
	}}
	if tag.Name == v1.DefaultRevisionTag {
		releases = append(releases, chartstate.Release{
			Namespace: operatorNamespace,
			Name:      getReleaseName(tag, constants.BaseChartName),
		})
	}
	return releases
}

func (r *Reconciler) decideChartApply(ctx context.Context, tag *v1.IstioRevisionTag, rev *v1.IstioRevision) (chartstate.Decision, error) {
	fingerprint, err := r.chartFingerprints.Fingerprint(chartPathsForTag(rev, tag))
	if err != nil {
		return chartstate.Decision{}, err
	}

	inputs, err := chartRenderInputsForTag(r.Config, tag, rev, fingerprint)
	if err != nil {
		return chartstate.Decision{}, err
	}
	inputHash, err := chartstate.HashInputs(inputs)
	if err != nil {
		return chartstate.Decision{}, fmt.Errorf("failed to hash chart inputs: %w", err)
	}

	decision := r.chartState.Decide(time.Now(), tag.Name, inputHash)
	if decision.Apply {
		return decision, nil
	}

	reason, err := chartstate.ReleaseApplyReason(ctx, r.ChartManager, releasesForTag(r.Config.OperatorNamespace, tag, rev))
	if err != nil {
		return chartstate.Decision{}, err
	}
	if reason != chartstate.ReasonNone {
		return decision.ApplyFor(reason), nil
	}
	return decision, nil
}

func getReleaseName(tag *v1.IstioRevisionTag, chartName string) string {
	return fmt.Sprintf("%s-%s", tag.Name, chartName)
}

func (r *Reconciler) getChartPath(rev *v1.IstioRevision, chartName string) string {
	return path.Join(rev.Spec.Version, "charts", chartName)
}

func (r *Reconciler) uninstallHelmCharts(ctx context.Context, tag *v1.IstioRevisionTag) error {
	if _, err := r.ChartManager.UninstallChart(ctx, getReleaseName(tag, revisionTagsChartName), tag.Status.IstiodNamespace); err != nil {
		return fmt.Errorf("failed to uninstall Helm chart %q: %w", revisionTagsChartName, err)
	}
	if tag.Name == v1.DefaultRevisionTag {
		if _, err := r.ChartManager.UninstallChart(ctx, getReleaseName(tag, constants.BaseChartName), r.Config.OperatorNamespace); err != nil {
			return fmt.Errorf("failed to uninstall Helm chart %q: %w", constants.BaseChartName, err)
		}
	}
	return nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *Reconciler) SetupWithManager(mgr ctrl.Manager) error {
	logger := mgr.GetLogger().WithName("ctrlr").WithName("revtag")

	// mainObjectHandler handles the IstioRevisionTag watch events
	mainObjectHandler := wrapEventHandler(logger, &handler.EnqueueRequestForObject{})

	// ownedResourceHandler handles resources that are owned by the IstioRevisionTag CR
	// These are the resources the Helm charts create, so besides enqueueing the owning tag,
	// an event here is the signal that the charts have to be applied again to repair
	// whatever changed.
	ownedResourceHandler := chartdrift.NewMarkingHandler(
		wrapEventHandler(logger, handler.EnqueueRequestForOwner(r.Scheme, r.RESTMapper(), &v1.IstioRevisionTag{}, handler.OnlyControllerOwner())),
		r.chartState.MarkDirty)

	// operatorResourcesHandler handles watch events from operator CRDs Istio and IstioRevision
	operatorResourcesHandler := wrapEventHandler(logger, handler.EnqueueRequestsFromMapFunc(r.mapOperatorResourceToReconcileRequest))
	// nsHandler triggers reconciliation in two cases:
	// - when a namespace that references the IstioRevisionTag CR via the istio.io/rev
	//   or istio-injection labels is updated, so that the InUse condition of
	//   the IstioRevisionTag CR is updated.
	nsHandler := wrapEventHandler(logger, handler.EnqueueRequestsFromMapFunc(r.mapNamespaceToReconcileRequest))

	// podHandler handles pods that reference the IstioRevisionTag CR via the istio.io/rev or sidecar.istio.io/inject labels.
	// The handler triggers the reconciliation of the referenced IstioRevision CR so that its InUse condition is updated.
	podHandler := wrapEventHandler(logger, handler.EnqueueRequestsFromMapFunc(r.mapPodToReconcileRequest))

	return ctrl.NewControllerManagedBy(mgr).
		WithOptions(controller.Options{
			LogConstructor: func(req *reconcile.Request) logr.Logger {
				log := logger
				if req != nil {
					log = log.WithValues("IstioRevisionTag", req.Name)
				}
				return log
			},
			MaxConcurrentReconciles: r.Config.MaxConcurrentReconciles,
		}).
		// we use the Watches function instead of For(), so that we can wrap the handler so that events that cause the object to be enqueued are logged
		Watches(&v1.IstioRevisionTag{}, mainObjectHandler).
		Named("istiorevisiontag").
		// watches related to in-use detection
		Watches(&corev1.Namespace{}, nsHandler, builder.WithPredicates(watches.AsPredicate(watches.IgnoreStatusChanges()))).
		Watches(&corev1.Pod{}, podHandler, builder.WithPredicates(watches.AsPredicate(watches.IgnoreStatusChanges()))).

		// cluster-scoped resources
		Watches(&v1.Istio{}, operatorResourcesHandler).
		Watches(&v1.IstioRevision{}, operatorResourcesHandler).
		Watches(&admissionv1.MutatingWebhookConfiguration{}, ownedResourceHandler,
			builder.WithPredicates(watches.AsPredicate(watches.WebhookFilter()))).
		Watches(&admissionv1.ValidatingWebhookConfiguration{}, ownedResourceHandler,
			builder.WithPredicates(watches.AsPredicate(watches.WebhookFilter()))).
		Complete(reconciler.NewStandardReconcilerWithFinalizer[*v1.IstioRevisionTag](r.Client, r.Reconcile, r.Finalize, constants.FinalizerName))
}

func (r *Reconciler) determineStatus(ctx context.Context, tag *v1.IstioRevisionTag,
	rev *v1.IstioRevision, reconcileErr error,
) (v1.IstioRevisionTagStatus, error) {
	var errs errlist.Builder
	reconciledCondition := r.determineReconciledCondition(reconcileErr)

	inUseCondition, err := r.determineInUseCondition(ctx, tag)
	errs.Add(err)

	status := *tag.Status.DeepCopy()
	status.ObservedGeneration = tag.Generation
	if reconciledCondition.Status == metav1.ConditionTrue && rev != nil {
		status.IstiodNamespace = rev.Spec.Namespace
		status.IstioRevision = rev.Name
	}
	status.SetCondition(reconciledCondition)
	status.SetCondition(inUseCondition)
	status.State = reconciler.DeriveState(v1.IstioRevisionTagReasonHealthy, reconciledCondition, inUseCondition)
	return status, errs.Error()
}

func (r *Reconciler) updateStatus(ctx context.Context, tag *v1.IstioRevisionTag, rev *v1.IstioRevision, reconcileErr error) error {
	status, err := r.determineStatus(ctx, tag, rev, reconcileErr)
	return reconciler.UpdateStatus(ctx, r.Client, tag, tag.Status, status, err)
}

func (r *Reconciler) determineReconciledCondition(err error) v1.StatusCondition {
	c := v1.StatusCondition{Type: v1.IstioRevisionTagConditionReconciled}
	if err == nil {
		c.Status = metav1.ConditionTrue
		c.Reason = v1.ConditionReason(v1.IstioRevisionTagConditionReconciled)
	} else {
		c.Status = metav1.ConditionFalse
		c.Message = err.Error()
		switch {
		case reconciler.IsNameAlreadyExistsError(err):
			c.Reason = v1.IstioRevisionTagReasonNameAlreadyExists
		case reconciler.IsReferenceNotFoundError(err):
			c.Reason = v1.IstioRevisionTagReasonReferenceNotFound
		default:
			c.Reason = v1.IstioRevisionTagReasonReconcileError
			c.Message = fmt.Sprintf("error reconciling resource: %v", err)
		}
	}
	return c
}

func (r *Reconciler) determineInUseCondition(ctx context.Context, tag *v1.IstioRevisionTag) (v1.StatusCondition, error) {
	c := v1.StatusCondition{Type: v1.IstioRevisionTagConditionInUse}

	isReferenced, err := r.isRevisionTagReferencedByWorkloads(ctx, tag)
	if err == nil {
		if isReferenced {
			c.Status = metav1.ConditionTrue
			c.Reason = v1.IstioRevisionTagReasonReferencedByWorkloads
			c.Message = "Referenced by at least one pod or namespace"
		} else {
			c.Status = metav1.ConditionFalse
			c.Reason = v1.IstioRevisionTagReasonNotReferenced
			c.Message = "Not referenced by any pod or namespace"
		}
		return c, nil
	}
	c.Status = metav1.ConditionUnknown
	c.Reason = v1.IstioRevisionTagReasonUsageCheckFailed
	c.Message = fmt.Sprintf("failed to determine if revision tag is in use: %v", err)
	return c, fmt.Errorf("failed to determine if IstioRevisionTag is in use: %w", err)
}

func (r *Reconciler) isRevisionTagReferencedByWorkloads(ctx context.Context, tag *v1.IstioRevisionTag) (bool, error) {
	log := logf.FromContext(ctx)
	nsMap, err := revision.ListNamespacesReferencingRevisions(ctx, r.Client)
	if err != nil {
		return false, err
	}
	for _, ns := range nsMap {
		if namespaceReferencesRevisionTag(ns, tag) {
			log.V(2).Info("RevisionTag is referenced by Namespace", "Namespace", ns.Name)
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
		// namespace maps to the zero-value Namespace (no labels), which podReferencesRevisionTag
		// treats as a namespace that doesn't reference a revision - the correct behavior.
		ns := nsMap[pod.Namespace]
		if podReferencesRevisionTag(pod, tag, ns) {
			log.V(2).Info("RevisionTag is referenced by Pod", "Pod", client.ObjectKeyFromObject(&pod))
			return true, nil
		}
	}

	rev, err := revision.GetIstioRevisionFromTargetReference(ctx, r.Client, tag.Spec.TargetRef)
	if err != nil {
		return false, err
	}

	if tag.Name == v1.DefaultRevision && rev.Spec.Values != nil &&
		rev.Spec.Values.SidecarInjectorWebhook != nil &&
		rev.Spec.Values.SidecarInjectorWebhook.EnableNamespacesByDefault != nil &&
		*rev.Spec.Values.SidecarInjectorWebhook.EnableNamespacesByDefault {
		return true, nil
	}

	log.V(2).Info("RevisionTag is not referenced by any Pod or Namespace")
	return false, nil
}

func namespaceReferencesRevisionTag(ns corev1.Namespace, tag *v1.IstioRevisionTag) bool {
	return tag.Name == revision.GetReferencedRevisionFromNamespace(ns.Labels)
}

func podReferencesRevisionTag(pod corev1.Pod, tag *v1.IstioRevisionTag, ns corev1.Namespace) bool {
	return revision.GetReferencedRevisionFromNamespace(ns.Labels) == "" &&
		tag.Name == revision.GetReferencedRevisionFromPod(pod.GetLabels())
}

func (r *Reconciler) mapNamespaceToReconcileRequest(ctx context.Context, ns client.Object) []reconcile.Request {
	var requests []reconcile.Request

	// Check if the namespace references an IstioRevisionTag in its labels
	tag := revision.GetReferencedRevisionFromNamespace(ns.GetLabels())
	if tag != "" {
		requests = append(requests, reconcile.Request{Name: tag})
	}
	return requests
}

func (r *Reconciler) mapPodToReconcileRequest(ctx context.Context, pod client.Object) []reconcile.Request {
	tag := revision.GetReferencedRevisionFromPod(pod.GetLabels())
	if tag != "" {
		return []reconcile.Request{{Name: tag}}
	}
	return nil
}

func (r *Reconciler) mapOperatorResourceToReconcileRequest(ctx context.Context, obj client.Object) []reconcile.Request {
	var revisionName string
	if i, ok := obj.(*v1.Istio); ok && i.Status.ActiveRevisionName != "" {
		revisionName = i.Status.ActiveRevisionName
	} else if rev, ok := obj.(*v1.IstioRevision); ok {
		revisionName = rev.Name
	} else {
		return nil
	}
	tags := v1.IstioRevisionTagList{}
	err := r.Client.List(ctx, &tags, &client.ListOptions{})
	if err != nil {
		return nil
	}
	requests := []reconcile.Request{}
	for _, tag := range tags.Items {
		if tag.Status.IstioRevision == revisionName {
			requests = append(requests, reconcile.Request{Name: tag.Name})
		}
	}
	return requests
}

func wrapEventHandler(logger logr.Logger, handler handler.EventHandler) handler.EventHandler {
	return enqueuelogger.WrapIfNecessary(v1.IstioRevisionTagKind, logger, handler)
}
