//
// Copyright (c) 2012-2021 Red Hat, Inc.
// This program and the accompanying materials are made
// available under the terms of the Eclipse Public License 2.0
// which is available at https://www.eclipse.org/legal/epl-2.0/
//
// SPDX-License-Identifier: EPL-2.0
//
// Contributors:
//   Red Hat, Inc. - initial API and implementation
//

package v1alpha1

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/che-incubator/kubernetes-image-puller-operator/pkg/defaults"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/log"
)

// EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!
// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.

// KubernetesImagePullerSpec defines the desired state of KubernetesImagePuller
type KubernetesImagePullerSpec struct {
	// +operator-sdk:csv:customresourcedefinitions:type=spec,displayName="ConfigMap name"
	ConfigMapName string `json:"configMapName,omitempty"`
	// +operator-sdk:csv:customresourcedefinitions:type=spec,displayName="DaemonSet name"
	DaemonsetName string `json:"daemonsetName,omitempty"`
	// +operator-sdk:csv:customresourcedefinitions:type=spec,displayName="Deployment name"
	DeploymentName string `json:"deploymentName,omitempty"`
	// +operator-sdk:csv:customresourcedefinitions:type=spec,displayName="Images to pull"
	Images string `json:"images,omitempty"`
	// CachingIntervalHours is the number of hours between DaemonSet health
	// checks. Zero means no delay between checks.
	// +kubebuilder:validation:Minimum=0
	// +operator-sdk:csv:customresourcedefinitions:type=spec,displayName="Caching internal hours"
	CachingIntervalHours *int32 `json:"cachingIntervalHours,omitempty"`
	// CachingMemoryRequest is the memory request for each cached image.
	// +operator-sdk:csv:customresourcedefinitions:type=spec,displayName="Caching memory request"
	CachingMemoryRequest *resource.Quantity `json:"cachingMemoryRequest,omitempty"`
	// CachingMemoryLimit is the memory limit for each cached image.
	// +operator-sdk:csv:customresourcedefinitions:type=spec,displayName="Cache memory limit"
	CachingMemoryLimit *resource.Quantity `json:"cachingMemoryLimit,omitempty"`
	// CachingCpuRequest is the CPU request for each cached image.
	// +operator-sdk:csv:customresourcedefinitions:type=spec,displayName="Caching CPU request"
	CachingCpuRequest *resource.Quantity `json:"cachingCPURequest,omitempty"`
	// CachingCpuLimit is the CPU limit for each cached image.
	// +operator-sdk:csv:customresourcedefinitions:type=spec,displayName="Caching CPU limit"
	CachingCpuLimit *resource.Quantity `json:"cachingCPULimit,omitempty"`
	// NodeSelector is applied to the pods created by the DaemonSet.
	// +operator-sdk:csv:customresourcedefinitions:type=spec,displayName="NodeSelector"
	NodeSelector map[string]string `json:"nodeSelector,omitempty"`
	// ImagePullSecrets are the secrets the DaemonSet pods use to pull images.
	// +operator-sdk:csv:customresourcedefinitions:type=spec,displayName="ImagePull secrets"
	ImagePullSecrets []corev1.LocalObjectReference `json:"imagePullSecrets,omitempty"`
	// Affinity is applied to the pods created by the DaemonSet.
	// +operator-sdk:csv:customresourcedefinitions:type=spec,displayName="Affinity"
	Affinity *corev1.Affinity `json:"affinity,omitempty"`
	// Tolerations are applied to the pods created by the DaemonSet.
	// +operator-sdk:csv:customresourcedefinitions:type=spec,displayName="Tolerations"
	Tolerations []corev1.Toleration `json:"tolerations,omitempty"`
	// +operator-sdk:csv:customresourcedefinitions:type=spec,displayName="ImagePull name"
	ImagePullerImage string `json:"imagePullerImage,omitempty"`
}

// Condition type constants for KubernetesImagePuller status.
//
// Progressing is keyed off ctrl.Result (any requeue) and deployment
// availability — it does not track individual sub-resource rollouts.
// Degraded is set only on reconcile errors, not on transient unavailability.
const (
	ConditionReady       = "Ready"
	ConditionProgressing = "Progressing"
	ConditionDegraded    = "Degraded"
)

