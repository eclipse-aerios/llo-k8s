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
	"github.com/eclipse-aerios/llo-k8s/pkg/resources"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"
)

const namespace = "default"

func (r *ServiceComponentK8sReconciler) HandleUpdate(ctx context.Context, serviceComponent *llov1alpha1.ServiceComponentK8s) (ctrl.Result, error) {
	log := log.FromContext(ctx)
	var wgClientConfig *corev1.ConfigMap
	var registryCredentials *corev1.Secret

	log.Info("Handling the update of an existing Service Component (existing ServiceComponentK8s) in namespace " + r.Config.Namespace)
	r.ShowServiceComponentLogs(serviceComponent, log)

	if serviceComponent.Spec.IsJob {
		log.Info("The Service Component is a Job, the update isn't currently supported...")
		return ctrl.Result{}, nil
	}

	// Get Service name and set Service and ServiceComponent in the reconciler struct
	serviceName, _ := GetService(serviceComponent)
	scEntityId, _ := GetServiceComponentEntityId(serviceComponent.Name, serviceName)
	log.Info("Service Component entity ID: " + scEntityId)

	// ? Updating status or better in HLO? keep until HLO handles SC updates
	err := r.CbClient.UpdateComponentStatus(ctx, scEntityId, contextbroker.UpdatingStatus)
	if err != nil {
		log.Error(err, "Failed to update status of the ServiceComponent entity in Orion-LD")
	}

	log.Info("Creating labels")
	labels := &resources.Labels{}
	customLabels := labels.CreateLabels(serviceComponent)

	// Check private registry
	registryCredentials, err = r.HandlePrivateRegistryInUpdate(ctx, serviceComponent, scEntityId)
	if err != nil {
		return ctrl.Result{}, err
	}

	// Check if aerOS network overlay is required
	wgClientConfig, err = r.HandleNetworkOverlayInUpdate(ctx, serviceComponent, customLabels, scEntityId)
	if err != nil {
		return ctrl.Result{}, err
	}

	// K8s Deployment update
	err = r.HandleDeploymentUpdate(ctx, serviceComponent, customLabels, scEntityId, registryCredentials, wgClientConfig)
	if err != nil {
		return ctrl.Result{}, err
	}
	log.Info("Deployment UPDATED")

	// K8s Service handling
	err = r.HandleServiceUpdate(ctx, serviceComponent, customLabels, scEntityId)
	if err != nil {
		return ctrl.Result{}, err
	}
	log.Info("Service UPDATED")

	// Update entity to running state
	err = r.CbClient.UpdateComponentStatus(ctx, scEntityId, contextbroker.RunningStatus)
	if err != nil {
		log.Error(err, "Failed to update status of the ServiceComponent entity in Orion-LD")
		r.CreateContextBrokerFailedCondition(serviceComponent)
	} else {
		log.Info("Status of the ServiceComponent entity updated in Orion-LD")
		r.CreateContextBrokerCondition(serviceComponent)
	}
	r.SendNotifications(serviceComponent, EventUpdated, log)

	// Update the Status of the ServiceComponentK8s
	// Update ObservedGeneration after successful update
	log.Info("Appending updated condition")
	r.CreateUpdatedCondition(serviceComponent)
	err = r.Status().Update(ctx, serviceComponent) // Update the status subresource
	return ctrl.Result{}, err                      // if no errors, err is nil
}

func (r *ServiceComponentK8sReconciler) HandleDeploymentUpdate(ctx context.Context, serviceComponent *llov1alpha1.ServiceComponentK8s, customLabels resources.CustomLabels, scEntityId string, registryCredentials *corev1.Secret, wgClientConfig *corev1.ConfigMap) (err error) {
	log := log.FromContext(ctx)
	deploymentManager := &resources.K8sDeployment{}
	deployment := deploymentManager.CreateWorkload(serviceComponent, &customLabels, wgClientConfig, registryCredentials)
	ctrl.SetControllerReference(serviceComponent, deployment, r.Scheme)
	err = r.Client.Update(ctx, deployment)
	if err != nil {
		log.Error(err, "Failed to update Deployment of Service component. Re-running reconcile.")
		r.CbClient.UpdateComponentStatus(ctx, scEntityId, contextbroker.FailedStatus)
		r.SendNotifications(serviceComponent, EventFailed, log)
		return
	}
	return
}

