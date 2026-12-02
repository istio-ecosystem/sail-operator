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
	"io/fs"
	"testing"
	"testing/fstest"
	"time"

	v1 "github.com/istio-ecosystem/sail-operator/api/v1"
	"github.com/istio-ecosystem/sail-operator/pkg/chartstate"
	"github.com/istio-ecosystem/sail-operator/pkg/config"
	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestHashChartInputs(t *testing.T) {
	base := chartRenderInputs{
		Version:          "v1.31.4",
		Namespace:        "istio-system",
		Profile:          "default",
		Values:           map[string]any{"global": map[string]any{"istioNamespace": "istio-system", "proxy": map[string]any{"image": "proxy"}}},
		Platform:         "kubernetes",
		ChartFingerprint: "chart-v1",
		RevisionName:     "default",
	}

	t.Run("values differing only in map order hash the same", func(t *testing.T) {
		g := NewWithT(t)
		reordered := base
		reordered.Values = map[string]any{"global": map[string]any{"proxy": map[string]any{"image": "proxy"}, "istioNamespace": "istio-system"}}

		g.Expect(mustHash(g, base)).To(Equal(mustHash(g, reordered)))
	})

	// Every field is an input to the render, so changing any one of them has to be visible
	// in the hash. A field added to chartRenderInputs without a case here is a field whose
	// change the operator would not notice until the backstop fires.
	changes := map[string]func(chartRenderInputs) chartRenderInputs{
		"version":            func(in chartRenderInputs) chartRenderInputs { in.Version = "v1.31.3"; return in },
		"namespace":          func(in chartRenderInputs) chartRenderInputs { in.Namespace = "istio-system-2"; return in },
		"operator namespace": func(in chartRenderInputs) chartRenderInputs { in.OperatorNamespace = "other"; return in },
		"profile":            func(in chartRenderInputs) chartRenderInputs { in.Profile = "demo"; return in },
		"platform":           func(in chartRenderInputs) chartRenderInputs { in.Platform = "openshift"; return in },
		"OCP version":        func(in chartRenderInputs) chartRenderInputs { in.OCPVersion = "4.17"; return in },
		"chart fingerprint":  func(in chartRenderInputs) chartRenderInputs { in.ChartFingerprint = "chart-v2"; return in },
		"revision name":      func(in chartRenderInputs) chartRenderInputs { in.RevisionName = "v1-31-4"; return in },
		"values": func(in chartRenderInputs) chartRenderInputs {
			in.Values = map[string]any{"global": map[string]any{"istioNamespace": "istio-system-2"}}
			return in
		},
	}
	for name, change := range changes {
		t.Run("changed "+name+" hashes differently", func(t *testing.T) {
			g := NewWithT(t)
			g.Expect(mustHash(g, change(base))).NotTo(Equal(mustHash(g, base)))
		})
	}
}

// TestChartRenderInputsForRevision pins the inputs to the values that are actually passed to
// IstiodReconciler.Install, most importantly the resolved version rather than the one in the
// spec.
func TestChartRenderInputsForRevision(t *testing.T) {
	g := NewWithT(t)
	cfg := config.ReconcilerConfig{
		OperatorNamespace: "sail-operator",
		DefaultProfile:    "openshift",
		Platform:          config.PlatformOpenShift,
		OCPVersion:        &config.OCPVersion{Major: 4, Minor: 17},
	}
	rev := &v1.IstioRevision{
		ObjectMeta: metav1.ObjectMeta{Name: "my-rev"},
		Spec: v1.IstioRevisionSpec{
			Version:   "v1.31.4",
			Namespace: "istio-system",
			Values:    &v1.Values{Revision: new("my-rev")},
		},
	}

	inputs := chartRenderInputsForRevision(cfg, rev, "v1.31.4", "fingerprint")

	g.Expect(inputs.Version).To(Equal("v1.31.4"))
	g.Expect(inputs.Namespace).To(Equal("istio-system"))
	g.Expect(inputs.OperatorNamespace).To(Equal("sail-operator"))
	g.Expect(inputs.Profile).To(Equal("openshift"))
	g.Expect(inputs.Platform).To(Equal("openshift"))
	g.Expect(inputs.OCPVersion).To(Equal("4.17"))
	g.Expect(inputs.ChartFingerprint).To(Equal("fingerprint"))
	g.Expect(inputs.RevisionName).To(Equal("my-rev"))
	g.Expect(inputs.Values).To(HaveKeyWithValue("revision", "my-rev"))
}

func TestChartPathsForRevision(t *testing.T) {
	g := NewWithT(t)

	// The base chart is installed alongside istiod only for the default revision, so only
	// then does its content belong in the fingerprint.
	g.Expect(chartPathsForRevision("default", "v1.31.4")).To(ConsistOf("v1.31.4/charts/istiod", "v1.31.4/charts/base"))
	g.Expect(chartPathsForRevision("my-rev", "v1.31.4")).To(ConsistOf("v1.31.4/charts/istiod"))
}