// KubernetesImagePullerStatus defines the observed state of KubernetesImagePuller
type KubernetesImagePullerStatus struct {
	// KubernetesImagePuller image in use.
	// +operator-sdk:csv:customresourcedefinitions:type=status
	// +operator-sdk:csv:customresourcedefinitions:type=status,displayName="Image"
	// +operator-sdk:csv:customresourcedefinitions:type=status,xDescriptors="urn:alm:descriptor:text"
	ImagePullerImage string `json:"imagePullerImage,omitempty"`
	// +operator-sdk:csv:customresourcedefinitions:type=status
	// +operator-sdk:csv:customresourcedefinitions:type=status,displayName="Conditions"
	// +operator-sdk:csv:customresourcedefinitions:type=status,xDescriptors="urn:alm:descriptor:io.kubernetes.conditions"
	// +listType=map
	// +listMapKey=type
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// KubernetesImagePuller is the Schema for the kubernetesimagepullers API
// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:path=kubernetesimagepullers,scope=Namespaced
// +kubebuilder:printcolumn:name="Ready",type="string",JSONPath=`.status.conditions[?(@.type=="Ready")].status`
// +kubebuilder:printcolumn:name="Age",type="date",JSONPath=`.metadata.creationTimestamp`
// +operator-sdk:csv:customresourcedefinitions:resources={{ConfigMap,v1},{Deployment,apps/v1},{DaemonSet,apps/v1}}
type KubernetesImagePuller struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   KubernetesImagePullerSpec   `json:"spec,omitempty"`
	Status KubernetesImagePullerStatus `json:"status,omitempty"`
}

//+kubebuilder:object:root=true

// KubernetesImagePullerList contains a list of KubernetesImagePuller
type KubernetesImagePullerList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []KubernetesImagePuller `json:"items"`
}

func (k *KubernetesImagePuller) GetImagePullerImage() string {
	if k.Spec.ImagePullerImage != "" {
		return k.Spec.ImagePullerImage
	}
	return defaults.ImagePullerImage
}

// UnmarshalJSON decodes a KubernetesImagePuller, accepting the deprecated
// string encoding of spec fields that are now structured Kubernetes types.
//
// TEMPORARY MIGRATION SHIM. Remove this method, decodeSpec and the decoding
// helpers below once custom resources using the string encoding are no longer
// expected. It is kept only so that resources created before the typed fields
// landed keep working while their owners migrate; it deliberately logs a
// deprecation warning on every decode to nag them into doing so.
func (k *KubernetesImagePuller) UnmarshalJSON(data []byte) error {
	type alias KubernetesImagePuller
	aux := struct {
		*alias
		Spec json.RawMessage `json:"spec,omitempty"`
	}{alias: (*alias)(k)}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}

	legacy, err := decodeSpec(aux.Spec, &k.Spec)
	if err != nil {
		return err
	}
	if len(legacy) > 0 {
		warnDeprecatedSpecFields(k, legacy)
	}
	return nil
}

// decodeSpec fills spec from the raw spec document. Fields that used to be
// plain strings are decoded from either their typed form or the deprecated
// string form; the names decoded from the deprecated form are returned so the
// caller can warn about them.
//
// This is part of the TEMPORARY MIGRATION SHIM and should be removed together
// with UnmarshalJSON.
func decodeSpec(raw json.RawMessage, spec *KubernetesImagePullerSpec) ([]string, error) {
	type alias KubernetesImagePullerSpec
	aux := struct {
		*alias
		NodeSelector         json.RawMessage `json:"nodeSelector,omitempty"`
		Affinity             json.RawMessage `json:"affinity,omitempty"`
		Tolerations          json.RawMessage `json:"tolerations,omitempty"`
		ImagePullSecrets     json.RawMessage `json:"imagePullSecrets,omitempty"`
		CachingIntervalHours json.RawMessage `json:"cachingIntervalHours,omitempty"`
		CachingMemoryRequest json.RawMessage `json:"cachingMemoryRequest,omitempty"`
		CachingMemoryLimit   json.RawMessage `json:"cachingMemoryLimit,omitempty"`
		CachingCpuRequest    json.RawMessage `json:"cachingCPURequest,omitempty"`
		CachingCpuLimit      json.RawMessage `json:"cachingCPULimit,omitempty"`
	}{alias: (*alias)(spec)}
	if len(raw) == 0 {
		return nil, nil
	}
	if err := json.Unmarshal(raw, &aux); err != nil {
		return nil, err
	}

	var legacy []string

	for _, field := range []struct {
		name   string
		raw    json.RawMessage
		target interface{}
	}{
		{"nodeSelector", aux.NodeSelector, &spec.NodeSelector},
		{"affinity", aux.Affinity, &spec.Affinity},
		{"tolerations", aux.Tolerations, &spec.Tolerations},
	} {
		converted, err := decodeLegacyJSON(field.raw, field.target)
		if err != nil {
			return legacy, fmt.Errorf("%s: %w", field.name, err)
		}
		if converted {
			legacy = append(legacy, field.name)
		}
	}

	for _, field := range []struct {
		name   string
		raw    json.RawMessage
		target interface{}
	}{
		{"cachingMemoryRequest", aux.CachingMemoryRequest, &spec.CachingMemoryRequest},
		{"cachingMemoryLimit", aux.CachingMemoryLimit, &spec.CachingMemoryLimit},
		{"cachingCPURequest", aux.CachingCpuRequest, &spec.CachingCpuRequest},
		{"cachingCPULimit", aux.CachingCpuLimit, &spec.CachingCpuLimit},
	} {
		converted, err := decodeLegacyQuantity(field.raw, field.target)
		if err != nil {
			return legacy, fmt.Errorf("%s: %w", field.name, err)
		}
		if converted {
			legacy = append(legacy, field.name)
		}
	}

	if value, ok := legacyString(aux.ImagePullSecrets); ok {
		legacy = append(legacy, "imagePullSecrets")
		spec.ImagePullSecrets = legacyImagePullSecrets(value)
	} else if err := decodeOptional(aux.ImagePullSecrets, &spec.ImagePullSecrets); err != nil {
		return legacy, fmt.Errorf("imagePullSecrets: %w", err)
	}

	if value, ok := legacyString(aux.CachingIntervalHours); ok {
		legacy = append(legacy, "cachingIntervalHours")
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			hours, err := strconv.ParseInt(trimmed, 10, 32)
			if err != nil {
				return legacy, fmt.Errorf("cachingIntervalHours: %w", err)
			}
			spec.CachingIntervalHours = ptr.To(int32(hours))
		}
	} else if err := decodeOptional(aux.CachingIntervalHours, &spec.CachingIntervalHours); err != nil {
		return legacy, fmt.Errorf("cachingIntervalHours: %w", err)
	}

	return legacy, nil
}

