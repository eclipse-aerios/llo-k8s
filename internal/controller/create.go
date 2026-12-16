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
	"fmt"
	"time"

	llov1alpha1 "github.com/eclipse-aerios/llo-k8s/api/v1alpha1"
	contextbroker "github.com/eclipse-aerios/llo-k8s/pkg/context-broker"
	"github.com/eclipse-aerios/llo-k8s/pkg/resources"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/util/wait"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"
)

func (r *ServiceComponentK8sReconciler) HandleCreate(ctx context.Context, serviceComponent *llov1alpha1.ServiceComponentK8s) (ctrl.Result, error) {
	log := log.FromContext(ctx)
	var wgClientConfig *corev1.ConfigMap
	var registryCredentials *corev1.Secret

	log.Info("Handling the creation of a new Service Component (new ServiceComponentK8s) in namespace " + r.Config.Namespace)
	r.ShowServiceComponentLogs(serviceComponent, log)

	// Get Service name and set Service and ServiceComponent in the reconciler struct
	serviceName, _ := GetService(serviceComponent)
	scEntityId, _ := GetServiceComponentEntityId(serviceComponent.Name, serviceName)
	log.Info("Service Component entity ID: " + scEntityId)

	log.Info("Creating labels")
	labels := &resources.Labels{}
	customLabels := labels.CreateLabels(serviceComponent)

	// Check private registry
	registryCredentials, err := r.HandlePrivateRegistry(ctx, serviceComponent, scEntityId)
	if err != nil {
		return ctrl.Result{}, err
	}

	// Check if aerOS network overlay is required
	wgClientConfig, err = r.HandleNetworkOverlay(ctx, serviceComponent, customLabels, scEntityId)
	if err != nil {
		return ctrl.Result{}, err
	}

	// K8s Deployment creation
	err = r.HandleDeploymentCreation(ctx, serviceComponent, customLabels, scEntityId, registryCredentials, wgClientConfig)
	if err != nil {
		return ctrl.Result{}, err
	}
	log.Info("Deployment CREATED")

	// K8s Service Creation
	err = r.HandleServiceCreation(ctx, serviceComponent, customLabels, scEntityId)
	if err != nil {
		return ctrl.Result{}, err
	}
	log.Info("Service CREATED")

	// Update entity to running state
	err = r.CbClient.UpdateComponentStatus(ctx, scEntityId, contextbroker.RunningStatus)
	if err != nil {
		log.Error(err, "Failed to update status of the ServiceComponent entity in Orion-LD")
		r.CreateContextBrokerFailedCondition(serviceComponent)
	} else {
		log.Info("Status of the ServiceComponent entity updated in Orion-LD")
		r.CreateContextBrokerCondition(serviceComponent)
	}
	r.SendNotifications(serviceComponent, EventDeployed, log)

	// Update the Status of the ServiceComponentK8s
	// Update ObservedGeneration after successful creation
	log.Info("Appending initialized condition")
	r.CreateInitializedCondition(serviceComponent)
	err = r.Status().Update(ctx, serviceComponent)
	return ctrl.Result{}, err // if no errors, err is nil
}

func (r *ServiceComponentK8sReconciler) HandleDeploymentCreation(ctx context.Context, serviceComponent *llov1alpha1.ServiceComponentK8s, customLabels resources.CustomLabels, scEntityId string, registryCredentials *corev1.Secret, wgClientConfig *corev1.ConfigMap) (err error) {
	log := log.FromContext(ctx)
	deploymentManager := &resources.K8sDeployment{}
	deployment := deploymentManager.CreateWorkload(serviceComponent, &customLabels, wgClientConfig, registryCredentials)
	ctrl.SetControllerReference(serviceComponent, deployment, r.Scheme)

	err = r.Client.Create(ctx, deployment)
	// check if the deployment already exists, if there's an error in the service creation the reconcilation will be retriggered and it will fail since it has been already created
	if client.IgnoreAlreadyExists(err) != nil {
		log.Error(err, "Failed to create Deployment of Service component. Re-running reconcile.")
		r.CbClient.UpdateComponentStatus(ctx, scEntityId, contextbroker.FailedStatus)
		r.SendNotifications(serviceComponent, EventFailed, log)
		return
	}
	return
}

func (r *ServiceComponentK8sReconciler) HandleServiceCreation(ctx context.Context, serviceComponent *llov1alpha1.ServiceComponentK8s, customLabels resources.CustomLabels, scEntityId string) (err error) {
	log := log.FromContext(ctx)
	if len(serviceComponent.Spec.Ports) == 0 || serviceComponent.Spec.IsJob {
		log.Info("The Service Component does not expose network ports")
	} else if !isValidServiceName(serviceComponent.Name) {
		log.Info("The Service Component name is not a valid K8s service name, so skipping its creation...")
		// ? create condition
	} else {
		log.Info("Creating K8s Service manifest")
		serviceManager := &resources.K8sService{}
		service := serviceManager.CreateService(serviceComponent, &customLabels)
		ctrl.SetControllerReference(serviceComponent, service, r.Scheme)
		err = r.Client.Create(ctx, service)
		if client.IgnoreAlreadyExists(err) != nil {
			log.Error(err, "Failed to create K8s Service of Service component. Re-running reconcile.")
			// Update entity to failed state
			updateErr := r.CbClient.UpdateComponentStatus(ctx, scEntityId, contextbroker.FailedStatus)
			if updateErr != nil {
				log.Error(updateErr, "Failed to update status of the ServiceComponent entity in Orion-LD")
				// ?
				// r.CreateContextBrokerCondition(serviceComponent)
				// r.Status().Update(ctx, serviceComponent)
			}
			r.SendNotifications(serviceComponent, EventFailed, log)
			return
		}

		// Retrieve NodePort information if ExposePorts is true
		if serviceComponent.Spec.ExposePorts {
			externalPortsErr := r.retrieveAndProcessNodePorts(ctx, serviceComponent, scEntityId)
			if externalPortsErr != nil {
				log.Error(externalPortsErr, "Failed to retrieve NodePort information")
			}
		}
	}
	return
}