func TestChartFingerprintCache(t *testing.T) {
	newFS := func(istiodDeployment string) fstest.MapFS {
		return fstest.MapFS{
			"v1.31.4/charts/istiod/Chart.yaml":                &fstest.MapFile{Data: []byte("name: istiod\n")},
			"v1.31.4/charts/istiod/templates/deployment.yaml": &fstest.MapFile{Data: []byte(istiodDeployment)},
			"v1.31.4/charts/base/Chart.yaml":                  &fstest.MapFile{Data: []byte("name: base\n")},
			"v1.31.3/charts/istiod/Chart.yaml":                &fstest.MapFile{Data: []byte("name: istiod\n")},
			"v1.31.3/charts/istiod/templates/deployment.yaml": &fstest.MapFile{Data: []byte("replicas: 1\n")},
		}
	}
	paths := []string{"v1.31.4/charts/istiod", "v1.31.4/charts/base"}

	t.Run("hashes chart content", func(t *testing.T) {
		g := NewWithT(t)
		before, err := chartstate.NewFingerprintCache(newFS("replicas: 1\n")).Fingerprint(paths)
		g.Expect(err).NotTo(HaveOccurred())
		after, err := chartstate.NewFingerprintCache(newFS("replicas: 2\n")).Fingerprint(paths)
		g.Expect(err).NotTo(HaveOccurred())

		// An operator upgrade that ships changed charts must be noticed even though no
		// custom resource changed.
		g.Expect(after).NotTo(Equal(before), "changed chart content must change the fingerprint")
	})

	t.Run("distinguishes versions", func(t *testing.T) {
		g := NewWithT(t)
		cache := chartstate.NewFingerprintCache(newFS("replicas: 1\n"))
		v4, err := cache.Fingerprint([]string{"v1.31.4/charts/istiod"})
		g.Expect(err).NotTo(HaveOccurred())
		v3, err := cache.Fingerprint([]string{"v1.31.3/charts/istiod"})
		g.Expect(err).NotTo(HaveOccurred())
		g.Expect(v4).NotTo(Equal(v3))
	})

	t.Run("fails on an unreadable chart", func(t *testing.T) {
		g := NewWithT(t)
		// Silently returning a constant here would make the operator stop noticing chart
		// changes for the version altogether, so this must be an error.
		_, err := chartstate.NewFingerprintCache(newFS("replicas: 1\n")).Fingerprint([]string{"v9.9.9/charts/istiod"})
		g.Expect(err).To(HaveOccurred())
		g.Expect(err.Error()).To(ContainSubstring("v9.9.9/charts/istiod"))
	})

	t.Run("caches per path", func(t *testing.T) {
		g := NewWithT(t)
		fsys := &countingFS{MapFS: newFS("replicas: 1\n")}
		cache := chartstate.NewFingerprintCache(fsys)

		first, err := cache.Fingerprint(paths)
		g.Expect(err).NotTo(HaveOccurred())
		reads := fsys.reads
		g.Expect(reads).To(BeNumerically(">", 0))

		second, err := cache.Fingerprint(paths)
		g.Expect(err).NotTo(HaveOccurred())

		g.Expect(second).To(Equal(first))
		// The charts ship in the operator image and cannot change while it runs. Re-reading
		// them on every reconciliation would put a third of a megabyte of I/O on the path
		// this mechanism exists to make cheap.
		g.Expect(fsys.reads).To(Equal(reads), "a repeated fingerprint must not re-read the charts")
	})
}

