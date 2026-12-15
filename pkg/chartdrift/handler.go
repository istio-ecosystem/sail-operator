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

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/client-go/util/workqueue"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
)

type workQueue = workqueue.TypedRateLimitingInterface[reconcile.Request]

// NameMapper reports which controller resources an event on obj is drift for. It has to
// agree with what the delegate handler enqueues for the same object.
type NameMapper func(ctx context.Context, obj client.Object) []string

// MarkingHandler calls markDirty for the controller resources an event concerns, then passes
// the event to delegate.
//
// Marking is decided separately from enqueueing, and is strictly narrower. A Deployment whose
// status changed must still wake the controller, because a status condition may be computed
// from that status, but its status is not something the chart sets and so cannot be drift.
// Putting this filter in the watch predicate instead would suppress the reconciliation as
// well.
//
// Marking first is what makes it safe. The delegate enqueues, and from that moment a worker
// may dequeue the request and decide whether to apply; a mark that arrives after that
// decision is a drift repair that never happens.
type MarkingHandler struct {
	delegate  handler.EventHandler
	names     NameMapper
	markDirty func(resourceName string)
}

var _ handler.EventHandler = &MarkingHandler{}

func NewMarkingHandler(delegate handler.EventHandler, names NameMapper, markDirty func(resourceName string)) handler.EventHandler {
	return &MarkingHandler{delegate: delegate, names: names, markDirty: markDirty}
}

// Create marks on every create. During the initial informer sync this marks every controller
// resource once, which is intended: it is how a restarted operator repairs drift that
// happened while it was down.
func (h *MarkingHandler) Create(ctx context.Context, e event.TypedCreateEvent[client.Object], q workQueue) {
	h.mark(ctx, e.Object)
	h.delegate.Create(ctx, e, q)
}

// Update marks only when something the chart owns changed. An apply of its own eventually
// produces update events, which cost one further apply that changes nothing and produces no
// further events, so this converges rather than looping.
func (h *MarkingHandler) Update(ctx context.Context, e event.TypedUpdateEvent[client.Object], q workQueue) {
	if resourceChanged(e.ObjectOld, e.ObjectNew) {
		h.mark(ctx, e.ObjectNew)
	}
	h.delegate.Update(ctx, e, q)
}

// Delete marks unconditionally: a chart-owned resource that is gone is a drift.
func (h *MarkingHandler) Delete(ctx context.Context, e event.TypedDeleteEvent[client.Object], q workQueue) {
	h.mark(ctx, e.Object)
	h.delegate.Delete(ctx, e, q)
}

// Generic events are not produced for these watches; they are passed through without
// marking.
func (h *MarkingHandler) Generic(ctx context.Context, e event.TypedGenericEvent[client.Object], q workQueue) {
	h.delegate.Generic(ctx, e, q)
}

func (h *MarkingHandler) mark(ctx context.Context, obj client.Object) {
	for _, name := range h.names(ctx, obj) {
		h.markDirty(name)
	}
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

// ControllerOwnerNames maps an object to the name of its controller owner, when that owner is
// of the given kind. It mirrors what handler.EnqueueRequestForOwner with OnlyControllerOwner
// enqueues for a cluster-scoped owner.
func ControllerOwnerNames(apiVersion, kind string) NameMapper {
	return func(_ context.Context, obj client.Object) []string {
		owner := metav1.GetControllerOf(obj)
		if owner == nil || owner.APIVersion != apiVersion || owner.Kind != kind {
			return nil
		}
		return []string{owner.Name}
	}
}

// RequestNames adapts the map function of a handler.EnqueueRequestsFromMapFunc watch, so that
// marking and enqueueing cannot disagree about which resources an event concerns.
func RequestNames(mapFunc handler.MapFunc) NameMapper {
	return func(ctx context.Context, obj client.Object) []string {
		requests := mapFunc(ctx, obj)
		names := make([]string, 0, len(requests))
		for _, request := range requests {
			names = append(names, request.Name)
		}
		return names
	}
}
