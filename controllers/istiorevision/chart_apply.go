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
	"fmt"

	v1 "github.com/istio-ecosystem/sail-operator/api/v1"
	"github.com/istio-ecosystem/sail-operator/pkg/chartstate"
	"github.com/istio-ecosystem/sail-operator/pkg/config"
	"github.com/istio-ecosystem/sail-operator/pkg/constants"
	"github.com/istio-ecosystem/sail-operator/pkg/helm"
	sharedreconcile "github.com/istio-ecosystem/sail-operator/pkg/reconcile"
)

// chartRenderInputs collects everything that determines the output of rendering the istiod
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
type chartRenderInputs struct {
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

func chartRenderInputsForRevision(cfg config.ReconcilerConfig, rev *v1.IstioRevision, version, chartFingerprint string) chartRenderInputs {
	ocpVersion := ""
	if cfg.OCPVersion != nil {
		ocpVersion = fmt.Sprintf("%d.%d", cfg.OCPVersion.Major, cfg.OCPVersion.Minor)
	}

	return chartRenderInputs{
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
