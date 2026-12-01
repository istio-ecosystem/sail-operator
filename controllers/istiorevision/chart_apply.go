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
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"sync"
	"time"

	v1 "github.com/istio-ecosystem/sail-operator/api/v1"
	"github.com/istio-ecosystem/sail-operator/pkg/config"
	"github.com/istio-ecosystem/sail-operator/pkg/constants"
	"github.com/istio-ecosystem/sail-operator/pkg/helm"
	sharedreconcile "github.com/istio-ecosystem/sail-operator/pkg/reconcile"
	"helm.sh/helm/v4/pkg/release"
	releasecommon "helm.sh/helm/v4/pkg/release/common"
)

// DefaultChartBackstopInterval is how long the controller will go without a Helm apply for a
// revision whose inputs have not changed and whose resources have reported no events. It
// bounds how long a drift event that the watch missed can leave the cluster diverged.
const DefaultChartBackstopInterval = time.Hour

// ChartRenderInputs collects everything that determines the output of rendering the istiod
// chart (and, for the default revision, the base chart). Two reconciliations whose inputs
// hash to the same value cannot render a different set of resources, so the Helm apply can
// be skipped for the second one.
//
// Every input the render depends on must appear here. Adding a new input to the render
// without adding it here makes the operator miss that change until the backstop fires.
//
// Not listed, deliberately: the networkPolicy default that IstiodReconciler.Install derives
// from the existing Helm release. It is a pure function of the spec values and the OCP
// version, both of which are listed, and it is sticky once written, so it converges in a
// single apply.
type ChartRenderInputs struct {
	Version           string         `json:"version"`
	Namespace         string         `json:"namespace"`
	OperatorNamespace string         `json:"operatorNamespace"`
	Profile           string         `json:"profile"`
	Values            map[string]any `json:"values"`
	Platform          string         `json:"platform"`
	OCPVersion        string         `json:"ocpVersion"`
	ChartFingerprint  string         `json:"chartFingerprint"`
	RevisionName      string         `json:"revisionName"`
}

// ChartApplyReason records why a Helm apply was performed. It is logged on every apply so
// that an operator can tell a spec change from a drift repair from the backstop.
type ChartApplyReason string

const (
	ChartApplyReasonNone           ChartApplyReason = ""
	ChartApplyReasonInitial        ChartApplyReason = "Initial"
	ChartApplyReasonInputChanged   ChartApplyReason = "InputChanged"
	ChartApplyReasonDriftDetected  ChartApplyReason = "DriftDetected"
	ChartApplyReasonBackstopDue    ChartApplyReason = "BackstopDue"
	ChartApplyReasonReleaseMissing ChartApplyReason = "ReleaseMissing"
	ChartApplyReasonReleasePending ChartApplyReason = "ReleasePending"
	ChartApplyReasonReleaseFailed  ChartApplyReason = "ReleaseFailed"
)

// ChartApplyDecision is the outcome of chartStateStore.Decide. When Apply is false,
// RequeueAfter is the time remaining until the backstop is due.
//
// The unexported fields carry what RecordSuccess needs to retire the attempt; they make the
// decision and the recording of its result refer to the same point in time, which is what
// keeps a drift event that arrives mid-apply from being swallowed.
type ChartApplyDecision struct {
	Apply        bool
	Reason       ChartApplyReason
	RequeueAfter time.Duration

	revName   string
	inputHash string
	driftSeq  uint64
}

// applyFor turns a decision to do nothing into a decision to apply, keeping the attempt it
// captured intact so that RecordSuccess still retires the right one.
func (d ChartApplyDecision) applyFor(reason ChartApplyReason) ChartApplyDecision {
	d.Apply = true
	d.Reason = reason
	d.RequeueAfter = 0
	return d
}

