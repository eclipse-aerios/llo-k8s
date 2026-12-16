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

package controller

import (
	"fmt"
	"regexp"

	llov1alpha1 "github.com/eclipse-aerios/llo-k8s/api/v1alpha1"
	contextbroker "github.com/eclipse-aerios/llo-k8s/pkg/context-broker"
	"github.com/go-logr/logr"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func (r *ServiceComponentK8sReconciler) IsNewInstance(serviceComponent *llov1alpha1.ServiceComponentK8s) bool {
	for _, condition := range serviceComponent.Status.Conditions {
		if condition.Type == "Initialized" && condition.Status == metav1.ConditionTrue {
			return false // Already initialized, so it’s not new
		}
	}
	return true // Condition missing or false, so it’s considered new
}

func (r *ServiceComponentK8sReconciler) ShowServiceComponentLogs(serviceComponent *llov1alpha1.ServiceComponentK8s, log logr.Logger) {
	log.Info("Selected IE to deploy the service", "ID", serviceComponent.Spec.SelectedIE.Id, "Hostname", serviceComponent.Spec.SelectedIE.Hostname)
	log.Info("Selected IE to deploy the service: " + serviceComponent.Spec.SelectedIE.Id + " Hostname: " + serviceComponent.Spec.SelectedIE.Hostname)
	log.Info("Service ID: " + serviceComponent.ObjectMeta.Labels["app.kubernetes.io/part-of"])
	log.Info("Service Component ID: " + serviceComponent.ObjectMeta.Labels["app.kubernetes.io/instance"])
	log.Info("Service container image: " + serviceComponent.Spec.Image)
}

func GetService(serviceComponent *llov1alpha1.ServiceComponentK8s) (string, error) {
	serviceId := serviceComponent.Labels["app.kubernetes.io/part-of"]
	pattern := `(urn_ngsi-ld_Service_|Service_)`
	reg, err := regexp.Compile(pattern)
	if err != nil {
		// log.Error(err, "Error compiling regex")
		return "", err
	}
	serviceName := reg.ReplaceAllString(serviceId, "")
	return serviceName, nil
}

func GetServiceComponentEntityId(serviceComponent string, service string) (string, error) {
	ngsiIdPattern := `(?i)^urn-ngsi-ld-(service)-([a-f0-9]+)-(component)-([a-zA-Z0-9-]+)$`
	reg, err := regexp.Compile(ngsiIdPattern)
	if err != nil {
		// log.Error(err, "Error compiling regex")
		return serviceComponent, err
	}
	if reg.MatchString(serviceComponent) {
		matches := reg.FindStringSubmatch(serviceComponent)
		fmt.Println(matches)
		serviceComponent = fmt.Sprintf(
			"urn:ngsi-ld:Service:%s:Component:%s",
			matches[2], // Service ID
			matches[4], // SC Name
		)
	} else {
		ngsiIdPattern := `(?i)^aeros-service-([a-f0-9]+)-component-([a-zA-Z0-9-]+)$`
		reg, err = regexp.Compile(ngsiIdPattern)
		if err != nil {
			return serviceComponent, err
		}
		if reg.MatchString(serviceComponent) {
			matches := reg.FindStringSubmatch(serviceComponent)
			serviceComponent = fmt.Sprintf(
				"urn:ngsi-ld:Service:%s:Component:%s",
				matches[1], // Service ID
				matches[2], // SC Name
			)
		} else {
			serviceComponent = contextbroker.BuildNgsiLdServiceComponentEntityId(service, serviceComponent)
		}
	}

	return serviceComponent, nil
}

func Capitalize(word string) string {
	if len(word) == 0 {
		return word
	}
	return string(word[0]-32) + word[1:]
}

func isValidServiceName(name string) bool {
	if len(name) > 63 {
		return false
	}
	serviceNameRegex := regexp.MustCompile(`^[a-z]([-a-z0-9]*[a-z0-9])?$`)
	return serviceNameRegex.MatchString(name)
}