func (r *ServiceComponentK8sReconciler) HandleServiceUpdate(ctx context.Context, serviceComponent *llov1alpha1.ServiceComponentK8s, customLabels resources.CustomLabels, scEntityId string) (err error) {
	log := log.FromContext(ctx)
	serviceManager := &resources.K8sService{}

	if len(serviceComponent.Spec.Ports) == 0 || serviceComponent.Spec.IsJob {
		log.Info("The Service Component does not expose network ports")
		service := serviceManager.CreateServiceMeta(serviceComponent, &customLabels)
		err = r.Delete(ctx, service)
		if client.IgnoreNotFound(err) != nil {
			log.Error(err, "Failed to delete Service of Service component. Re-running reconcile.")
			return
		}
		log.Info("The Service Component does not expose network ports")
	} else if !isValidServiceName(serviceComponent.Name) {
		log.Info("The Service Component name is not a valid K8s service name, so skipping its creation...")
		// ? create condition
	} else {
		err = r.Get(ctx, client.ObjectKey{Name: serviceComponent.Name, Namespace: namespace}, &corev1.Service{})
		if err != nil {
			if errors.IsNotFound(err) {
				// Create Service
				log.Info("Creating K8s service...")
				service := serviceManager.CreateService(serviceComponent, &customLabels)
				ctrl.SetControllerReference(serviceComponent, service, r.Scheme)
				err = r.Client.Create(ctx, service)
				if err != nil {
					log.Error(err, "Failed to create Service of Service component. Re-running reconcile.")
					r.CbClient.UpdateComponentStatus(ctx, scEntityId, contextbroker.FailedStatus)
					r.SendNotifications(serviceComponent, EventFailed, log)
					return
				}
			} else {
				log.Error(err, "Failed to get Service of Service component. Re-running reconcile.")
				r.CbClient.UpdateComponentStatus(ctx, scEntityId, contextbroker.FailedStatus)
				r.SendNotifications(serviceComponent, EventFailed, log)
				return
			}
		} else {
			// Update Service
			log.Info("Updating K8s service...")
			service := serviceManager.CreateService(serviceComponent, &customLabels)
			ctrl.SetControllerReference(serviceComponent, service, r.Scheme)
			err = r.Client.Update(ctx, service)
			if err != nil {
				log.Error(err, "Failed to update Service of Service component. Re-running reconcile.")
				r.CbClient.UpdateComponentStatus(ctx, scEntityId, contextbroker.FailedStatus)
				r.SendNotifications(serviceComponent, EventFailed, log)
				return
			}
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

func (r *ServiceComponentK8sReconciler) HandlePrivateRegistryInUpdate(ctx context.Context, serviceComponent *llov1alpha1.ServiceComponentK8s, scEntityId string) (registryCredentials *corev1.Secret, err error) {
	if (llov1alpha1.ImageRegistry{}) != serviceComponent.Spec.ImageRegistry {
		log := log.FromContext(ctx)
		log.Info("The image is from a private registry")
		containerRegistry := &resources.ContainerRegistry{}
		registryCredentials, _ = containerRegistry.CreateContainerRegistrySecret(serviceComponent)

		err = r.Get(ctx, client.ObjectKey{Name: serviceComponent.Name + "-registry", Namespace: namespace}, &corev1.Secret{})
		if err != nil {
			if errors.IsNotFound(err) {
				// Create Secret
				log.Info("Creating K8s secret...")
				// FIXME
				ctrl.SetControllerReference(serviceComponent, registryCredentials, r.Scheme)
				err = r.Client.Create(ctx, registryCredentials)
				if err != nil {
					log.Error(err, "Failed to create the secret with the container registry credentials. Re-running reconcile.")
					// Update entity to failed state
					r.CbClient.UpdateComponentStatus(ctx, scEntityId, contextbroker.FailedStatus)
					r.SendNotifications(serviceComponent, EventFailed, log)
					return
				}
			} else {
				log.Error(err, "Failed to get secret with the container registry credentials. Re-running reconcile.")
				r.CbClient.UpdateComponentStatus(ctx, scEntityId, contextbroker.FailedStatus)
				r.SendNotifications(serviceComponent, EventFailed, log)
				return
			}
		} else {
			log.Info("The K8s secret is already present in the cluster...")
			ctrl.SetControllerReference(serviceComponent, registryCredentials, r.Scheme)
			err = r.Client.Update(ctx, registryCredentials)
			if err != nil {
				log.Error(err, "Failed to update the secret with the container registry credentials. Re-running reconcile.")
				r.CbClient.UpdateComponentStatus(ctx, scEntityId, contextbroker.FailedStatus)
				r.SendNotifications(serviceComponent, EventFailed, log)
				return
			}
		}
	}
	return
}

func (r *ServiceComponentK8sReconciler) HandleNetworkOverlayInUpdate(ctx context.Context, serviceComponent *llov1alpha1.ServiceComponentK8s, customLabels resources.CustomLabels, scEntityId string) (wgClientConfig *corev1.ConfigMap, err error) {
	if (llov1alpha1.NetworkOverlay{}) != serviceComponent.Spec.NetworkOverlay {
		log := log.FromContext(ctx)
		log.Info("The Service component requires connection to the aerOS overlay network")
		aerosNetworking := &resources.AerosNetworking{}
		wgClientConfig = aerosNetworking.CreateClientConfig(serviceComponent.Name, &serviceComponent.Spec.NetworkOverlay, &customLabels)

		err = r.Get(ctx, client.ObjectKey{Name: serviceComponent.Name + "-wg-config", Namespace: namespace}, &corev1.ConfigMap{})
		if err != nil {
			if errors.IsNotFound(err) {
				log.Info("Creating K8s ConfigMap...")
				ctrl.SetControllerReference(serviceComponent, wgClientConfig, r.Scheme)
				err = r.Client.Create(ctx, wgClientConfig)
				if err != nil {
					log.Error(err, "Failed to create the ConfigMap with the Wireguard client config. Re-running reconcile.")
					r.CbClient.UpdateComponentStatus(ctx, scEntityId, contextbroker.FailedStatus)
					r.SendNotifications(serviceComponent, EventFailed, log)
					return
				}
			} else {
				log.Error(err, "Failed to get ConfigMap with the Wireguard client config. Re-running reconcile.")
				r.CbClient.UpdateComponentStatus(ctx, scEntityId, contextbroker.FailedStatus)
				r.SendNotifications(serviceComponent, EventFailed, log)
				return
			}
		} else {
			log.Info("The K8s ConfigMap is already present in the cluster...")
			ctrl.SetControllerReference(serviceComponent, wgClientConfig, r.Scheme)
			err = r.Client.Update(ctx, wgClientConfig)
			if err != nil {
				log.Error(err, "Failed to update the ConfigMap with the Wireguard client config. Re-running reconcile.")
				r.CbClient.UpdateComponentStatus(ctx, scEntityId, contextbroker.FailedStatus)
				r.SendNotifications(serviceComponent, EventFailed, log)
				return
			}
		}
		// TODO delete condition or set to false if no networking?
		r.CreateNetworkingConfigurationCondition(serviceComponent)
	}
	return
}
