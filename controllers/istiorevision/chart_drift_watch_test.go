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
	"testing"
	"time"

	v1 "github.com/istio-ecosystem/sail-operator/api/v1"
	"github.com/istio-ecosystem/sail-operator/pkg/chartdrift"
	. "github.com/onsi/gomega"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/util/workqueue"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
)

// TestDriftMarkingHandler is the specification of which events on chart-owned resources
// count as drift.
//
// Two things are asserted for every case, and they are not the same thing: whether the
// revision is enqueued for reconciliation at all, and whether that reconciliation has to
// render and apply the Helm charts. The handler must never narrow the first.
func TestDriftMarkingHandler(t *testing.T) {
	istiod := func(mutate func(*appsv1.Deployment)) *appsv1.Deployment {
		d := &appsv1.Deployment{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "istiod",
				Namespace: "istio-system",
				Labels:    map[string]string{"app": "istiod"},
			},
			Spec:   appsv1.DeploymentSpec{Replicas: new(int32(1))},
			Status: appsv1.DeploymentStatus{ReadyReplicas: 1},
		}
		if mutate != nil {
			mutate(d)
		}
		return d
	}

	tests := []struct {
		name      string
		mutate    func(*appsv1.Deployment)
		wantDirty bool
	}{
		{
			name:      "an edit to the spec is drift",
			mutate:    func(d *appsv1.Deployment) { d.Spec.Replicas = new(int32(5)) },
			wantDirty: true,
		},
		{
			name:      "an edit to the labels is drift",
			mutate:    func(d *appsv1.Deployment) { d.Labels["app"] = "tampered" },
			wantDirty: true,
		},
		{
			name:      "an edit to the owner references is drift",
			mutate:    func(d *appsv1.Deployment) { d.OwnerReferences = []metav1.OwnerReference{{Name: "someone-else"}} },
			wantDirty: true,
		},
		{
			// istiod pods coming and going rewrite the Deployment status constantly. The
			// chart does not set the status, so it cannot have drifted; but the Ready
			// condition is computed from it, so the reconciliation still has to happen.
			name:      "a status change is not drift",
			mutate:    func(d *appsv1.Deployment) { d.Status.ReadyReplicas = 0 },
			wantDirty: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := NewWithT(t)
			marked, queue := newRecordingHandler()

			queue.handler.Update(context.Background(), event.UpdateEvent{
				ObjectOld: istiod(nil),
				ObjectNew: istiod(tt.mutate),
			}, queue)

			g.Expect(queue.added).To(ConsistOf("default"), "every event must still reconcile the revision")
			if tt.wantDirty {
				g.Expect(*marked).To(ConsistOf("default"))
			} else {
				g.Expect(*marked).To(BeEmpty())
			}
		})
	}

	// Kinds with no generation and no status of their own. metadata.generation never moves
	// for these, so a filter that looks at it alone would let an edit through unrepaired —
	// and the mesh config living in a ConfigMap makes that the most consequential edit
	// there is.
	t.Run("an edit to a resource without a generation is drift", func(t *testing.T) {
		g := NewWithT(t)
		marked, queue := newRecordingHandler()

		meshConfig := func(data string) *corev1.ConfigMap {
			return &corev1.ConfigMap{
				ObjectMeta: metav1.ObjectMeta{Name: "istio", Namespace: "istio-system"},
				Data:       map[string]string{"mesh": data},
			}
		}
		queue.handler.Update(context.Background(), event.UpdateEvent{
			ObjectOld: meshConfig("trustDomain: cluster.local"),
			ObjectNew: meshConfig("trustDomain: tampered"),
		}, queue)

		g.Expect(queue.added).To(ConsistOf("default"))
		g.Expect(*marked).To(ConsistOf("default"))
	})

	t.Run("a resync that changed nothing is not drift", func(t *testing.T) {
		g := NewWithT(t)
		marked, queue := newRecordingHandler()

		// Only the fields the API server rewrites on any write differ.
		old := istiod(nil)
		resynced := istiod(func(d *appsv1.Deployment) {
			d.ResourceVersion = "99999"
			d.ManagedFields = []metav1.ManagedFieldsEntry{{Manager: "kubectl"}}
		})
		queue.handler.Update(context.Background(), event.UpdateEvent{ObjectOld: old, ObjectNew: resynced}, queue)

		g.Expect(*marked).To(BeEmpty())
	})

	t.Run("a deleted resource is drift", func(t *testing.T) {
		g := NewWithT(t)
		marked, queue := newRecordingHandler()

		queue.handler.Delete(context.Background(), event.DeleteEvent{Object: istiod(nil)}, queue)

		g.Expect(queue.added).To(ConsistOf("default"))
		g.Expect(*marked).To(ConsistOf("default"))
	})

	t.Run("a created resource is drift", func(t *testing.T) {
		g := NewWithT(t)
		marked, queue := newRecordingHandler()

		// This also covers the initial informer sync after a restart: every revision is
		// marked once, which reapplies the charts and repairs anything that changed while
		// the operator was down.
		queue.handler.Create(context.Background(), event.CreateEvent{Object: istiod(nil)}, queue)

		g.Expect(queue.added).To(ConsistOf("default"))
		g.Expect(*marked).To(ConsistOf("default"))
	})

	t.Run("marks before the request reaches the queue", func(t *testing.T) {
		g := NewWithT(t)
		marked, queue := newRecordingHandler()

		queue.handler.Delete(context.Background(), event.DeleteEvent{Object: istiod(nil)}, queue)

		g.Expect(*marked).To(ConsistOf("default"))
		// Once a request is on the queue a worker can pick it up, and the reconciliation it
		// runs decides whether to apply the charts. A mark that lands after that decision is
		// a drift repair that never happens.
		g.Expect(queue.marksWhenAdded).To(Equal([]int{1}), "the mark must already be in place when the request is enqueued")
	})

	t.Run("marks every revision the event concerns", func(t *testing.T) {
		g := NewWithT(t)
		marked := &[]string{}
		// One event can concern several revisions, as it can on the EndpointSlice watch.
		names := func(_ context.Context, _ client.Object) []string { return []string{"rev-a", "rev-b"} }
		h := chartdrift.NewMarkingHandler(handler.Funcs{}, names, func(name string) { *marked = append(*marked, name) })

		h.Delete(context.Background(), event.DeleteEvent{Object: istiod(nil)}, &recordingQueue{})

		g.Expect(*marked).To(ConsistOf("rev-a", "rev-b"))
	})
}

