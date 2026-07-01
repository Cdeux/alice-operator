/*
Copyright 2023.

Licensed under the Apache License, Version 2.0.
*/

package v1alpha1

import (
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type AlicePhase string

const (
	AlicePhasePending     AlicePhase = "Pending"
	AlicePhaseProgressing AlicePhase = "Progressing"
	AlicePhaseReady       AlicePhase = "Ready"
	AlicePhaseError       AlicePhase = "Error"
)

// AliceSpec defines the desired state of Alice.
type AliceSpec struct {
	// Image is the container image used by the Alice workload.
	// +kubebuilder:validation:MinLength=1
	Image string `json:"image"`

	// Replicas is the desired number of pods.
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=10
	// +kubebuilder:default=1
	// +optional
	Replicas *int32 `json:"replicas,omitempty"`

	// Port is both the container port and the service port.
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=65535
	// +kubebuilder:default=80
	// +optional
	Port int32 `json:"port,omitempty"`

	// ServiceType controls how the Service is exposed.
	// +kubebuilder:validation:Enum=ClusterIP;NodePort;LoadBalancer
	// +kubebuilder:default=ClusterIP
	// +optional
	ServiceType corev1.ServiceType `json:"serviceType,omitempty"`

	// Env is passed to the Alice container.
	// +optional
	Env []corev1.EnvVar `json:"env,omitempty"`

	// Resources describes CPU and memory requests/limits for the Alice container.
	// +optional
	Resources corev1.ResourceRequirements `json:"resources,omitempty"`
}

// AliceStatus defines the observed state of Alice.
type AliceStatus struct {
	// ObservedGeneration is the latest metadata.generation observed by the controller.
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`

	// Phase is a coarse-grained lifecycle phase.
	// +optional
	Phase AlicePhase `json:"phase,omitempty"`

	// Replicas is copied from Deployment status.
	// +optional
	Replicas int32 `json:"replicas,omitempty"`

	// ReadyReplicas is copied from Deployment status.
	// +optional
	ReadyReplicas int32 `json:"readyReplicas,omitempty"`

	// UpdatedReplicas is copied from Deployment status.
	// +optional
	UpdatedReplicas int32 `json:"updatedReplicas,omitempty"`

	// UnavailableReplicas is copied from Deployment status.
	// +optional
	UnavailableReplicas int32 `json:"unavailableReplicas,omitempty"`

	// DeploymentName is the managed Deployment name.
	// +optional
	DeploymentName string `json:"deploymentName,omitempty"`

	// ServiceName is the managed Service name.
	// +optional
	ServiceName string `json:"serviceName,omitempty"`

	// Endpoint is the best-effort service endpoint.
	// +optional
	Endpoint string `json:"endpoint,omitempty"`

	// Conditions represent the latest available observations of the Alice resource.
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:shortName=alice
// +kubebuilder:printcolumn:name="Phase",type=string,JSONPath=".status.phase"
// +kubebuilder:printcolumn:name="Ready",type=integer,JSONPath=".status.readyReplicas"
// +kubebuilder:printcolumn:name="Replicas",type=integer,JSONPath=".status.replicas"
// +kubebuilder:printcolumn:name="Endpoint",type=string,JSONPath=".status.endpoint"
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=".metadata.creationTimestamp"

// Alice is the Schema for the alices API.
type Alice struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is standard object metadata.
	// +optional
	metav1.ObjectMeta `json:"metadata,omitempty"`

	// spec defines the desired state of Alice.
	// +required
	Spec AliceSpec `json:"spec"`

	// status defines the observed state of Alice.
	// +optional
	Status AliceStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// AliceList contains a list of Alice.
type AliceList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Alice `json:"items"`
}

func init() {
	SchemeBuilder.Register(&Alice{}, &AliceList{})
}
