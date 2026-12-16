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
	"context"

	llov1alpha1 "github.com/eclipse-aerios/llo-k8s/api/v1alpha1"
	contextbroker "github.com/eclipse-aerios/llo-k8s/pkg/context-broker"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/log"
)

func (r *ServiceComponentK8sReconciler) HandleDelete(ctx context.Context, serviceComponent *llov1alpha1.ServiceComponentK8s) (ctrl.Result, error) {
	log := log.FromContext(ctx)
	log.Info("Handling the deletion of an existing Service Component (existing ServiceComponentK8s) in namespace " + r.Config.Namespace)

	serviceName, _ := GetService(serviceComponent)
	scEntityId, _ := GetServiceComponentEntityId(serviceComponent.Name, serviceName)
	log.Info("Service Component entity ID: " + scEntityId)
	// Update entity with Finished status
	updateErr := r.CbClient.UpdateComponentStatus(ctx, scEntityId, contextbroker.FinishedStatus)
	if updateErr != nil {
		log.Error(updateErr, "Failed to update status of the ServiceComponent entity in Orion-LD")
	} else {
		log.Info("Status of the ServiceComponent entity updated in Orion-LD")
	}
	r.SendNotifications(serviceComponent, EventDeleted, log)

	// Remove the finalizer
	controllerutil.RemoveFinalizer(serviceComponent, "llo.aeros-project.eu/finalizer")
	err := r.Update(ctx, serviceComponent)
	return ctrl.Result{}, err
}
