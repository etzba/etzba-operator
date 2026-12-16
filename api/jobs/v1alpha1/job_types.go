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

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

// EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!
// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.

// JobSpec defines the desired state of Job
type JobSpec struct {
	// INSERT ADDITIONAL SPEC FIELDS - desired state of cluster
	// Important: Run "make" to regenerate code after modifying this file
	// The following markers will use OpenAPI v3 schema to validate the value
	// More info: https://book.kubebuilder.io/reference/markers/crd-validation.html

	// +required
	// Uuid is a string that changes every execution to initiate job in kubernetes namespace.
	Uuid *string `json:"uuid"`
	// JobName if added, a job in the namespace that is already created will be used. If not provided, other test configuration should be added
	JobName *string `json:"jobName,omitempty"`
	// StartAfter will set a sleep duration before starting the job in the namespace
	StartAfter *time.Duration `json:"startAfter,omitempty"`
	// Replicas can define how many replicas will run at the same time
	Replicas *int `json:"replicas,omitempty"`
	// TestConfig if provided, will set etz cli commands or yaml files to execute in the namespace.
	TestConfig *TestConfigSpecs `json:"testConfig,omitempty"`
}

type TestConfigSpecs struct {
	// SubCommand is a etz subcommand. It can be pg, api or other sub commands mentioned in https://etzba.com under command and arguments section.
	SubCommand *string `json:"subCommand,omitempty"`
	// GeneralConfig is etz general configuration file. When added, etz command will contain --config=filename. General config files in etz, should
	// not have a subcommand and executed like `etz --config=filename`. The file should be taken from kubernetes configMap
	// and follow the filename path from the volume that is mounted to the job
	GeneralConfig *string `json:"generalConfig,omitempty"`
	// ExecFile is etz execution file. When added, etz command will contain --exec=filename. The file should be taken from kubernetes configMap
	// and follow the filename path from the volume that is mounted to the job
	ExecFile *string `json:"executionFile,omitempty"`
	// AuthFile is additional authentication file. When added, etz command will contain --auth=filename
	AuthFile *string `json:"authFile,omitempty"`
	// CliArguments are etz cli arguments that can run directly from command line interface
	CliArguments *CliArguments `json:"cliArguments,omitempty"`
}

// CliArguments are etz cli arguments that can be set via command line interface. To read more about options and how to use it
// go to https://etzba.com
type CliArguments struct {
	// Checks added a string to command line and should be in a specific syntax. Please read more in https://etzba.com how to add checks from terminal
	Checks *string `json:"checks,omitempty"`
	// Duration is the load test duration (given like 3s or 3m or 1h3m)
	Duration *time.Duration `json:"duration,omitempty"`
	// File is a file located in the file system to upload to web service or a .sql file with a query inside to execute inside a database
	File *string `json:"file,omitempty"`
	// Method is a http method
	Method *string `json:"method,omitempty"`
	// OutputFile is the file path to export results
	OutputFile *string `json:"output,omitempty"`
	// Payload is a raw json string to add to a http request
	Payload *string `json:"payload,omitempty"`
	// Query is a raw sql query
	Query *string `json:"query,omitempty"`
	// Rps are requests per second during the load test
	Rps *int `json:"rps,omitempty"`
	// Url is an http service URL
	Url *string `json:"url,omitempty"`
	// Workers are the amount of go routines running the load test which is similar to vitual users
	Workers *int `json:"workers,omitempty"`
	// Verbose shows worker executions in terminal
	Verbose *bool `json:"vebose,omitempty"`
}

// JobStatus defines the observed state of Job.
type JobStatus struct {
	// INSERT ADDITIONAL STATUS FIELD - define observed state of cluster
	// Important: Run "make" to regenerate code after modifying this file

	// For Kubernetes API conventions, see:
	// https://github.com/kubernetes/community/blob/master/contributors/devel/sig-architecture/api-conventions.md#typical-status-properties

	// conditions represent the current state of the Job resource.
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

// Job is the Schema for the jobs API
type Job struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec defines the desired state of Job
	// +required
	Spec JobSpec `json:"spec"`

	// status defines the observed state of Job
	// +optional
	Status JobStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// JobList contains a list of Job
type JobList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []Job `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(SchemeGroupVersion, &Job{}, &JobList{})
		return nil
	})
}