// decodeLegacyJSON decodes raw into target, treating a JSON string as the
// deprecated form: the string content is itself JSON. It reports whether the
// deprecated form was used. Part of the temporary migration shim.
func decodeLegacyJSON(raw json.RawMessage, target interface{}) (bool, error) {
	value, ok := legacyString(raw)
	if !ok {
		return false, decodeOptional(raw, target)
	}
	if strings.TrimSpace(value) == "" {
		return true, nil
	}
	return true, json.Unmarshal([]byte(value), target)
}

// decodeLegacyQuantity decodes a resource quantity, treating the empty string
// that the deprecated string schema accepted as unset. It reports whether the
// deprecated form was used. Part of the temporary migration shim.
func decodeLegacyQuantity(raw json.RawMessage, target interface{}) (bool, error) {
	if len(raw) == 0 {
		return false, nil
	}
	if value, ok := legacyString(raw); ok && strings.TrimSpace(value) == "" {
		// Empty quantities were valid under the old schema and the operator
		// ignored them, so leave the field unset to keep the default.
		return true, nil
	}
	return false, json.Unmarshal(raw, target)
}

// legacyString returns the string value of raw when raw is a JSON string.
// Part of the temporary migration shim.
func legacyString(raw json.RawMessage) (string, bool) {
	if len(raw) == 0 || raw[0] != '"' {
		return "", false
	}
	var value string
	if err := json.Unmarshal(raw, &value); err != nil {
		return "", false
	}
	return value, true
}

// decodeOptional unmarshals raw into target, leaving target untouched when the
// field is absent. Part of the temporary migration shim.
func decodeOptional(raw json.RawMessage, target interface{}) error {
	if len(raw) == 0 {
		return nil
	}
	return json.Unmarshal(raw, target)
}

// legacyImagePullSecrets converts the deprecated semicolon-separated list of
// secret names into the typed representation. This is part of the temporary
// migration shim.
func legacyImagePullSecrets(value string) []corev1.LocalObjectReference {
	var secrets []corev1.LocalObjectReference
	for _, name := range strings.Split(value, ";") {
		if name = strings.TrimSpace(name); name != "" {
			secrets = append(secrets, corev1.LocalObjectReference{Name: name})
		}
	}
	return secrets
}

// warnDeprecatedSpecFields reports that a custom resource still uses the
// deprecated string encoding of spec fields. It is a variable so tests can
// capture the warning.
//
// The warning is intentional and fires on every decode: it should keep
// nagging until the resource is rewritten in the typed form. Remove it with the
// rest of the temporary migration shim.
var warnDeprecatedSpecFields = func(k *KubernetesImagePuller, fields []string) {
	log.Log.Info("KubernetesImagePuller uses deprecated string spec fields; "+
		"rewrite them in the typed form, because this compatibility shim will be removed in a future release",
		"namespace", k.Namespace, "name", k.Name, "fields", fields)
}

func addKnownTypes(s *runtime.Scheme) error {
	s.AddKnownTypes(GroupVersion,
		&KubernetesImagePuller{},
		&KubernetesImagePullerList{},
	)
	metav1.AddToGroupVersion(s, GroupVersion)
	return nil
}
