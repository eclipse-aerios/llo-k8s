/*
Copyright 2024.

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
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!
// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.

type KeyValue struct {
	Key   string `json:"key,omitempty"`
	Value string `json:"value,omitempty"`
}

type NetworkPort struct {
	// Expose the network port outside the node
	Number   int32  `json:"number,omitempty"`
	Protocol string `json:"protocol,omitempty"`
}

// Expose       bool   `json:"expose"`
// ExternalPort int32  `json:"externalPort,omitempty"`

type SelectedIE struct {
	// ID of the Infrastructure Element NGSI-LD entity
	Id string `json:"id"`
	// hostname attribute of the Infrastructure Element NGSI-LD entity
	Hostname string `json:"hostname"`
}

type ImageRegistry struct {
	// Full url of the OCI image registry
	Url string `json:"url,omitempty"`
	// User credentials
	Username string `json:"username,omitempty"`
	Password string `json:"password,omitempty"`
}

// type ImageRegistryCredentials struct {
// 	Username string `json:"username,omitempty"`
// 	Password string `json:"password,omitempty"`
// }

type NetworkOverlay struct {
	InternalIp          string `json:"internalIp,omitempty"`
	Dns                 string `json:"dns,omitempty"`
	PublicKey           string `json:"publicKey,omitempty"`
	PrivateKey          string `json:"privateKey,omitempty"`
	Endpoint            string `json:"endpoint,omitempty"`
	Mtu                 int    `json:"mtu,omitempty"`
	AllowedIps          string `json:"allowedIps,omitempty"`
	PersistentKeepalive int    `json:"persistentKeepalive,omitempty"`
}

// ServiceComponentK8sSpec defines the desired state of ServiceComponentK8s
type ServiceComponentK8sSpec struct {
	// INSERT ADDITIONAL SPEC FIELDS - desired state of cluster
	// Important: Run "make" to regenerate code after modifying this file

	// Selected IE by the HLO
	// +operator-sdk:csv:customresourcedefinitions:type=spec
	SelectedIE SelectedIE `json:"selectedIE"`
	// Container image of the service component
	// +operator-sdk:csv:customresourcedefinitions:type=spec
	Image string `json:"image"`
	// Configuration to use a private container image registry
	// +operator-sdk:csv:customresourcedefinitions:type=spec
	ImageRegistry ImageRegistry `json:"imageRegistry,omitempty"`
	// Deploy as K8s Job
	// +operator-sdk:csv:customresourcedefinitions:type=spec
	IsJob bool `json:"isJob,omitempty"`
	// Ports to expose
	// +operator-sdk:csv:customresourcedefinitions:type=spec
	Ports []NetworkPort `json:"ports,omitempty"`
	// Expose the network ports outside the node
	// +operator-sdk:csv:customresourcedefinitions:type=spec
	ExposePorts bool `json:"exposePorts,omitempty"`
	// Environment variables
	// +operator-sdk:csv:customresourcedefinitions:type=spec
	EnvVars []KeyValue `json:"envVars,omitempty"`
	// CLI arguments
	// +operator-sdk:csv:customresourcedefinitions:type=spec
	CliArgs []KeyValue `json:"cliArgs,omitempty"`
	// Privileged opt
	// +operator-sdk:csv:customresourcedefinitions:type=spec
	Privileged bool `json:"privileged,omitempty"`
	// aerOS network overlay configuration
	// +operator-sdk:csv:customresourcedefinitions:type=spec
	NetworkOverlay NetworkOverlay `json:"networkOverlay,omitempty"`
}

// ServiceComponentK8sStatus defines the observed state of ServiceComponentK8s
type ServiceComponentK8sStatus struct {
	// INSERT ADDITIONAL STATUS FIELD - define observed state of cluster
	// Important: Run "make" to regenerate code after modifying this file
	Conditions         []metav1.Condition `json:"conditions,omitempty"`
	ObservedGeneration int64              `json:"observedGeneration,omitempty"`
	Status             string             `json:"status,omitempty"`
}

//+kubebuilder:object:root=true
//+kubebuilder:subresource:status

// ServiceComponentK8s is the Schema for the servicecomponentk8s API
type ServiceComponentK8s struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   ServiceComponentK8sSpec   `json:"spec,omitempty"`
	Status ServiceComponentK8sStatus `json:"status,omitempty"`
}

//+kubebuilder:object:root=true

// ServiceComponentK8sList contains a list of ServiceComponentK8s
type ServiceComponentK8sList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []ServiceComponentK8s `json:"items"`
}

func init() {
	SchemeBuilder.Register(&ServiceComponentK8s{}, &ServiceComponentK8sList{})
}