// TestChartStateStore is the specification of when the Helm charts get applied.
func TestChartStateStore(t *testing.T) {
	const rev = "default"
	now := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	backstop := time.Hour

	// applied returns a store that has just completed a successful apply of hash at now.
	applied := func(hash string) *chartstate.StateStore {
		s := chartstate.NewStateStore(backstop)
		s.RecordSuccess(s.Decide(now, rev, hash), now)
		return s
	}

	t.Run("applies on the first reconciliation", func(t *testing.T) {
		g := NewWithT(t)
		d := chartstate.NewStateStore(backstop).Decide(now, rev, "hash-1")
		g.Expect(d.Apply).To(BeTrue())
		g.Expect(d.Reason).To(Equal(chartstate.ReasonInitial))
	})

	t.Run("does not apply when nothing changed", func(t *testing.T) {
		g := NewWithT(t)
		// This is the pod-churn case the whole change exists for: a reconciliation that
		// cannot have changed the charts does no Helm work.
		d := applied("hash-1").Decide(now.Add(time.Minute), rev, "hash-1")
		g.Expect(d.Apply).To(BeFalse())
		g.Expect(d.Reason).To(Equal(chartstate.ReasonNone))
	})

	t.Run("applies when the inputs changed", func(t *testing.T) {
		g := NewWithT(t)
		d := applied("hash-1").Decide(now.Add(time.Minute), rev, "hash-2")
		g.Expect(d.Apply).To(BeTrue())
		g.Expect(d.Reason).To(Equal(chartstate.ReasonInputChanged))
	})

	t.Run("applies when a chart-owned resource changed", func(t *testing.T) {
		g := NewWithT(t)
		s := applied("hash-1")
		s.MarkDirty(rev)
		d := s.Decide(now.Add(time.Minute), rev, "hash-1")
		g.Expect(d.Apply).To(BeTrue())
		g.Expect(d.Reason).To(Equal(chartstate.ReasonDriftDetected))
	})

	t.Run("stops applying once the drift is repaired", func(t *testing.T) {
		g := NewWithT(t)
		s := applied("hash-1")
		s.MarkDirty(rev)
		repair := s.Decide(now.Add(time.Minute), rev, "hash-1")
		s.RecordSuccess(repair, now.Add(time.Minute))

		g.Expect(s.Decide(now.Add(2*time.Minute), rev, "hash-1").Apply).To(BeFalse())
	})

	t.Run("marks for another revision do not apply this one", func(t *testing.T) {
		g := NewWithT(t)
		s := applied("hash-1")
		s.MarkDirty("some-other-revision")
		g.Expect(s.Decide(now.Add(time.Minute), rev, "hash-1").Apply).To(BeFalse())
	})

	t.Run("retries after a failed apply", func(t *testing.T) {
		g := NewWithT(t)
		s := applied("hash-1")
		s.MarkDirty(rev)

		// The decision is taken but RecordSuccess is never called, which is what the
		// controller does when Install returns an error. The drift must survive, or a failed
		// repair would be forgotten until the backstop.
		failed := s.Decide(now.Add(time.Minute), rev, "hash-1")
		g.Expect(failed.Apply).To(BeTrue())

		retry := s.Decide(now.Add(2*time.Minute), rev, "hash-1")
		g.Expect(retry.Apply).To(BeTrue())
		g.Expect(retry.Reason).To(Equal(chartstate.ReasonDriftDetected))
	})

	t.Run("does not swallow drift that arrives during an apply", func(t *testing.T) {
		g := NewWithT(t)
		s := applied("hash-1")
		s.MarkDirty(rev)

		inFlight := s.Decide(now.Add(time.Minute), rev, "hash-1")
		g.Expect(inFlight.Apply).To(BeTrue())
		// A resource is edited again while the Helm apply is still running. The apply then
		// succeeds, but it rendered the charts before that edit, so it cannot have repaired
		// it.
		s.MarkDirty(rev)
		s.RecordSuccess(inFlight, now.Add(2*time.Minute))

		next := s.Decide(now.Add(3*time.Minute), rev, "hash-1")
		g.Expect(next.Apply).To(BeTrue())
		g.Expect(next.Reason).To(Equal(chartstate.ReasonDriftDetected))
	})

	t.Run("applies when the backstop is due", func(t *testing.T) {
		g := NewWithT(t)
		d := applied("hash-1").Decide(now.Add(backstop), rev, "hash-1")
		g.Expect(d.Apply).To(BeTrue())
		g.Expect(d.Reason).To(Equal(chartstate.ReasonBackstopDue))
	})

	t.Run("requeues for the remainder of the backstop", func(t *testing.T) {
		g := NewWithT(t)
		s := applied("hash-1")

		first := s.Decide(now.Add(30*time.Minute), rev, "hash-1")
		g.Expect(first.RequeueAfter).To(Equal(30 * time.Minute))

		// Reconciliations that decide to do nothing must not push the backstop out, or a
		// steady trickle of pod events would postpone it indefinitely.
		second := s.Decide(now.Add(45*time.Minute), rev, "hash-1")
		g.Expect(second.RequeueAfter).To(Equal(15 * time.Minute))
	})

	t.Run("reinstalls a revision recreated under the same name", func(t *testing.T) {
		g := NewWithT(t)
		s := applied("hash-1")
		s.Forget(rev)

		d := s.Decide(now.Add(time.Minute), rev, "hash-1")
		g.Expect(d.Apply).To(BeTrue())
		g.Expect(d.Reason).To(Equal(chartstate.ReasonInitial))
	})
}

func mustHash(g Gomega, inputs chartRenderInputs) string {
	hash, err := chartstate.HashInputs(inputs)
	g.Expect(err).NotTo(HaveOccurred())
	g.Expect(hash).NotTo(BeEmpty())
	return hash
}

// countingFS counts how many files were read through it.
type countingFS struct {
	fstest.MapFS
	reads int
}

func (f *countingFS) ReadFile(name string) ([]byte, error) {
	f.reads++
	return f.MapFS.ReadFile(name)
}

var _ fs.ReadFileFS = &countingFS{}
