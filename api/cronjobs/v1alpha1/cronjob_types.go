/*
Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package v1alpha1

import (
	"time"

	"github.com/etzba/etzba-operator/api/jobs/v1alpha1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

// EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!
// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.

// CronjobSpec defines the desired state of Cronjob
type CronjobSpec struct {
	// INSERT ADDITIONAL SPEC FIELDS - desired state of cluster
	// Important: Run "make" to regenerate code after modifying this file
	// The following markers will use OpenAPI v3 schema to validate the value
	// More info: https://book.kubebuilder.io/reference/markers/crd-validation.html

	// +required
	Uuid       *string          `json:"uuid"`
	Schedule   *string          `json:"schedule"`
	JobName    *string          `json:"jobName,omitempty"`
	StartAfter *time.Duration   `json:"startAfter,omitempty"`
	Replicas   *int             `json:"replicas,omitempty"`
	TestConfig *TestConfigSpecs `json:"testConfig,omitempty"`
}

type TestConfigSpecs struct {
	SubCommand    *string                `json:"subCommand,omitempty"`
	GeneralConfig *string                `json:"generalConfig,omitempty"`
	ExecutionFile *string                `json:"executionFile,omitempty"`
	CliArguments  *v1alpha1.CliArguments `json:"cliArguments,omitempty"`
}

// CronjobStatus defines the observed state of Cronjob.
type CronjobStatus struct {
	// INSERT ADDITIONAL STATUS FIELD - define observed state of cluster
	// Important: Run "make" to regenerate code after modifying this file

	// For Kubernetes API conventions, see:
	// https://github.com/kubernetes/community/blob/master/contributors/devel/sig-architecture/api-conventions.md#typical-status-properties

	// conditions represent the current state of the Cronjob resource.
	// Each condition has a unique type and reflects the status of a specific aspect of the resource.
	//
	// Standard condition types include:
	// - "Available": the resource is fully functional
	// - "Progressing": the resource is being created or updated
	// - "Degraded": the resource failed to reach or maintain its desired state
	//
	// The status of each condition is one of True, False, or Unknown.
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status

// Cronjob is the Schema for the cronjobs API
type Cronjob struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec defines the desired state of Cronjob
	// +required
	Spec CronjobSpec `json:"spec"`

	// status defines the observed state of Cronjob
	// +optional
	Status CronjobStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// CronjobList contains a list of Cronjob
type CronjobList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []Cronjob `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(SchemeGroupVersion, &Cronjob{}, &CronjobList{})
		return nil
	})
}
