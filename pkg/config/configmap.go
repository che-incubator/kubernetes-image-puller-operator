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

package config

import (
	"encoding/json"
	"reflect"
	"strconv"
	"strings"

	chev1alpha1 "github.com/che-incubator/kubernetes-image-puller-operator/api/v1alpha1"
	"github.com/che-incubator/kubernetes-image-puller-operator/pkg/defaults"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func NewImagePullerConfigMap(instance *chev1alpha1.KubernetesImagePuller) *corev1.ConfigMap {
	defaultConfigMap := DefaultImagePullerConfigMap(instance.Namespace, instance.Spec.ConfigMapName)
	newConfigMap := mergeConfigMapWithCR(instance, defaultConfigMap)
	newConfigMap.OwnerReferences = []metav1.OwnerReference{
		*metav1.NewControllerRef(instance, chev1alpha1.GroupVersion.WithKind("KubernetesImagePuller")),
	}
	return newConfigMap
}

func DefaultImagePullerConfigMap(namespace string, name string) *corev1.ConfigMap {
	configMapName := defaults.ConfigMapName
	if name != "" {
		configMapName = name
	}
	return &corev1.ConfigMap{
		TypeMeta: metav1.TypeMeta{
			Kind:       "ConfigMap",
			APIVersion: corev1.SchemeGroupVersion.String(),
		},
		ObjectMeta: metav1.ObjectMeta{
			Name:      configMapName,
			Namespace: namespace,
			Labels: map[string]string{
				"app": defaults.AppLabelValue,
			},
		},
		Data: map[string]string{
			"DAEMONSET_NAME":         defaults.DaemonSetName,
			"IMAGES":                 "che-code=quay.io/che-incubator/che-code:next;base-developer-image=quay.io/devfile/base-developer-image:ubi9-latest",
			"CACHING_INTERVAL_HOURS": "1",
			"CACHING_MEMORY_REQUEST": "10Mi",
			"CACHING_MEMORY_LIMIT":   "20Mi",
			"CACHING_CPU_REQUEST":    ".05",
			"CACHING_CPU_LIMIT":      ".2",
			"NODE_SELECTOR":          "{}",
			"IMAGE_PULL_SECRETS":     "",
			"AFFINITY":               "{}",
			"TOLERATIONS":            "[]",
			"KIP_IMAGE":              defaults.ImagePullerImage,
			"NAMESPACE":              namespace,
		},
	}
}

func ConfigMapsDiffer(new, old *corev1.ConfigMap) bool {
	if reflect.DeepEqual(new.Data, old.Data) && new.Name == old.Name {
		return false
	}
	return true
}

// mergeConfigMapWithCR copies the fields set on the custom resource into the
// ConfigMap consumed by kubernetes-image-puller. The downstream reads plain
// environment-style strings, so the typed spec fields are serialized here.
func mergeConfigMapWithCR(instance *chev1alpha1.KubernetesImagePuller, defaultConfigMap *corev1.ConfigMap) *corev1.ConfigMap {
	if instance.Spec.Images != "" {
		defaultConfigMap.Data["IMAGES"] = instance.Spec.Images
	}
	if hours := instance.Spec.CachingIntervalHours; hours != nil {
		defaultConfigMap.Data["CACHING_INTERVAL_HOURS"] = strconv.FormatInt(int64(*hours), 10)
	}
	if quantity := instance.Spec.CachingMemoryRequest; quantity != nil {
		defaultConfigMap.Data["CACHING_MEMORY_REQUEST"] = quantity.String()
	}
	if quantity := instance.Spec.CachingMemoryLimit; quantity != nil {
		defaultConfigMap.Data["CACHING_MEMORY_LIMIT"] = quantity.String()
	}
	if quantity := instance.Spec.CachingCpuRequest; quantity != nil {
		defaultConfigMap.Data["CACHING_CPU_REQUEST"] = quantity.String()
	}
	if quantity := instance.Spec.CachingCpuLimit; quantity != nil {
		defaultConfigMap.Data["CACHING_CPU_LIMIT"] = quantity.String()
	}
	if len(instance.Spec.NodeSelector) > 0 {
		setJSONField(defaultConfigMap.Data, "NODE_SELECTOR", instance.Spec.NodeSelector)
	}
	if len(instance.Spec.ImagePullSecrets) > 0 {
		defaultConfigMap.Data["IMAGE_PULL_SECRETS"] = joinSecretNames(instance.Spec.ImagePullSecrets)
	}
	if instance.Spec.Affinity != nil {
		setJSONField(defaultConfigMap.Data, "AFFINITY", instance.Spec.Affinity)
	}
	if len(instance.Spec.Tolerations) > 0 {
		setJSONField(defaultConfigMap.Data, "TOLERATIONS", instance.Spec.Tolerations)
	}
	if instance.Spec.DaemonsetName != "" {
		defaultConfigMap.Data["DAEMONSET_NAME"] = instance.Spec.DaemonsetName
	}

	defaultConfigMap.Data["KIP_IMAGE"] = instance.GetImagePullerImage()

	return defaultConfigMap
}

// setJSONField renders a Kubernetes API type as the JSON string
// kubernetes-image-puller expects in a ConfigMap key. The values passed here
// are plain structs with JSON tags, so marshalling cannot fail.
func setJSONField(data map[string]string, key string, value interface{}) {
	serialized, err := json.Marshal(value)
	if err != nil {
		return
	}
	data[key] = string(serialized)
}

// joinSecretNames renders the image pull secrets as the semicolon-separated
// list of secret names kubernetes-image-puller expects.
func joinSecretNames(secrets []corev1.LocalObjectReference) string {
	names := make([]string, 0, len(secrets))
	for _, secret := range secrets {
		names = append(names, secret.Name)
	}
	return strings.Join(names, ";")
}