// releaseApplyReason reports whether the state of the Helm releases themselves calls for an
// apply, independently of whether anything about the revision or its resources changed.
//
// A release that is missing, stuck pending or failed is not something the watches can see:
// Helm keeps its releases in Secrets that carry no owner reference back to the revision, and
// the operator does not watch Secrets. The only way to notice is to look, which is why this
// is the one check the fast path pays for. It costs a single release read, roughly one
// thirtieth of the render and apply it avoids.
//
// Applying is how the damage is repaired: UpgradeOrInstallChart unlocks a pending release,
// and rolls back or reinstalls a failed one.
func releaseApplyReason(
	ctx context.Context, chartManager helm.ChartReconciler, operatorNamespace string, rev *v1.IstioRevision,
) (ChartApplyReason, error) {
	releases := []struct{ namespace, name string }{
		{rev.Spec.Namespace, sharedreconcile.GetReleaseName(rev.Name, constants.IstiodChartName)},
	}
	if rev.Name == v1.DefaultRevision {
		releases = append(releases,
			struct{ namespace, name string }{operatorNamespace, sharedreconcile.GetReleaseName(rev.Name, constants.BaseChartName)})
	}

	for _, rel := range releases {
		helmRelease, err := chartManager.GetRelease(ctx, rel.namespace, rel.name)
		if err != nil {
			return ChartApplyReasonNone, fmt.Errorf("failed to get Helm release %s/%s: %w", rel.namespace, rel.name, err)
		}
		if helmRelease == nil {
			return ChartApplyReasonReleaseMissing, nil
		}

		accessor, err := release.NewAccessor(helmRelease)
		if err != nil {
			return ChartApplyReasonNone, fmt.Errorf("failed to read Helm release %s/%s: %w", rel.namespace, rel.name, err)
		}
		switch status := releasecommon.Status(accessor.Status()); {
		case status.IsPending(), status == releasecommon.StatusUninstalling:
			return ChartApplyReasonReleasePending, nil
		case status == releasecommon.StatusFailed:
			return ChartApplyReasonReleaseFailed, nil
		}
	}
	return ChartApplyReasonNone, nil
}

// HashChartInputs returns a stable hash of the inputs. Map keys are sorted by encoding/json,
// so values that differ only in iteration order hash the same.
func HashChartInputs(inputs ChartRenderInputs) (string, error) {
	encoded, err := json.Marshal(inputs)
	if err != nil {
		return "", fmt.Errorf("failed to encode chart inputs: %w", err)
	}
	sum := sha256.Sum256(encoded)
	return hex.EncodeToString(sum[:]), nil
}

// ChartRenderInputsForRevision collects the render inputs for a revision. version must be the
// resolved Istio version, i.e. the same value that is passed to IstiodReconciler.Install, so
// that the fingerprinted charts are the ones that will actually be rendered.
func ChartRenderInputsForRevision(cfg config.ReconcilerConfig, rev *v1.IstioRevision, version, chartFingerprint string) ChartRenderInputs {
	ocpVersion := ""
	if cfg.OCPVersion != nil {
		ocpVersion = fmt.Sprintf("%d.%d", cfg.OCPVersion.Major, cfg.OCPVersion.Minor)
	}

	return ChartRenderInputs{
		Version:           version,
		Namespace:         rev.Spec.Namespace,
		OperatorNamespace: cfg.OperatorNamespace,
		Profile:           cfg.DefaultProfile,
		Values:            helm.FromValues(rev.Spec.Values),
		Platform:          string(cfg.Platform),
		OCPVersion:        ocpVersion,
		ChartFingerprint:  chartFingerprint,
		RevisionName:      rev.Name,
	}
}

// chartPathsForRevision returns the charts that Install renders for this revision.
func chartPathsForRevision(revName, version string) []string {
	paths := []string{sharedreconcile.GetChartPath(version, constants.IstiodChartName)}
	if revName == v1.DefaultRevision {
		paths = append(paths, sharedreconcile.GetChartPath(version, constants.BaseChartName))
	}
	return paths
}

// chartFingerprintCache hashes the contents of chart directories so that an operator upgrade
// that ships changed charts is noticed even when no custom resource changed.
//
// The charts ship inside the operator image and cannot change while it runs, so each path is
// hashed once and the result is reused. Without the cache this would re-read and re-hash
// roughly a third of a megabyte on every reconciliation, including the pod events this whole
// mechanism exists to make cheap.
type chartFingerprintCache struct {
	fsys fs.FS

	mu     sync.Mutex
	hashes map[string]string
}

func newChartFingerprintCache(fsys fs.FS) *chartFingerprintCache {
	return &chartFingerprintCache{fsys: fsys, hashes: map[string]string{}}
}

// fingerprint returns a single hash covering the contents of all the given chart paths.
func (c *chartFingerprintCache) fingerprint(paths []string) (string, error) {
	hasher := sha256.New()
	for _, chartPath := range paths {
		hash, err := c.fingerprintPath(chartPath)
		if err != nil {
			return "", err
		}
		_, _ = hasher.Write([]byte(chartPath + "\n" + hash + "\n"))
	}
	return hex.EncodeToString(hasher.Sum(nil)), nil
}

