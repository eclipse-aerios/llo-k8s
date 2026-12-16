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
	"fmt"
	"regexp"
	"strings"

	llov1alpha1 "github.com/eclipse-aerios/llo-k8s/api/v1alpha1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const clientConfigVolumeName = "wg-config"
const wireguardImage = "ghcr.io/linuxserver/wireguard"
const defaultMtu = 1420
const defaultPersistentKeepalive = 25

type AerosNetworking struct {
}

func (n *AerosNetworking) CreateSidecarWgClient(name string) *corev1.Container {
	return &corev1.Container{
		Name:  "wg-client",
		Image: wireguardImage,
		Ports: []corev1.ContainerPort{},
		// Args:  []string{},
		Env: []corev1.EnvVar{
			{Name: "WG_DISABLE_IPV6", Value: "yes"},
		},
		VolumeMounts: []corev1.VolumeMount{
			*n.CreateSidecarVolumeMount(),
		},
		SecurityContext: n.CreateSidecarSecurityContext(),
	}
}

func (n *AerosNetworking) CreateClientConfig(name string, networkConfig *llov1alpha1.NetworkOverlay, labels *CustomLabels) *corev1.ConfigMap {
	if networkConfig.Mtu == 0 {
		networkConfig.Mtu = defaultMtu
	}
	if networkConfig.PersistentKeepalive == 0 {
		networkConfig.PersistentKeepalive = defaultPersistentKeepalive
	}
	networkConfig.Endpoint, _ = prepareEndpointUrl(networkConfig.Endpoint)

	configData := fmt.Sprintf(`
	[Interface]
	Address = %s
	PrivateKey = %s
	DNS = %s
	MTU = %d

	[Peer]
	PublicKey = %s
	Endpoint = %s
	AllowedIPs = %s
	PersistentKeepalive = %d
	`, networkConfig.InternalIp, networkConfig.PrivateKey, networkConfig.Dns, networkConfig.Mtu, networkConfig.PublicKey, networkConfig.Endpoint, networkConfig.AllowedIps, networkConfig.PersistentKeepalive)

	return &corev1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name + "-wg-config",
			Namespace: namespace,
			Labels:    labels.All,
		},
		Data: map[string]string{
			"wg0.conf": configData,
		},
	}
}

func (n *AerosNetworking) CreateClientConfigVolume(name string) *corev1.Volume {
	return &corev1.Volume{
		Name: clientConfigVolumeName,
		VolumeSource: corev1.VolumeSource{
			ConfigMap: &corev1.ConfigMapVolumeSource{
				LocalObjectReference: corev1.LocalObjectReference{Name: name + "-wg-config"},
				DefaultMode:          int32Ptr(0600),
			},
		},
	}
}

func (n *AerosNetworking) CreateSidecarVolumeMount() *corev1.VolumeMount {
	return &corev1.VolumeMount{
		Name:      clientConfigVolumeName,
		MountPath: "/config/wg_confs",
		ReadOnly:  false,
	}
}

func (n *AerosNetworking) CreateSidecarSecurityContext() *corev1.SecurityContext {
	return &corev1.SecurityContext{
		Capabilities: &corev1.Capabilities{
			Add: []corev1.Capability{"NET_ADMIN", "SYS_MODULE"},
		},
		Privileged: boolPtr(true),
	}
}

func boolPtr(b bool) *bool {
	return &b
}

func int32Ptr(i int32) *int32 {
	return &i
}

func prepareEndpointUrl(endpoint string) (string, error) {
	wordsToRemove := []string{"http", "https", "://"}
	pattern := `\b(` + strings.Join(wordsToRemove, "|") + `)\b`
	reg, err := regexp.Compile(pattern)
	if err != nil {
		// log.Error(err, "Error compiling regex")
		return endpoint, err
	}
	endpoint = reg.ReplaceAllString(endpoint, "")
	return endpoint, nil
}