func TestControllerOwnerNames(t *testing.T) {
	names := chartdrift.ControllerOwnerNames(v1.GroupVersion.String(), v1.IstioRevisionKind)

	owned := func(refs ...metav1.OwnerReference) client.Object {
		return &appsv1.Deployment{ObjectMeta: metav1.ObjectMeta{Name: "istiod", OwnerReferences: refs}}
	}
	revisionRef := metav1.OwnerReference{
		APIVersion: v1.GroupVersion.String(),
		Kind:       v1.IstioRevisionKind,
		Name:       "default",
		Controller: new(true),
	}

	tests := []struct {
		name  string
		obj   client.Object
		want  []string
		owner metav1.OwnerReference
	}{
		{
			name: "a revision is its controller owner",
			obj:  owned(revisionRef),
			want: []string{"default"},
		},
		{
			name: "no owner at all",
			obj:  owned(),
			want: nil,
		},
		{
			name: "a non-controller revision owner is not enqueued either",
			obj:  owned(metav1.OwnerReference{APIVersion: v1.GroupVersion.String(), Kind: v1.IstioRevisionKind, Name: "default"}),
			want: nil,
		},
		{
			name: "a controller owner of another kind",
			obj:  owned(metav1.OwnerReference{APIVersion: "apps/v1", Kind: "ReplicaSet", Name: "rs", Controller: new(true)}),
			want: nil,
		},
		{
			name: "a controller owner of the same kind in another group",
			obj:  owned(metav1.OwnerReference{APIVersion: "example.com/v1", Kind: v1.IstioRevisionKind, Name: "default", Controller: new(true)}),
			want: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := NewWithT(t)
			g.Expect(names(context.Background(), tt.obj)).To(Equal(tt.want))
		})
	}
}

// newRecordingHandler returns a handler whose delegate enqueues the "default" revision for
// any event, along with the queue it writes to.
func newRecordingHandler() (*[]string, *recordingQueue) {
	marked := &[]string{}
	enqueueDefault := func(_ context.Context, q workqueue.TypedRateLimitingInterface[reconcile.Request]) {
		q.Add(reconcile.Request{NamespacedName: client.ObjectKey{Name: "default"}})
	}
	delegate := handler.Funcs{
		CreateFunc: func(ctx context.Context, _ event.CreateEvent, q workqueue.TypedRateLimitingInterface[reconcile.Request]) {
			enqueueDefault(ctx, q)
		},
		UpdateFunc: func(ctx context.Context, _ event.UpdateEvent, q workqueue.TypedRateLimitingInterface[reconcile.Request]) {
			enqueueDefault(ctx, q)
		},
		DeleteFunc: func(ctx context.Context, _ event.DeleteEvent, q workqueue.TypedRateLimitingInterface[reconcile.Request]) {
			enqueueDefault(ctx, q)
		},
	}
	q := &recordingQueue{marked: marked}
	names := func(_ context.Context, _ client.Object) []string { return []string{"default"} }
	q.handler = chartdrift.NewMarkingHandler(delegate, names, func(name string) { *marked = append(*marked, name) })
	return marked, q
}

// recordingQueue records the names added to it and panics on anything else, so that an
// unexpected queue interaction fails loudly rather than silently. It also records how many
// marks had been made by the time each request arrived, which is what makes the ordering
// between the two observable.
type recordingQueue struct {
	workqueue.TypedRateLimitingInterface[reconcile.Request]
	handler        handler.EventHandler
	added          []string
	marked         *[]string
	marksWhenAdded []int
}

func (q *recordingQueue) Add(item reconcile.Request) {
	q.added = append(q.added, item.Name)
	if q.marked != nil {
		q.marksWhenAdded = append(q.marksWhenAdded, len(*q.marked))
	}
}

func (q *recordingQueue) AddAfter(item reconcile.Request, _ time.Duration) {
	q.Add(item)
}

func (q *recordingQueue) AddRateLimited(item reconcile.Request) {
	q.Add(item)
}
