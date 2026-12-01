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
	"reflect"

	"github.com/istio-ecosystem/sail-operator/pkg/enqueuelogger"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/client-go/util/workqueue"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
)

// driftMarkingHandler wraps the handler that maps events on chart-owned resources back to
// their IstioRevision, and records that the revision needs a full Helm apply.
//
// A reconcile request says nothing about what produced it, so the trigger has to be captured
// where it is still known: in the watch. Every revision whose resources changed is marked
// here, and the reconciler applies the charts for exactly those revisions. Nothing has to be
// read back from the cluster to work out what happened.
//
// Marking is decided separately from enqueueing, and is strictly narrower. An istiod
// Deployment whose status changed must still wake the controller, because the Ready
// condition is computed from that status, but its status is not something the chart sets and
// so cannot be drift. Putting this filter in the watch predicate instead would suppress the
// reconciliation as well.
type driftMarkingHandler struct {
	delegate  handler.EventHandler
	markDirty func(revName string)
}

var _ handler.EventHandler = &driftMarkingHandler{}

// newDriftMarkingHandler wraps delegate so that events which could have changed a
// chart-owned resource call markDirty with the name of the owning IstioRevision.
func newDriftMarkingHandler(delegate handler.EventHandler, markDirty func(revName string)) handler.EventHandler {
	return &driftMarkingHandler{delegate: delegate, markDirty: markDirty}
}

// Create marks on every create. During the initial informer sync this marks every revision
// once, which is intended: it is how a restarted operator repairs drift that happened while
// it was down.
func (h *driftMarkingHandler) Create(ctx context.Context, e event.TypedCreateEvent[client.Object],
	q workqueue.TypedRateLimitingInterface[reconcile.Request],
) {
	h.delegate.Create(ctx, e, h.wrapQueue(q, true))
}

// Update marks only when something the chart owns changed. An apply of its own eventually
// produces update events, which cost one further apply that changes nothing and produces no
// further events, so this converges rather than looping.
func (h *driftMarkingHandler) Update(ctx context.Context, e event.TypedUpdateEvent[client.Object],
	q workqueue.TypedRateLimitingInterface[reconcile.Request],
) {
	h.delegate.Update(ctx, e, h.wrapQueue(q, chartResourceChanged(e.ObjectOld, e.ObjectNew)))
}

// Delete marks unconditionally: a chart-owned resource that is gone is the clearest drift
// there is.
func (h *driftMarkingHandler) Delete(ctx context.Context, e event.TypedDeleteEvent[client.Object],
	q workqueue.TypedRateLimitingInterface[reconcile.Request],
) {
	h.delegate.Delete(ctx, e, h.wrapQueue(q, true))
}

// Generic events are not produced for these watches; they are passed through without
// marking.
func (h *driftMarkingHandler) Generic(ctx context.Context, e event.TypedGenericEvent[client.Object],
	q workqueue.TypedRateLimitingInterface[reconcile.Request],
) {
	h.delegate.Generic(ctx, e, h.wrapQueue(q, false))
}

// wrapQueue returns a queue that marks each revision the delegate enqueues. Going through
// the queue rather than resolving the owner here reuses the delegate's own mapping, so the
// set of marked revisions is exactly the set that gets reconciled.
func (h *driftMarkingHandler) wrapQueue(
	q workqueue.TypedRateLimitingInterface[reconcile.Request], isDrift bool,
) workqueue.TypedRateLimitingInterface[reconcile.Request] {
	if !isDrift {
		return q
	}
	return enqueuelogger.NewAdditionNotifierQueue(q, func(request reconcile.Request) {
		h.markDirty(request.Name)
	})
}

// chartResourceChanged reports whether an update to a chart-owned resource changed anything
// the chart is responsible for.
//
// Both objects come from the same informer, so they have been through identical API server
// defaulting and admission, and comparing them directly is meaningful — unlike comparing a
// live object against a freshly rendered manifest, where the defaults the server filled in
// make every resource look changed.
//
// What is cleared first is what the API server rewrites on any write at all. Everything
// else is treated as drift, including fields of kinds that have no generation or status of
// their own: a ConfigMap's data and a Role's rules are exactly the sort of thing an operator
// edits by hand, and metadata.generation never moves for either.
func chartResourceChanged(oldObj, newObj client.Object) bool {
	oldCopy, oldOK := oldObj.DeepCopyObject().(client.Object)
	newCopy, newOK := newObj.DeepCopyObject().(client.Object)
	if !oldOK || !newOK {
		// Undecidable, so assume the worst: a redundant apply is cheap, unrepaired drift is
		// not.
		return true
	}

	clearFieldsRewrittenOnEveryUpdate(oldCopy)
	clearFieldsRewrittenOnEveryUpdate(newCopy)
	return !reflect.DeepEqual(oldCopy, newCopy)
}

func clearFieldsRewrittenOnEveryUpdate(obj client.Object) {
	obj.SetResourceVersion("")
	obj.SetManagedFields(nil)

	// Status is written by whichever controller owns the resource, never by the chart.
	if u, ok := obj.(*unstructured.Unstructured); ok {
		unstructured.RemoveNestedField(u.Object, "status")
		return
	}
	value := reflect.ValueOf(obj).Elem()
	if status := value.FieldByName("Status"); status.IsValid() && status.CanSet() {
		status.Set(reflect.Zero(status.Type()))
	}
}
