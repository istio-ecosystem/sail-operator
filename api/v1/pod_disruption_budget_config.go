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

package v1

import (
	"k8s.io/apimachinery/pkg/util/intstr"
)

// PodDisruptionBudgetConfig configures the istiod PodDisruptionBudget.
// Upstream Istio 1.32.0 still models PilotConfig.pdb as google.protobuf.Struct;
// this concrete type is used by the API transformer so the field is typed in
// the Sail CRD schema (see hack/api_transformer/transform.yaml).
type PodDisruptionBudgetConfig struct {
	// Minimum available pods (integer or percentage string). Ignored if maxUnavailable is set.
	// +kubebuilder:validation:XIntOrString
	MinAvailable *intstr.IntOrString `json:"minAvailable,omitempty"`
	// Maximum unavailable pods (integer or percentage string). Takes precedence over minAvailable.
	// +kubebuilder:validation:XIntOrString
	MaxUnavailable *intstr.IntOrString `json:"maxUnavailable,omitempty"`
	// Eviction policy for unhealthy pods guarded by the PodDisruptionBudget.
	// See https://kubernetes.io/blog/2023/01/06/unhealthy-pod-eviction-policy-for-pdbs/
	UnhealthyPodEvictionPolicy *string `json:"unhealthyPodEvictionPolicy,omitempty"`
	// Additional labels for the istiod PodDisruptionBudget.
	Labels map[string]string `json:"labels,omitempty"`
}