func (c *chartFingerprintCache) fingerprintPath(chartPath string) (string, error) {
	c.mu.Lock()
	cached, ok := c.hashes[chartPath]
	c.mu.Unlock()
	if ok {
		return cached, nil
	}

	hasher := sha256.New()
	// Errors are returned rather than ignored: a chart directory that cannot be read would
	// otherwise silently collapse to a constant fingerprint, and the operator would stop
	// noticing chart changes for that version altogether.
	err := fs.WalkDir(c.fsys, chartPath, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		contents, err := fs.ReadFile(c.fsys, path)
		if err != nil {
			return err
		}
		_, _ = hasher.Write([]byte(path + "\n"))
		_, _ = hasher.Write(contents)
		_, _ = hasher.Write([]byte("\n"))
		return nil
	})
	if err != nil {
		return "", fmt.Errorf("failed to fingerprint chart %q: %w", chartPath, err)
	}

	hash := hex.EncodeToString(hasher.Sum(nil))
	c.mu.Lock()
	c.hashes[chartPath] = hash
	c.mu.Unlock()
	return hash, nil
}

// chartState is what the controller remembers about the last successful Helm apply for one
// revision.
//
// driftSeq counts events seen on the resources the charts own; appliedSeq is the value
// driftSeq had when the last successful apply started. The two differ exactly when a
// chart-owned resource has changed since then, which is the signal to apply again. A counter
// rather than a boolean so that an event arriving while an apply is in flight is not retired
// by that apply: it advances driftSeq past the appliedSeq the apply recorded.
type chartState struct {
	inputHash  string
	appliedAt  time.Time
	driftSeq   uint64
	appliedSeq uint64
	applied    bool
}

// chartStateStore holds the chart apply state for every revision this controller manages.
//
// The state is deliberately in memory only. Losing it on restart costs one Helm apply per
// revision, which is what we would want after a restart anyway: it repairs any drift that
// occurred while the operator was down, which is the one window the watch cannot cover.
// Persisting it would mean either an API change for a new status field or a metadata write
// on every apply, and a metadata write on the revision re-triggers this very controller.
type chartStateStore struct {
	backstop time.Duration

	mu     sync.Mutex
	states map[string]chartState
}

func newChartStateStore(backstop time.Duration) *chartStateStore {
	return &chartStateStore{backstop: backstop, states: map[string]chartState{}}
}

// MarkDirty records that a resource owned by revName's charts has changed, so the next
// reconciliation must render and apply the charts regardless of whether its inputs changed.
func (s *chartStateStore) MarkDirty(revName string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	state := s.states[revName]
	state.driftSeq++
	s.states[revName] = state
}

// Decide reports whether the Helm charts have to be rendered and applied for this revision.
//
// Note that it does not clear the drift signal. Only a successful apply does, via
// RecordSuccess, so that an apply which fails is retried on the next reconciliation instead
// of being forgotten until the backstop.
func (s *chartStateStore) Decide(now time.Time, revName, inputHash string) ChartApplyDecision {
	s.mu.Lock()
	defer s.mu.Unlock()

	state := s.states[revName]
	decision := ChartApplyDecision{revName: revName, inputHash: inputHash, driftSeq: state.driftSeq}

	apply := func(reason ChartApplyReason) ChartApplyDecision {
		decision.Apply = true
		decision.Reason = reason
		return decision
	}

	switch {
	case !state.applied:
		return apply(ChartApplyReasonInitial)
	case state.inputHash != inputHash:
		return apply(ChartApplyReasonInputChanged)
	case state.driftSeq != state.appliedSeq:
		return apply(ChartApplyReasonDriftDetected)
	case !now.Before(state.appliedAt.Add(s.backstop)):
		return apply(ChartApplyReasonBackstopDue)
	}

	decision.RequeueAfter = state.appliedAt.Add(s.backstop).Sub(now)
	return decision
}

// RecordSuccess retires the attempt that produced the decision. Drift events that arrived
// while the apply was running are not retired, because they advanced driftSeq past the value
// the decision captured; the next reconciliation applies again. That errs towards one
// redundant apply, never towards leaving drift in place.
func (s *chartStateStore) RecordSuccess(decision ChartApplyDecision, now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()

	state := s.states[decision.revName]
	state.inputHash = decision.inputHash
	state.appliedAt = now
	state.appliedSeq = decision.driftSeq
	state.applied = true
	s.states[decision.revName] = state
}

// Forget drops the state for a revision that no longer exists, so that a revision recreated
// under the same name is installed from scratch rather than matching a stale hash.
func (s *chartStateStore) Forget(revName string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.states, revName)
}
