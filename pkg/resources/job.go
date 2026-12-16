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
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func (d *K8sDeployment) CreateJob(name string, selectedIeHostname string, labels *CustomLabels, containers []corev1.Container, initContainers []corev1.Container, imagePullSecrets []corev1.LocalObjectReference, templateAnnotations map[string]string, volumes []corev1.Volume) *batchv1.Job {
	// initialization
	var backoffLimit int32 = 4 // hardcoded

	job := &batchv1.Job{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: namespace,
			Labels:    labels.All,
		},
		Spec: batchv1.JobSpec{
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Annotations: templateAnnotations,
					Labels:      labels.All,
				},
				Spec: corev1.PodSpec{
					ImagePullSecrets: imagePullSecrets,
					InitContainers:   initContainers,
					Containers:       containers,
					Volumes:          volumes,
					NodeSelector: map[string]string{
						"kubernetes.io/hostname": selectedIeHostname,
					},
					RestartPolicy: corev1.RestartPolicyOnFailure,
				},
			},
			BackoffLimit: &backoffLimit,
		},
	}

	return job
}
