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
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const (
	IstioCNIKind = "IstioCNI"
)

// IstioCNISpec defines the desired state of IstioCNI
type IstioCNISpec struct {
	// +sail:version
	// Defines the version of Istio to install.
	// Must be one of: v1.30-latest, v1.30.10, v1.30.9, v1.30.8, v1.30.7, v1.30.6, v1.30.5, v1.30.4, v1.30.3, v1.30.2, v1.30.1, v1.30.0, v1.29-latest, v1.29.10, v1.29.9, v1.29.8, v1.29.7, v1.29.6, v1.29.5, v1.29.4, v1.29.3, v1.29.2, v1.29.1, v1.29.0, v1.28-latest, v1.28.10, v1.28.9, v1.28.8, v1.28.7, v1.28.6, v1.28.5, v1.28.4, v1.28.3, v1.28.2, v1.28.1, v1.28.0.
	// +operator-sdk:csv:customresourcedefinitions:type=spec,order=1,displayName="Istio Version",xDescriptors={"urn:alm:descriptor:com.tectonic.ui:fieldGroup:General", "urn:alm:descriptor:com.tectonic.ui:select:v1.30-latest", "urn:alm:descriptor:com.tectonic.ui:select:v1.30.10", "urn:alm:descriptor:com.tectonic.ui:select:v1.30.9", "urn:alm:descriptor:com.tectonic.ui:select:v1.30.8", "urn:alm:descriptor:com.tectonic.ui:select:v1.30.7", "urn:alm:descriptor:com.tectonic.ui:select:v1.30.6", "urn:alm:descriptor:com.tectonic.ui:select:v1.30.5", "urn:alm:descriptor:com.tectonic.ui:select:v1.30.4", "urn:alm:descriptor:com.tectonic.ui:select:v1.30.3", "urn:alm:descriptor:com.tectonic.ui:select:v1.30.2", "urn:alm:descriptor:com.tectonic.ui:select:v1.30.1", "urn:alm:descriptor:com.tectonic.ui:select:v1.30.0", "urn:alm:descriptor:com.tectonic.ui:select:v1.29-latest", "urn:alm:descriptor:com.tectonic.ui:select:v1.29.10", "urn:alm:descriptor:com.tectonic.ui:select:v1.29.9", "urn:alm:descriptor:com.tectonic.ui:select:v1.29.8", "urn:alm:descriptor:com.tectonic.ui:select:v1.29.7", "urn:alm:descriptor:com.tectonic.ui:select:v1.29.6", "urn:alm:descriptor:com.tectonic.ui:select:v1.29.5", "urn:alm:descriptor:com.tectonic.ui:select:v1.29.4", "urn:alm:descriptor:com.tectonic.ui:select:v1.29.3", "urn:alm:descriptor:com.tectonic.ui:select:v1.29.2", "urn:alm:descriptor:com.tectonic.ui:select:v1.29.1", "urn:alm:descriptor:com.tectonic.ui:select:v1.29.0", "urn:alm:descriptor:com.tectonic.ui:select:v1.28-latest", "urn:alm:descriptor:com.tectonic.ui:select:v1.28.10", "urn:alm:descriptor:com.tectonic.ui:select:v1.28.9", "urn:alm:descriptor:com.tectonic.ui:select:v1.28.8", "urn:alm:descriptor:com.tectonic.ui:select:v1.28.7", "urn:alm:descriptor:com.tectonic.ui:select:v1.28.6", "urn:alm:descriptor:com.tectonic.ui:select:v1.28.5", "urn:alm:descriptor:com.tectonic.ui:select:v1.28.4", "urn:alm:descriptor:com.tectonic.ui:select:v1.28.3", "urn:alm:descriptor:com.tectonic.ui:select:v1.28.2", "urn:alm:descriptor:com.tectonic.ui:select:v1.28.1", "urn:alm:descriptor:com.tectonic.ui:select:v1.28.0"}
	// +kubebuilder:validation:Enum=v1.30-latest;v1.30.10;v1.30.9;v1.30.8;v1.30.7;v1.30.6;v1.30.5;v1.30.4;v1.30.3;v1.30.2;v1.30.1;v1.30.0;v1.29-latest;v1.29.10;v1.29.9;v1.29.8;v1.29.7;v1.29.6;v1.29.5;v1.29.4;v1.29.3;v1.29.2;v1.29.1;v1.29.0;v1.28-latest;v1.28.10;v1.28.9;v1.28.8;v1.28.7;v1.28.6;v1.28.5;v1.28.4;v1.28.3;v1.28.2;v1.28.1;v1.28.0;v1.27-latest;v1.27.9;v1.27.8;v1.27.7;v1.27.6;v1.27.5;v1.27.4;v1.27.3;v1.27.2;v1.27.1;v1.27.0;v1.26-latest;v1.26.8;v1.26.7;v1.26.6;v1.26.5;v1.26.4;v1.26.3;v1.26.2;v1.26.1;v1.26.0;v1.25-latest;v1.25.5;v1.25.4;v1.25.3;v1.25.2;v1.25.1;v1.24-latest;v1.24.6;v1.24.5;v1.24.4;v1.24.3;v1.24.2;v1.24.1;v1.24.0;v1.23-latest;v1.23.6;v1.23.5;v1.23.4;v1.23.3;v1.23.2;v1.22-latest;v1.22.8;v1.22.7;v1.22.6;v1.22.5;v1.21.6
	// +kubebuilder:default=v1.30.10
	Version string `json:"version"`

	// +sail:profile
	// The built-in installation configuration profile to use.
	// The 'default' profile is always applied. On OpenShift, the 'openshift' profile is also applied on top of 'default'.
	// Must be one of: ambient, default, demo, empty, openshift, openshift-ambient, preview, remote, stable.
	// +operator-sdk:csv:customresourcedefinitions:type=spec,displayName="Profile",xDescriptors={"urn:alm:descriptor:com.tectonic.ui:fieldGroup:General", "urn:alm:descriptor:com.tectonic.ui:select:ambient", "urn:alm:descriptor:com.tectonic.ui:select:default", "urn:alm:descriptor:com.tectonic.ui:select:demo", "urn:alm:descriptor:com.tectonic.ui:select:empty", "urn:alm:descriptor:com.tectonic.ui:select:openshift", "urn:alm:descriptor:com.tectonic.ui:select:openshift-ambient", "urn:alm:descriptor:com.tectonic.ui:select:preview", "urn:alm:descriptor:com.tectonic.ui:select:remote", "urn:alm:descriptor:com.tectonic.ui:select:stable"}
	// +kubebuilder:validation:Enum=ambient;default;demo;empty;external;openshift;openshift-ambient;preview;remote;stable
	Profile string `json:"profile,omitempty"`

	// Namespace to which the Istio CNI component should be installed. Note that this field is immutable.
	// +operator-sdk:csv:customresourcedefinitions:type=spec,xDescriptors={"urn:alm:descriptor:io.kubernetes:Namespace"}
	// +kubebuilder:default=istio-cni
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="Value is immutable"
	Namespace string `json:"namespace"`

	// Defines the values to be passed to the Helm charts when installing Istio CNI.
	// +operator-sdk:csv:customresourcedefinitions:type=spec,displayName="Helm Values"
	Values *CNIValues `json:"values,omitempty"`
}

