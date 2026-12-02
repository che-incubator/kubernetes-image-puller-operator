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
	"reflect"
	"testing"

	corev1 "k8s.io/api/core/v1"
)

// captureDeprecationWarnings replaces the deprecation warning sink for the
// duration of the test and returns the fields reported for each object.
func captureDeprecationWarnings(t *testing.T) *[][]string {
	t.Helper()
	original := warnDeprecatedSpecFields
	t.Cleanup(func() { warnDeprecatedSpecFields = original })

	var reported [][]string
	warnDeprecatedSpecFields = func(_ *KubernetesImagePuller, fields []string) {
		reported = append(reported, fields)
	}
	return &reported
}

func decodePuller(t *testing.T, document string) *KubernetesImagePuller {
	t.Helper()
	puller := &KubernetesImagePuller{}
	if err := json.Unmarshal([]byte(document), puller); err != nil {
		t.Fatalf("Error decoding KubernetesImagePuller: %v", err)
	}
	return puller
}

func TestDecodesDeprecatedStringSpecFields(t *testing.T) {
	reported := captureDeprecationWarnings(t)

	puller := decodePuller(t, `{
		"apiVersion": "che.eclipse.org/v1alpha1",
		"kind": "KubernetesImagePuller",
		"metadata": {"name": "image-puller", "namespace": "che"},
		"spec": {
			"cachingIntervalHours": "7",
			"nodeSelector": "{\"disktype\":\"ssd\"}",
			"affinity": "{\"nodeAffinity\":{\"requiredDuringSchedulingIgnoredDuringExecution\":{\"nodeSelectorTerms\":[{\"matchExpressions\":[{\"key\":\"kubernetes.io/os\",\"operator\":\"In\",\"values\":[\"linux\"]}]}]}}}",
			"tolerations": "[{\"key\":\"key1\",\"operator\":\"Equal\",\"value\":\"value1\",\"effect\":\"NoSchedule\"}]",
			"imagePullSecrets": "secret-a; secret-b"
		}
	}`)

	if puller.Name != "image-puller" || puller.Namespace != "che" {
		t.Errorf("Expected metadata to be decoded, got name %q in namespace %q", puller.Name, puller.Namespace)
	}
	if puller.Spec.CachingIntervalHours == nil || *puller.Spec.CachingIntervalHours != 7 {
		t.Errorf("Expected cachingIntervalHours 7, got %v", puller.Spec.CachingIntervalHours)
	}
	if want := map[string]string{"disktype": "ssd"}; !reflect.DeepEqual(puller.Spec.NodeSelector, want) {
		t.Errorf("Expected nodeSelector %v, got %v", want, puller.Spec.NodeSelector)
	}
	if puller.Spec.Affinity == nil || puller.Spec.Affinity.NodeAffinity == nil {
		t.Fatalf("Expected affinity to be decoded, got %v", puller.Spec.Affinity)
	}
	terms := puller.Spec.Affinity.NodeAffinity.RequiredDuringSchedulingIgnoredDuringExecution.NodeSelectorTerms
	if len(terms) != 1 || len(terms[0].MatchExpressions) != 1 || terms[0].MatchExpressions[0].Key != "kubernetes.io/os" {
		t.Errorf("Unexpected affinity: %v", puller.Spec.Affinity)
	}
	if len(puller.Spec.Tolerations) != 1 || puller.Spec.Tolerations[0].Key != "key1" ||
		puller.Spec.Tolerations[0].Value != "value1" || puller.Spec.Tolerations[0].Effect != corev1.TaintEffectNoSchedule {
		t.Errorf("Unexpected tolerations: %v", puller.Spec.Tolerations)
	}
	wantSecrets := []corev1.LocalObjectReference{{Name: "secret-a"}, {Name: "secret-b"}}
	if !reflect.DeepEqual(puller.Spec.ImagePullSecrets, wantSecrets) {
		t.Errorf("Expected imagePullSecrets %v, got %v", wantSecrets, puller.Spec.ImagePullSecrets)
	}

	if len(*reported) != 1 {
		t.Fatalf("Expected one deprecation warning, got %d", len(*reported))
	}
	wantFields := []string{"nodeSelector", "affinity", "tolerations", "imagePullSecrets", "cachingIntervalHours"}
	if !reflect.DeepEqual((*reported)[0], wantFields) {
		t.Errorf("Expected reported fields %v, got %v", wantFields, (*reported)[0])
	}
}

