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

package chartstate

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/istio-ecosystem/sail-operator/pkg/helm"
	"helm.sh/helm/v4/pkg/release"
	releasecommon "helm.sh/helm/v4/pkg/release/common"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// DefaultBackstopInterval is how long a controller can go without a Helm apply for a
// resource whose inputs have not changed and whose chart-owned resources have reported no
// events. It bounds how long a missed drift event can leave the cluster diverged.
const DefaultBackstopInterval = time.Hour

// Reason records why a Helm apply was performed. It is logged on every apply so that an
// operator can tell a spec change from a drift repair from the backstop.
type Reason string

const (
	ReasonNone           Reason = ""
	ReasonInitial        Reason = "Initial"
	ReasonSpecChanged    Reason = "SpecChanged"
	ReasonDriftDetected  Reason = "DriftDetected"
	ReasonBackstopDue    Reason = "BackstopDue"
	ReasonReleaseMissing Reason = "ReleaseMissing"
	ReasonReleasePending Reason = "ReleasePending"
	ReasonReleaseFailed  Reason = "ReleaseFailed"
)

// ObjectRef identifies the exact version of a controller resource that an apply decision is
// about.
//
// Generation is what makes the decision cheap: the API server bumps it exactly when the spec
// changes, and the spec is the only render input that can change while the operator runs.
// Everything else the charts render from - the operator's own configuration, the detected
// OpenShift version and the charts shipped in its image - is fixed for the lifetime of the
// process, and a restart empties this store, so those changes apply anyway.
//
// UID is what makes Generation trustworthy: generation restarts at 1 for a resource recreated
// under the same name, so without the UID a delete and recreate of an unchanged spec would
// look like nothing had happened. It is a render input in its own right too, since it appears
// in the owner reference stamped on every resource the charts create.
type ObjectRef struct {
	Name       string
	UID        types.UID
	Generation int64
}

// RefOf builds the ObjectRef for a controller resource.
func RefOf(obj client.Object) ObjectRef {
	return ObjectRef{Name: obj.GetName(), UID: obj.GetUID(), Generation: obj.GetGeneration()}
}

// Decision is the outcome of StateStore.Decide. When Apply is false, RequeueAfter is the
// time remaining until the backstop is due.
//
// The unexported fields carry what RecordSuccess needs to retire the attempt; they make the
// decision and the recording of its result refer to the same point in time, which is what
// keeps a drift event that arrives mid-apply from being swallowed.
type Decision struct {
	Apply        bool
	Reason       Reason
	RequeueAfter time.Duration

	ref      ObjectRef
	driftSeq uint64
}

// ApplyFor turns a decision to do nothing into a decision to apply, keeping the attempt it
// captured intact so that RecordSuccess still retires the right one.
func (d Decision) ApplyFor(reason Reason) Decision {
	d.Apply = true
	d.Reason = reason
	d.RequeueAfter = 0
	return d
}

// Release identifies one Helm release owned by a controller resource.
type Release struct {
	Namespace string
	Name      string
}

// ReleaseApplyReason reports whether the state of a Helm release calls for an apply,
// independently of whether the controller resource or its chart-owned resources changed.
//
// A release that is missing, stuck pending or failed is not something that resource watches
// can see: Helm keeps its releases in Secrets that carry no owner reference back to the
// controller resource, and the operator does not watch Secrets. Applying is how the damage is
// repaired: UpgradeOrInstallChart unlocks a pending release and rolls back or reinstalls a
// failed one.
func ReleaseApplyReason(ctx context.Context, chartManager helm.ChartReconciler, releases []Release) (Reason, error) {
	for _, rel := range releases {
		helmRelease, err := chartManager.GetRelease(ctx, rel.Namespace, rel.Name)
		if err != nil {
			return ReasonNone, fmt.Errorf("failed to get Helm release %s/%s: %w", rel.Namespace, rel.Name, err)
		}
		if helmRelease == nil {
			return ReasonReleaseMissing, nil
		}

		accessor, err := release.NewAccessor(helmRelease)
		if err != nil {
			return ReasonNone, fmt.Errorf("failed to read Helm release %s/%s: %w", rel.Namespace, rel.Name, err)
		}
		switch status := releasecommon.Status(accessor.Status()); {
		case status.IsPending(), status == releasecommon.StatusUninstalling:
			return ReasonReleasePending, nil
		case status == releasecommon.StatusFailed:
			return ReasonReleaseFailed, nil
		}
	}
	return ReasonNone, nil
}

