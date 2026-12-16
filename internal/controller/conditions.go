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
	llov1alpha1 "github.com/eclipse-aerios/llo-k8s/api/v1alpha1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// ? create a condition for deployment and service
func (r *ServiceComponentK8sReconciler) CreateInitializedCondition(serviceComponent *llov1alpha1.ServiceComponentK8s) {
	meta.SetStatusCondition(&serviceComponent.Status.Conditions, metav1.Condition{
		Type:               "Initialized",
		Status:             metav1.ConditionTrue,
		Reason:             "CreationComplete",
		Message:            "Resource has been initialized successfully",
		LastTransitionTime: metav1.Now(),
	})
	serviceComponent.Status.ObservedGeneration = serviceComponent.Generation
	serviceComponent.Status.Status = "Running"
}

func (r *ServiceComponentK8sReconciler) CreateUpdatedCondition(serviceComponent *llov1alpha1.ServiceComponentK8s) {
	meta.RemoveStatusCondition(&serviceComponent.Status.Conditions, "Updated")
	meta.SetStatusCondition(&serviceComponent.Status.Conditions, metav1.Condition{
		Type:               "Updated",
		Status:             metav1.ConditionTrue,
		Reason:             "UpdateCompleted",
		Message:            "Resource has been updated successfully",
		LastTransitionTime: metav1.Now(),
	})
	serviceComponent.Status.ObservedGeneration = serviceComponent.Generation
	serviceComponent.Status.Status = "Running"
}

func (r *ServiceComponentK8sReconciler) CreateNetworkingConfigurationCondition(serviceComponent *llov1alpha1.ServiceComponentK8s) {
	meta.RemoveStatusCondition(&serviceComponent.Status.Conditions, "NetworkingConfigured")
	meta.SetStatusCondition(&serviceComponent.Status.Conditions, metav1.Condition{
		Type:               "NetworkingConfigured",
		Status:             metav1.ConditionTrue,
		Reason:             "ConfigurationComplete",
		Message:            "Joined to the aerOS network overlay successfully",
		LastTransitionTime: metav1.Now(),
	})
}

func (r *ServiceComponentK8sReconciler) CreateContextBrokerCondition(serviceComponent *llov1alpha1.ServiceComponentK8s) {
	meta.SetStatusCondition(&serviceComponent.Status.Conditions, metav1.Condition{
		Type:               "ContextBrokerStatus",
		Status:             metav1.ConditionTrue,
		Reason:             "StatusUpdated",
		Message:            "Service Component status updated in the Context Broker",
		LastTransitionTime: metav1.Now(),
	})
}

func (r *ServiceComponentK8sReconciler) CreateContextBrokerFailedCondition(serviceComponent *llov1alpha1.ServiceComponentK8s) {
	meta.SetStatusCondition(&serviceComponent.Status.Conditions, metav1.Condition{
		Type:               "ContextBrokerStatus",
		Status:             metav1.ConditionFalse,
		Reason:             "StatusNotUpdated",
		Message:            "Service Component status not updated in the Context Broker",
		LastTransitionTime: metav1.Now(),
	})
}
