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

package chartdrift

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

// MarkingHandler wraps delegate so that events which could have changed a chart-owned
// resource call markDirty with the name of the owning controller resource.
//
// Marking is decided separately from enqueueing, and is strictly narrower. A Deployment whose
// status changed must still wake the controller, because a status condition may be computed
// from that status, but its status is not something the chart sets and so cannot be drift.
// Putting this filter in the watch predicate instead would suppress the reconciliation as
// well.
type MarkingHandler struct {
	delegate  handler.EventHandler
	markDirty func(resourceName string)
}

var _ handler.EventHandler = &MarkingHandler{}

// NewMarkingHandler wraps delegate so that events which could have changed a chart-owned
// resource call markDirty with the name of the owning controller resource.
func NewMarkingHandler(delegate handler.EventHandler, markDirty func(resourceName string)) handler.EventHandler {
	return &MarkingHandler{delegate: delegate, markDirty: markDirty}
}

// Create marks on every create. During the initial informer sync this marks every controller
// resource once, which is intended: it is how a restarted operator repairs drift that
// happened while it was down.
func (h *MarkingHandler) Create(ctx context.Context, e event.TypedCreateEvent[client.Object],
	q workqueue.TypedRateLimitingInterface[reconcile.Request],
) {
	h.delegate.Create(ctx, e, h.wrapQueue(q, true))
}

// Update marks only when something the chart owns changed. An apply of its own eventually
// produces update events, which cost one further apply that changes nothing and produces no
// further events, so this converges rather than looping.
func (h *MarkingHandler) Update(ctx context.Context, e event.TypedUpdateEvent[client.Object],
	q workqueue.TypedRateLimitingInterface[reconcile.Request],
) {
	h.delegate.Update(ctx, e, h.wrapQueue(q, resourceChanged(e.ObjectOld, e.ObjectNew)))
}

// Delete marks unconditionally: a chart-owned resource that is gone is a drift.
func (h *MarkingHandler) Delete(ctx context.Context, e event.TypedDeleteEvent[client.Object],
	q workqueue.TypedRateLimitingInterface[reconcile.Request],
) {
	h.delegate.Delete(ctx, e, h.wrapQueue(q, true))
}

// Generic events are not produced for these watches; they are passed through without
// marking.
func (h *MarkingHandler) Generic(ctx context.Context, e event.TypedGenericEvent[client.Object],
	q workqueue.TypedRateLimitingInterface[reconcile.Request],
) {
	h.delegate.Generic(ctx, e, h.wrapQueue(q, false))
}

func (h *MarkingHandler) wrapQueue(
	q workqueue.TypedRateLimitingInterface[reconcile.Request], isDrift bool,
) workqueue.TypedRateLimitingInterface[reconcile.Request] {
	if !isDrift {
		return q
	}
	return enqueuelogger.NewAdditionNotifierQueue(q, func(request reconcile.Request) {
		h.markDirty(request.Name)
	})
}

func resourceChanged(oldObj, newObj client.Object) bool {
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

	if u, ok := obj.(*unstructured.Unstructured); ok {
		unstructured.RemoveNestedField(u.Object, "status")
		return
	}
	value := reflect.ValueOf(obj).Elem()
	if status := value.FieldByName("Status"); status.IsValid() && status.CanSet() {
		status.Set(reflect.Zero(status.Type()))
	}
}
