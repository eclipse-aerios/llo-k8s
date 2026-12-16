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
	"crypto/sha256"
	"encoding/hex"
	"strconv"

	llov1alpha1 "github.com/eclipse-aerios/llo-k8s/api/v1alpha1"
	corev1 "k8s.io/api/core/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

type K8sDeployment struct {
	aerosNetworking *AerosNetworking
}

const (
	namespace = "default"
)

func (d *K8sDeployment) CreateWorkload(serviceComponent *llov1alpha1.ServiceComponentK8s, labels *CustomLabels, wgClientConfig *corev1.ConfigMap, privateRegistrySecret *corev1.Secret) client.Object {
	// initialization
	var containers []corev1.Container
	var initContainers []corev1.Container
	var imagePullSecrets []corev1.LocalObjectReference
	var templateAnnotations map[string]string = map[string]string{}
	var volumes []corev1.Volume
	var privateRegSecretHash = ""
	var wgConfigMapHash = ""

	// Private registry
	if (llov1alpha1.ImageRegistry{}) != serviceComponent.Spec.ImageRegistry {
		registrySecret := corev1.LocalObjectReference{
			Name: serviceComponent.Name + "-registry",
		}
		imagePullSecrets = append(imagePullSecrets, registrySecret)
		// annotations
		privateRegSecretHash = d.CalculateSecretHash(privateRegistrySecret)
		templateAnnotations["private-registry-hash"] = privateRegSecretHash
	}

	// Overlay network (disabled for jobs)
	if (llov1alpha1.NetworkOverlay{}) != serviceComponent.Spec.NetworkOverlay && !serviceComponent.Spec.IsJob {
		// container
		wgClientContainer := d.aerosNetworking.CreateSidecarWgClient(serviceComponent.Name)
		containers = append(containers, *wgClientContainer)
		// volume
		wgClientConfigVolume := d.aerosNetworking.CreateClientConfigVolume(serviceComponent.Name)
		volumes = append(volumes, *wgClientConfigVolume)
		// annotations
		wgConfigMapHash = d.CalculateConfigMapHash(wgClientConfig)
		templateAnnotations["wg-client-config-hash"] = wgConfigMapHash
	}

	mainContainer := d.CreateMainContainer(serviceComponent, labels)
	containers = append(containers, *mainContainer)

	if serviceComponent.Spec.IsJob {
		return d.CreateJob(serviceComponent.Name, serviceComponent.Spec.SelectedIE.Hostname, labels, containers, initContainers, imagePullSecrets, templateAnnotations, volumes)
	} else {
		return d.CreateDeployment(serviceComponent.Name, serviceComponent.Spec.SelectedIE.Hostname, labels, containers, initContainers, imagePullSecrets, templateAnnotations, volumes)
	}

}

func (d *K8sDeployment) CreateMainContainer(serviceComponent *llov1alpha1.ServiceComponentK8s, labels *CustomLabels) *corev1.Container {

	envVars := d.CreateEnvVars(serviceComponent)
	cliArgs := d.CreateCliArgs(serviceComponent)
	containerPorts := d.CreateContainerPorts(serviceComponent)

	privileged := serviceComponent.Spec.Privileged
	securityContext := &corev1.SecurityContext{
		Privileged: &privileged,
	}

	return &corev1.Container{
		Name:            serviceComponent.Name,
		Image:           serviceComponent.Spec.Image,
		Ports:           containerPorts,
		Args:            cliArgs,
		Env:             envVars,
		SecurityContext: securityContext,
	}
}

func (d *K8sDeployment) CreateContainerPorts(serviceComponent *llov1alpha1.ServiceComponentK8s) (containerPorts []corev1.ContainerPort) {
	for i, port := range serviceComponent.Spec.Ports {
		cPort := corev1.ContainerPort{
			Name:          "port-" + strconv.Itoa(i),
			Protocol:      corev1.Protocol(port.Protocol),
			ContainerPort: port.Number,
		}
		containerPorts = append(containerPorts, cPort)
	}
	return
}

func (d *K8sDeployment) CreateEnvVars(serviceComponent *llov1alpha1.ServiceComponentK8s) []corev1.EnvVar {
	var envVars []corev1.EnvVar
	for _, envVar := range serviceComponent.Spec.EnvVars {
		e := corev1.EnvVar{
			Name:  envVar.Key,
			Value: envVar.Value,
		}
		envVars = append(envVars, e)
	}
	return envVars
}

func (d *K8sDeployment) CreateCliArgs(serviceComponent *llov1alpha1.ServiceComponentK8s) []string {
	var cliArgs []string
	for _, arg := range serviceComponent.Spec.CliArgs {
		cliArgs = append(cliArgs, arg.Key)
		if arg.Value != "" {
			cliArgs = append(cliArgs, arg.Value)
		}
	}
	return cliArgs
}

func (d *K8sDeployment) CalculateConfigMapHash(configMap *corev1.ConfigMap) string {
	h := sha256.New()
	for key, value := range configMap.Data {
		h.Write([]byte(key + value))
	}
	return hex.EncodeToString(h.Sum(nil))
}

func (d *K8sDeployment) CalculateSecretHash(secret *corev1.Secret) string {
	dockerConfig := secret.Data[".dockerconfigjson"]
	hash := sha256.Sum256(dockerConfig)
	return hex.EncodeToString(hash[:])
}