// retrieveAndProcessNodePorts retrieves the NodePort values of the K8s Service assigned by Kubernetes
// when ExposePorts is true
func (r *ServiceComponentK8sReconciler) retrieveAndProcessNodePorts(ctx context.Context, serviceComponent *llov1alpha1.ServiceComponentK8s, scEntityId string) error {
	log := log.FromContext(ctx)
	createdService := &corev1.Service{}
	serviceKey := client.ObjectKey{
		Name:      serviceComponent.Name,
		Namespace: r.Config.Namespace,
	}

	// Wait for the Service to be fully created and NodePorts to be assigned
	// Retry up to 10 times with 500ms intervals (total 5 seconds)
	err := wait.PollUntilContextTimeout(ctx, 500*time.Millisecond, 5*time.Second, true, func(ctx context.Context) (bool, error) {
		err := r.Client.Get(ctx, serviceKey, createdService)
		if err != nil {
			log.Info("Service not yet available, retrying...")
			return false, nil
		}

		// Check if NodePorts have been assigned
		if len(createdService.Spec.Ports) > 0 {
			allNodePortsAssigned := true
			for _, port := range createdService.Spec.Ports {
				if port.NodePort == 0 {
					allNodePortsAssigned = false
					break
				}
			}
			if allNodePortsAssigned {
				return true, nil
			}
			log.Info("NodePorts not yet assigned, retrying...")
		}
		return false, nil
	})

	if err != nil {
		return fmt.Errorf("failed to retrieve created service with NodePorts after retries: %w", err)
	}

	portsIds, err := r.CbClient.GetServiceComponentNetworkPorts(ctx, scEntityId)
	if err != nil {
		return fmt.Errorf("failed to retrieve network ports from Context Broker: %w", err)
	}

	if len(portsIds) != len(createdService.Spec.Ports) {
		return fmt.Errorf("number of ports in Service does not match the number of ports in Context Broker: %d vs %d",
			len(portsIds), len(createdService.Spec.Ports))
	}

	// Extract and log NodePort information
	for i, port := range createdService.Spec.Ports {
		if port.NodePort != 0 {
			log.Info(fmt.Sprintf("NodePort assigned for port %s: %d/%s -> %d",
				port.Name, port.Port, port.Protocol, port.NodePort))
			r.CbClient.UpdateNetworkPort(ctx, portsIds[i], contextbroker.NetworkPort{
				Number:         port.Port,
				ExternalNumber: port.NodePort,
				Protocol:       string(port.Protocol),
			})
		}
	}

	return nil
}

func (r *ServiceComponentK8sReconciler) HandlePrivateRegistry(ctx context.Context, serviceComponent *llov1alpha1.ServiceComponentK8s, scEntityId string) (registryCredentials *corev1.Secret, err error) {
	if (llov1alpha1.ImageRegistry{}) != serviceComponent.Spec.ImageRegistry {
		log := log.FromContext(ctx)
		log.Info("The image is from a private registry")
		containerRegistry := &resources.ContainerRegistry{}
		registryCredentials, _ = containerRegistry.CreateContainerRegistrySecret(serviceComponent)
		ctrl.SetControllerReference(serviceComponent, registryCredentials, r.Scheme)
		err = r.Client.Create(ctx, registryCredentials)
		if err != nil {
			log.Error(err, "Failed to create the secret with the container registry credentials. Re-running reconcile.")
			updateErr := r.CbClient.UpdateComponentStatus(ctx, scEntityId, contextbroker.FailedStatus)
			if updateErr != nil {
				log.Error(updateErr, "Failed to update status of the ServiceComponent entity in Orion-LD")
			}
			r.SendNotifications(serviceComponent, EventFailed, log)
			return
		}
	}
	return
}

func (r *ServiceComponentK8sReconciler) HandleNetworkOverlay(ctx context.Context, serviceComponent *llov1alpha1.ServiceComponentK8s, customLabels resources.CustomLabels, scEntityId string) (wgClientConfig *corev1.ConfigMap, err error) {
	if (llov1alpha1.NetworkOverlay{}) != serviceComponent.Spec.NetworkOverlay {
		log := log.FromContext(ctx)
		log.Info("The Service component requires connection to the aerOS overlay network")
		aerosNetworking := &resources.AerosNetworking{}
		// ConfigMap
		wgClientConfig = aerosNetworking.CreateClientConfig(serviceComponent.Name, &serviceComponent.Spec.NetworkOverlay, &customLabels)
		ctrl.SetControllerReference(serviceComponent, wgClientConfig, r.Scheme)
		err = r.Client.Create(ctx, wgClientConfig)
		if err != nil {
			log.Error(err, "Failed to create the ConfigMap with the Wireguard client config. Re-running reconcile.")
			// Update entity to failed state
			r.CbClient.UpdateComponentStatus(ctx, scEntityId, contextbroker.FailedStatus)
			r.SendNotifications(serviceComponent, EventFailed, log)
			return
		}
		r.CreateNetworkingConfigurationCondition(serviceComponent)
	}
	return
}
