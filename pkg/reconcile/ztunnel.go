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

package reconcile

import (
	"context"
	"fmt"

	v1 "github.com/istio-ecosystem/sail-operator/api/v1"
	"github.com/istio-ecosystem/sail-operator/pkg/config"
	"github.com/istio-ecosystem/sail-operator/pkg/helm"
	"github.com/istio-ecosystem/sail-operator/pkg/istiovalues"
	"github.com/istio-ecosystem/sail-operator/pkg/istioversion"
	"github.com/istio-ecosystem/sail-operator/pkg/reconciler"
	"github.com/istio-ecosystem/sail-operator/pkg/validation"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

const (
	ztunnelReleaseName = "ztunnel"
	ztunnelChartName   = "ztunnel"
	ztunnelProfile     = "ambient"
)

// ZTunnelReconciler handles reconciliation of the ztunnel component.
type ZTunnelReconciler struct {
	cfg    Config
	client client.Client
}

// NewZTunnelReconciler creates a new ZTunnelReconciler.
func NewZTunnelReconciler(cfg Config, client client.Client) *ZTunnelReconciler {
	return &ZTunnelReconciler{
		cfg:    cfg,
		client: client,
	}
}

// Validate performs general validation of the ZTunnel specification.
// This includes basic field validation and Kubernetes API checks (namespace exists).
func (r *ZTunnelReconciler) Validate(ctx context.Context, version, namespace string) error {
	if version == "" {
		return reconciler.NewValidationError("version not set")
	}
	if namespace == "" {
		return reconciler.NewValidationError("namespace not set")
	}

	// Validate target namespace exists
	if err := validation.ValidateTargetNamespace(ctx, r.client, namespace); err != nil {
		return err
	}

	return nil
}

// ComputeValues computes the final Helm values by applying digests, profiles, and user overrides.
// If baseValues are provided (e.g. from a referenced IstioRevision), they are treated like an additional
// profile layer: applied on top of profile defaults, with user values then applied on top.
func (r *ZTunnelReconciler) ComputeValues(
	ctx context.Context, version, namespace string, userValues *v1.ZTunnelValues, baseValues ...helm.Values,
) (helm.Values, error) {
	resolvedVersion, err := istioversion.Resolve(version)
	if err != nil {
		if istioversion.IsEOLVersion(version) {
			return nil, reconciler.NewValidationError(fmt.Sprintf("version %q is end-of-life and cannot be installed; use a supported version", version))
		}
		return nil, fmt.Errorf("failed to resolve ZTunnel version: %w", err)
	}

	if userValues == nil {
		userValues = &v1.ZTunnelValues{}
	}

	// Apply image digests from configuration, if not already set by user
	userValues = istiovalues.ApplyZTunnelImageDigests(resolvedVersion, userValues, config.Config)

	// apply fips values
	istiovalues.ApplyZTunnelFipsValues(userValues, resolvedVersion)

	// apply vendor-specific default values
	userValues, err = istiovalues.ApplyZTunnelVendorDefaults(resolvedVersion, userValues)
	if err != nil {
		return nil, fmt.Errorf("failed to apply vendor defaults: %w", err)
	}

	userHelmValues, err := helm.FromValues(userValues)
	if err != nil {
		return nil, fmt.Errorf("failed to convert user values: %w", err)
	}

	var mergedHelmValues helm.Values
	if len(baseValues) > 0 && baseValues[0] != nil {
		// Apply base values (from IstioRevision) on top of profile defaults, like an additional profile
		mergedHelmValues, err = istiovalues.ApplyProfilesAndPlatform(
			r.cfg.ResourceFS, resolvedVersion, r.cfg.Platform, r.cfg.DefaultProfile, ztunnelProfile, baseValues[0])
		if err != nil {
			return nil, fmt.Errorf("failed to apply profile: %w", err)
		}

		// Apply user values on top so they always take precedence
		mergedHelmValues, err = istiovalues.ApplyUserValues(mergedHelmValues, userHelmValues)
		if err != nil {
			return nil, fmt.Errorf("failed to apply user values: %w", err)
		}
	} else {
		// Apply userValues on top of defaultValues from profiles
		mergedHelmValues, err = istiovalues.ApplyProfilesAndPlatform(
			r.cfg.ResourceFS, resolvedVersion, r.cfg.Platform, r.cfg.DefaultProfile, ztunnelProfile, userHelmValues)
		if err != nil {
			return nil, fmt.Errorf("failed to apply profile: %w", err)
		}
	}

	existingReleaseValues, err := helm.GetReleaseValues(ctx, r.cfg.ChartManager, namespace, ztunnelReleaseName)
	if err != nil {
		return nil, fmt.Errorf("failed to get existing Helm chart %q: %w", ztunnelChartName, err)
	}
	if err := istiovalues.ApplyNetworkPolicyDefaults(r.cfg.OCPVersion, &mergedHelmValues, existingReleaseValues); err != nil {
		return nil, fmt.Errorf("failed to apply network policy defaults: %w", err)
	}

	// Apply any user Overrides configured as part of values.ztunnel
	// This step was not required for the IstioCNI resource because the Helm templates[*] automatically override values.cni
	// [*]https://github.com/istio/istio/blob/0200fd0d4c3963a72f36987c2e8c2887df172abf/manifests/charts/istio-cni/templates/zzy_descope_legacy.yaml#L3
	// However, ztunnel charts do not have such a file, hence we are manually applying the mergeOperation here.
	mergedBase, err := helm.FromValues(mergedHelmValues)
	if err != nil {
		return nil, fmt.Errorf("failed to convert merged values: %w", err)
	}
	ztunnelOverrides, err := helm.FromValues(userValues.ZTunnel)
	if err != nil {
		return nil, fmt.Errorf("failed to convert ztunnel user overrides: %w", err)
	}
	finalHelmValues, err := istiovalues.ApplyUserValues(mergedBase, ztunnelOverrides)
	if err != nil {
		return nil, fmt.Errorf("failed to apply user overrides: %w", err)
	}
	return finalHelmValues, nil
}

// Install installs or upgrades the ztunnel Helm chart.
// If baseValues are provided (e.g. from a referenced IstioRevision), they are passed to ComputeValues
// to be merged early in the pipeline, before profiles and FIPS values are applied.
func (r *ZTunnelReconciler) Install(
	ctx context.Context, version, namespace string, values *v1.ZTunnelValues, ownerRef *metav1.OwnerReference, baseValues ...helm.Values,
) error {
	finalHelmValues, err := r.ComputeValues(ctx, version, namespace, values, baseValues...)
	if err != nil {
		return err
	}

	resolvedVersion, err := istioversion.Resolve(version)
	if err != nil {
		return fmt.Errorf("failed to resolve ZTunnel version: %w", err)
	}

	chartPath := GetChartPath(resolvedVersion, ztunnelChartName)
	_, err = r.cfg.ChartManager.UpgradeOrInstallChart(
		ctx,
		r.cfg.ResourceFS,
		chartPath,
		finalHelmValues,
		namespace,
		ztunnelReleaseName,
		ownerRef,
	)
	if err != nil {
		return fmt.Errorf("failed to install/update Helm chart %q: %w", ztunnelChartName, err)
	}
	return nil
}

// Uninstall removes the ztunnel Helm chart.
func (r *ZTunnelReconciler) Uninstall(ctx context.Context, namespace string) error {
	_, err := r.cfg.ChartManager.UninstallChart(ctx, ztunnelReleaseName, namespace)
	if err != nil {
		return fmt.Errorf("failed to uninstall Helm chart %q: %w", ztunnelChartName, err)
	}
	return nil
}
