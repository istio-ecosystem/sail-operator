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
	"testing"
	"time"

	. "github.com/onsi/gomega"
)

// TestStateStore is the specification of when the Helm charts get applied.
func TestStateStore(t *testing.T) {
	const name = "default"
	now := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	backstop := time.Hour

	ref := ObjectRef{Name: name, UID: "uid-1", Generation: 1}

	// applied returns a store that has just completed a successful apply of ref at now.
	applied := func() *StateStore {
		s := NewStateStore(backstop)
		s.RecordSuccess(s.Decide(now, ref), now)
		return s
	}

	t.Run("applies on the first reconciliation", func(t *testing.T) {
		g := NewWithT(t)
		d := NewStateStore(backstop).Decide(now, ref)
		g.Expect(d.Apply).To(BeTrue())
		g.Expect(d.Reason).To(Equal(ReasonInitial))
	})

	t.Run("does not apply when nothing changed", func(t *testing.T) {
		g := NewWithT(t)
		d := applied().Decide(now.Add(time.Minute), ref)
		g.Expect(d.Apply).To(BeFalse())
		g.Expect(d.Reason).To(Equal(ReasonNone))
	})

	t.Run("applies when the spec changed", func(t *testing.T) {
		g := NewWithT(t)
		changed := ref
		changed.Generation = 2

		d := applied().Decide(now.Add(time.Minute), changed)
		g.Expect(d.Apply).To(BeTrue())
		g.Expect(d.Reason).To(Equal(ReasonSpecChanged))
	})

	t.Run("applies for a resource recreated under the same name and generation restarts at 1", func(t *testing.T) {
		g := NewWithT(t)
		recreated := ref
		recreated.UID = "uid-2"

		d := applied().Decide(now.Add(time.Minute), recreated)
		g.Expect(d.Apply).To(BeTrue())
		g.Expect(d.Reason).To(Equal(ReasonInitial))
	})

	t.Run("applies when a chart-owned resource changed", func(t *testing.T) {
		g := NewWithT(t)
		s := applied()
		s.MarkDirty(name)
		d := s.Decide(now.Add(time.Minute), ref)
		g.Expect(d.Apply).To(BeTrue())
		g.Expect(d.Reason).To(Equal(ReasonDriftDetected))
	})

	t.Run("stops applying once the drift is repaired", func(t *testing.T) {
		g := NewWithT(t)
		s := applied()
		s.MarkDirty(name)
		repair := s.Decide(now.Add(time.Minute), ref)
		s.RecordSuccess(repair, now.Add(time.Minute))

		g.Expect(s.Decide(now.Add(2*time.Minute), ref).Apply).To(BeFalse())
	})

	t.Run("marks for another resource do not apply this one", func(t *testing.T) {
		g := NewWithT(t)
		s := applied()
		s.MarkDirty("some-other-revision")
		g.Expect(s.Decide(now.Add(time.Minute), ref).Apply).To(BeFalse())
	})

	t.Run("retries after a failed apply", func(t *testing.T) {
		g := NewWithT(t)
		s := applied()
		s.MarkDirty(name)

		failed := s.Decide(now.Add(time.Minute), ref)
		g.Expect(failed.Apply).To(BeTrue())
		g.Expect(failed.Reason).To(Equal(ReasonDriftDetected))

		// The decision is taken but RecordSuccess is never called, so the drift must survive.

		retry := s.Decide(now.Add(2*time.Minute), ref)
		g.Expect(retry.Apply).To(BeTrue())
		g.Expect(retry.Reason).To(Equal(ReasonDriftDetected))
	})

	t.Run("does not swallow drift that arrives during an apply", func(t *testing.T) {
		g := NewWithT(t)
		s := applied()
		s.MarkDirty(name)

		inFlight := s.Decide(now.Add(time.Minute), ref)
		g.Expect(inFlight.Apply).To(BeTrue())
		// A resource is edited again while the Helm apply is still running.
		s.MarkDirty(name)
		s.RecordSuccess(inFlight, now.Add(2*time.Minute))

		next := s.Decide(now.Add(3*time.Minute), ref)
		g.Expect(next.Apply).To(BeTrue())
		g.Expect(next.Reason).To(Equal(ReasonDriftDetected))
	})

	t.Run("applies when the backstop is due", func(t *testing.T) {
		g := NewWithT(t)
		d := applied().Decide(now.Add(backstop), ref)
		g.Expect(d.Apply).To(BeTrue())
		g.Expect(d.Reason).To(Equal(ReasonBackstopDue))
	})

	t.Run("requeues for the remainder of the backstop", func(t *testing.T) {
		g := NewWithT(t)
		s := applied()

		first := s.Decide(now.Add(30*time.Minute), ref)
		g.Expect(first.RequeueAfter).To(Equal(30 * time.Minute))

		// Reconciliations that decide to do nothing must not push the backstop out, or a
		// steady trickle of pod events would postpone it indefinitely.
		second := s.Decide(now.Add(45*time.Minute), ref)
		g.Expect(second.RequeueAfter).To(Equal(15 * time.Minute))
	})

	t.Run("applies again after the state is forgotten", func(t *testing.T) {
		g := NewWithT(t)
		s := applied()
		s.Forget(name)

		d := s.Decide(now.Add(time.Minute), ref)
		g.Expect(d.Apply).To(BeTrue())
		g.Expect(d.Reason).To(Equal(ReasonInitial))
	})
}