func TestDecodesEmptyDeprecatedStringSpecFields(t *testing.T) {
	reported := captureDeprecationWarnings(t)

	puller := decodePuller(t, `{
		"metadata": {"name": "image-puller", "namespace": "che"},
		"spec": {
			"cachingIntervalHours": "",
			"cachingMemoryRequest": "",
			"cachingMemoryLimit": "",
			"cachingCPURequest": "",
			"cachingCPULimit": "",
			"nodeSelector": "",
			"affinity": "",
			"tolerations": "",
			"imagePullSecrets": " "
		}
	}`)

	if puller.Spec.CachingIntervalHours != nil {
		t.Errorf("Expected cachingIntervalHours to stay unset, got %v", *puller.Spec.CachingIntervalHours)
	}
	if puller.Spec.CachingMemoryRequest != nil {
		t.Errorf("Expected cachingMemoryRequest to stay unset, got %v", *puller.Spec.CachingMemoryRequest)
	}
	if puller.Spec.CachingMemoryLimit != nil {
		t.Errorf("Expected cachingMemoryLimit to stay unset, got %v", *puller.Spec.CachingMemoryLimit)
	}
	if puller.Spec.CachingCpuRequest != nil {
		t.Errorf("Expected cachingCPURequest to stay unset, got %v", *puller.Spec.CachingCpuRequest)
	}
	if puller.Spec.CachingCpuLimit != nil {
		t.Errorf("Expected cachingCPULimit to stay unset, got %v", *puller.Spec.CachingCpuLimit)
	}
	if puller.Spec.NodeSelector != nil {
		t.Errorf("Expected nodeSelector to stay unset, got %v", puller.Spec.NodeSelector)
	}
	if puller.Spec.Affinity != nil {
		t.Errorf("Expected affinity to stay unset, got %v", puller.Spec.Affinity)
	}
	if puller.Spec.Tolerations != nil {
		t.Errorf("Expected tolerations to stay unset, got %v", puller.Spec.Tolerations)
	}
	if puller.Spec.ImagePullSecrets != nil {
		t.Errorf("Expected imagePullSecrets to stay unset, got %v", puller.Spec.ImagePullSecrets)
	}
	if len(*reported) != 1 || len((*reported)[0]) != 9 {
		t.Errorf("Expected all legacy fields to be reported, got %v", *reported)
	}
}

// TestDecodesEachEmptyLegacyQuantityField covers every quantity field on its
// own, because a single shared document would pass even if only one field were
// handled.
func TestDecodesEachEmptyLegacyQuantityField(t *testing.T) {
	reported := captureDeprecationWarnings(t)

	for _, field := range []string{
		"cachingMemoryRequest",
		"cachingMemoryLimit",
		"cachingCPURequest",
		"cachingCPULimit",
	} {
		t.Run(field, func(t *testing.T) {
			puller := decodePuller(t, `{
				"metadata": {"name": "image-puller", "namespace": "che"},
				"spec": {"`+field+`": ""}
			}`)

			spec := reflect.ValueOf(puller.Spec)
			quantity := spec.FieldByName(map[string]string{
				"cachingMemoryRequest": "CachingMemoryRequest",
				"cachingMemoryLimit":   "CachingMemoryLimit",
				"cachingCPURequest":    "CachingCpuRequest",
				"cachingCPULimit":      "CachingCpuLimit",
			}[field])
			if !quantity.IsNil() {
				t.Errorf("Expected %s to stay unset, got %v", field, quantity.Interface())
			}
			if len(*reported) == 0 || !reflect.DeepEqual((*reported)[len(*reported)-1], []string{field}) {
				t.Errorf("Expected %s to be reported as deprecated, got %v", field, *reported)
			}
		})
	}
}

func TestDecodesTypedSpecFieldsWithoutWarnings(t *testing.T) {
	reported := captureDeprecationWarnings(t)

	puller := decodePuller(t, `{
		"metadata": {"name": "image-puller", "namespace": "che"},
		"spec": {
			"cachingIntervalHours": 7,
			"cachingMemoryRequest": "10Mi",
			"cachingCPURequest": "50m",
			"nodeSelector": {"disktype": "ssd"},
			"imagePullSecrets": [{"name": "secret-a"}],
			"tolerations": [{"key": "key1", "operator": "Equal", "value": "value1", "effect": "NoSchedule"}]
		}
	}`)

	if len(*reported) != 0 {
		t.Errorf("Expected no deprecation warnings, got %v", *reported)
	}
	if puller.Spec.CachingIntervalHours == nil || *puller.Spec.CachingIntervalHours != 7 {
		t.Errorf("Expected cachingIntervalHours 7, got %v", puller.Spec.CachingIntervalHours)
	}
	if puller.Spec.CachingMemoryRequest == nil || puller.Spec.CachingMemoryRequest.String() != "10Mi" {
		t.Errorf("Expected cachingMemoryRequest 10Mi, got %v", puller.Spec.CachingMemoryRequest)
	}
	if puller.Spec.CachingCpuRequest == nil || puller.Spec.CachingCpuRequest.String() != "50m" {
		t.Errorf("Expected cachingCPURequest 50m, got %v", puller.Spec.CachingCpuRequest)
	}
	if want := map[string]string{"disktype": "ssd"}; !reflect.DeepEqual(puller.Spec.NodeSelector, want) {
		t.Errorf("Expected nodeSelector %v, got %v", want, puller.Spec.NodeSelector)
	}
	if len(puller.Spec.ImagePullSecrets) != 1 || puller.Spec.ImagePullSecrets[0].Name != "secret-a" {
		t.Errorf("Unexpected imagePullSecrets: %v", puller.Spec.ImagePullSecrets)
	}
	if len(puller.Spec.Tolerations) != 1 || puller.Spec.Tolerations[0].Key != "key1" {
		t.Errorf("Unexpected tolerations: %v", puller.Spec.Tolerations)
	}
}

func TestDecodesInvalidDeprecatedStringSpecFields(t *testing.T) {
	captureDeprecationWarnings(t)

	for _, tc := range []struct {
		name string
		spec string
	}{
		{name: "nodeSelector", spec: `{"nodeSelector": "not-json"}`},
		{name: "tolerations", spec: `{"tolerations": "[nomatch"}`},
		{name: "cachingIntervalHours", spec: `{"cachingIntervalHours": "two"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			puller := &KubernetesImagePuller{}
			if err := json.Unmarshal([]byte(`{"spec": `+tc.spec+`}`), puller); err == nil {
				t.Errorf("Expected an error decoding legacy %s", tc.name)
			}
		})
	}
}