// state is what the controller remembers about the last successful Helm apply for one
// resource.
//
// driftSeq counts events seen on the resources the charts own; appliedSeq is the value
// driftSeq had when the last successful apply started. The two differ exactly when a
// chart-owned resource has changed since then, which is the signal to apply again. A counter
// rather than a boolean so that an event arriving while an apply is in flight is not retired
// by that apply: it advances driftSeq past the appliedSeq the apply recorded.
type state struct {
	uid        types.UID
	generation int64
	appliedAt  time.Time
	driftSeq   uint64
	appliedSeq uint64
	applied    bool
}

// StateStore holds the chart apply state for every controller resource.
//
// The state is deliberately in memory only. Losing it on restart costs one Helm apply per
// resource, which is what we would want after a restart anyway: it repairs any drift that
// occurred while the operator was down, which is the one window the watch cannot cover.
type StateStore struct {
	backstop time.Duration

	mu     sync.Mutex
	states map[string]state
}

// NewStateStore creates a state store with the given backstop interval.
func NewStateStore(backstop time.Duration) *StateStore {
	return &StateStore{backstop: backstop, states: map[string]state{}}
}

// MarkDirty records that a resource owned by resourceName's charts has changed, so the next
// reconciliation must render and apply the charts regardless of whether its inputs changed.
func (s *StateStore) MarkDirty(resourceName string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	current := s.states[resourceName]
	current.driftSeq++
	s.states[resourceName] = current
}

// Decide reports whether the Helm charts have to be rendered and applied for this resource.
//
// It does not clear the drift signal. Only a successful apply does, via RecordSuccess, so an
// apply which fails is retried on the next reconciliation instead of being forgotten until
// the backstop.
func (s *StateStore) Decide(now time.Time, ref ObjectRef) Decision {
	s.mu.Lock()
	defer s.mu.Unlock()

	current := s.states[ref.Name]
	decision := Decision{ref: ref, driftSeq: current.driftSeq}

	apply := func(reason Reason) Decision {
		decision.Apply = true
		decision.Reason = reason
		return decision
	}

	switch {
	case !current.applied || current.uid != ref.UID:
		return apply(ReasonInitial)
	case current.generation != ref.Generation:
		return apply(ReasonSpecChanged)
	case current.driftSeq != current.appliedSeq:
		return apply(ReasonDriftDetected)
	case !now.Before(current.appliedAt.Add(s.backstop)):
		return apply(ReasonBackstopDue)
	}

	decision.RequeueAfter = current.appliedAt.Add(s.backstop).Sub(now)
	return decision
}

// RecordSuccess retires the attempt that produced the decision. Drift events that arrived
// while the apply was running are not retired, because they advanced driftSeq past the value
// the decision captured; the next reconciliation applies again. That errs towards one
// redundant apply, never towards leaving drift in place.
func (s *StateStore) RecordSuccess(decision Decision, now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()

	current := s.states[decision.ref.Name]
	current.uid = decision.ref.UID
	current.generation = decision.ref.Generation
	current.appliedAt = now
	current.appliedSeq = decision.driftSeq
	current.applied = true
	s.states[decision.ref.Name] = current
}

// Forget drops the state for a resource that no longer exists so that the store does not grow
// with every revision ever created. A recreated resource is installed from scratch because of
// its new UID, whether or not this ran.
func (s *StateStore) Forget(resourceName string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.states, resourceName)
}
