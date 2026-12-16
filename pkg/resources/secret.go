// Copyright (c) 2024 Contributors to the Eclipse Foundation
//
// See the NOTICE file(s) distributed with this work for additional
// information regarding copyright ownership.
//
// This program and the accompanying materials are made available under
// the terms of the Apache License, Version 2.0, which is available at
// https://www.apache.org/licenses/LICENSE-2.0
//
// SPDX-License-Identifier: Apache-2.0

package resources

import (
	"context"
	"encoding/json"
	"strings"

	llov1alpha1 "github.com/eclipse-aerios/llo-k8s/api/v1alpha1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/log"
)

type ContainerRegistry struct {
}

func (c *ContainerRegistry) CreateContainerRegistrySecret(serviceComponent *llov1alpha1.ServiceComponentK8s) (*corev1.Secret, error) {
	log := log.FromContext(context.Background())
	registryUrl := c.GetContainerRegistryUrl(serviceComponent.Spec.Image, serviceComponent.Spec.ImageRegistry.Url)

	dockerConfig := map[string]interface{}{
		"auths": map[string]interface{}{
			registryUrl: map[string]string{
				"username": serviceComponent.Spec.ImageRegistry.Username,
				"password": serviceComponent.Spec.ImageRegistry.Password,
				// "email":    "my-email@example.com",
				// "auth":     "base64-encoded-auth",
			},
		},
	}
	dockerConfigJSON, err := json.Marshal(dockerConfig)
	if err != nil {
		log.Error(err, "Error marshalling container registry config JSON")
		return nil, err
	}

	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{
			Name:      serviceComponent.Name + "-registry",
			Namespace: namespace,
		},
		Type: corev1.SecretTypeDockerConfigJson,
		Data: map[string][]byte{
			corev1.DockerConfigJsonKey: dockerConfigJSON,
		},
	}
	return secret, nil
}

func (c *ContainerRegistry) CreateImagePullSecret(serviceComponent *llov1alpha1.ServiceComponentK8s) *corev1.LocalObjectReference {
	return &corev1.LocalObjectReference{
		Name: serviceComponent.Name + "-registry",
	}
}

func (c *ContainerRegistry) ImageIsFromDockerHub(image string) bool {
	if strings.Contains(image, "registry.hub.docker.com") || strings.Contains(image, "docker.io") || !strings.Contains(image, ".") {
		return true
	} else {
		return false
	}
}

func (c *ContainerRegistry) GetContainerRegistryUrl(image string, specRegistryUrl string) (registryUrl string) {
	if specRegistryUrl == "" {
		if c.ImageIsFromDockerHub(image) {
			// fmt.Println("The image is from Dockerhub")
			registryUrl = "https://index.docker.io/v1/"
		} else {
			registryUrl = strings.Split(image, "/")[0]
		}
	} else {
		registryUrl = specRegistryUrl
	}
	return
}