// IstioCNIStatus defines the observed state of IstioCNI
type IstioCNIStatus struct {
	// ObservedGeneration is the most recent generation observed for this
	// IstioCNI object. It corresponds to the object's generation, which is
	// updated on mutation by the API Server. The information in the status
	// pertains to this particular generation of the object.
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`

	// Represents the latest available observations of the object's current state.
	Conditions []StatusCondition `json:"conditions,omitempty"`

	// Reports the current state of the object.
	State IstioCNIConditionReason `json:"state,omitempty"`
}

// GetCondition returns the condition of the specified type
func (s *IstioCNIStatus) GetCondition(conditionType IstioCNIConditionType) StatusCondition {
	if s == nil {
		return StatusCondition{Type: conditionType, Status: metav1.ConditionUnknown}
	}
	return GetCondition(s.Conditions, conditionType)
}

// SetCondition sets a specific condition in the list of conditions
func (s *IstioCNIStatus) SetCondition(condition StatusCondition) {
	SetCondition(&s.Conditions, condition)
}

// IstioCNIConditionType is an alias for ConditionType.
type IstioCNIConditionType = ConditionType

// IstioCNIConditionReason is an alias for ConditionReason.
type IstioCNIConditionReason = ConditionReason

const (
	// IstioCNIConditionReconciled signifies whether the controller has
	// successfully reconciled the resources defined through the CR.
	IstioCNIConditionReconciled IstioCNIConditionType = "Reconciled"

	// IstioCNIReasonReconcileError indicates that the reconciliation of the resource has failed, but will be retried.
	IstioCNIReasonReconcileError IstioCNIConditionReason = "ReconcileError"
)

const (
	// IstioCNIConditionReady signifies whether the istio-cni-node DaemonSet is ready.
	IstioCNIConditionReady IstioCNIConditionType = "Ready"

	// IstioCNIDaemonSetNotReady indicates that the istio-cni-node DaemonSet is not ready.
	IstioCNIDaemonSetNotReady IstioCNIConditionReason = "DaemonSetNotReady"

	// IstioCNIReasonReadinessCheckFailed indicates that the DaemonSet readiness status could not be ascertained.
	IstioCNIReasonReadinessCheckFailed IstioCNIConditionReason = "ReadinessCheckFailed"
)

const (
	// IstioCNIReasonHealthy indicates that the control plane is fully reconciled and that all components are ready.
	IstioCNIReasonHealthy IstioCNIConditionReason = "Healthy"
)

// +kubebuilder:object:root=true
// +kubebuilder:resource:scope=Cluster,categories=istio-io
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Namespace",type="string",JSONPath=".spec.namespace",description="The namespace of the istio-cni-node DaemonSet."
// +kubebuilder:printcolumn:name="Profile",type="string",JSONPath=".spec.profile",description="The selected profile (collection of value presets)."
// +kubebuilder:printcolumn:name="Ready",type="string",JSONPath=".status.conditions[?(@.type==\"Ready\")].status",description="Whether the Istio CNI installation is ready to handle requests."
// +kubebuilder:printcolumn:name="Status",type="string",JSONPath=".status.state",description="The current state of this object."
// +kubebuilder:printcolumn:name="Version",type="string",JSONPath=".spec.version",description="The version of the Istio CNI installation."
// +kubebuilder:printcolumn:name="Age",type="date",JSONPath=".metadata.creationTimestamp",description="The age of the object"
// +kubebuilder:validation:XValidation:rule="self.metadata.name == 'default'",message="metadata.name must be 'default'"

// IstioCNI represents a deployment of the Istio CNI component.
type IstioCNI struct {
	metav1.TypeMeta `json:",inline"`
	// +optional
	metav1.ObjectMeta `json:"metadata"`

	// +kubebuilder:default={version: "v1.30.10", namespace: "istio-cni"}
	// +optional
	Spec IstioCNISpec `json:"spec"`

	// +optional
	Status IstioCNIStatus `json:"status"`
}

// +kubebuilder:object:root=true

// IstioCNIList contains a list of IstioCNI
type IstioCNIList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata"`
	Items           []IstioCNI `json:"items"`
}

func init() {
	SchemeBuilder.Register(&IstioCNI{}, &IstioCNIList{})
}
