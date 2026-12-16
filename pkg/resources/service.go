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
	"strconv"

	llov1alpha1 "github.com/eclipse-aerios/llo-k8s/api/v1alpha1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
)

type K8sService struct {
}

func (s *K8sService) CreateService(serviceComponent *llov1alpha1.ServiceComponentK8s, labels *CustomLabels) *corev1.Service {
	// hardcoded
	serviceType := getServiceType(serviceComponent.Spec.ExposePorts)
	servicePorts := s.CreateServicePorts(serviceComponent)

	service := &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      serviceComponent.Name,
			Namespace: namespace,
			Labels:    labels.All,
		},
		Spec: corev1.ServiceSpec{
			Ports:     servicePorts,
			Selector:  labels.Selector,
			ClusterIP: "",
			Type:      serviceType,
		},
	}

	return service
}

func (s *K8sService) CreateServiceMeta(serviceComponent *llov1alpha1.ServiceComponentK8s, labels *CustomLabels) *corev1.Service {
	return &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      serviceComponent.Name,
			Namespace: namespace,
			Labels:    labels.All,
		},
	}
}

func (s *K8sService) CreateServicePorts(serviceComponent *llov1alpha1.ServiceComponentK8s) []corev1.ServicePort {
	var servicePorts []corev1.ServicePort
	for i, port := range serviceComponent.Spec.Ports {
		sPort := corev1.ServicePort{
			Name:       "port-" + strconv.Itoa(i),
			Protocol:   corev1.Protocol(port.Protocol),
			Port:       port.Number,
			TargetPort: intstr.FromInt(int(port.Number)),
		}
		servicePorts = append(servicePorts, sPort)
	}
	return servicePorts
}

func getServiceType(exposePorts bool) (serviceType corev1.ServiceType) {
	if exposePorts {
		serviceType = corev1.ServiceTypeNodePort
	} else {
		serviceType = corev1.ServiceTypeClusterIP
	}
	return
}
