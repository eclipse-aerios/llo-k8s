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

	llov1alpha1 "github.com/eclipse-aerios/llo-k8s/api/v1alpha1"
	contextbroker "github.com/eclipse-aerios/llo-k8s/pkg/context-broker"
	iotatangle "github.com/eclipse-aerios/llo-k8s/pkg/iota"
	"github.com/eclipse-aerios/llo-k8s/pkg/notifications"
	"github.com/go-logr/logr"
)

// TODO use enum
const (
	EventDeleted  = "deleted"
	EventDeployed = "deployed"
	EventFailed   = "failed"
	EventUpdated  = "updated"
)

// Send Portal and IOTA notifications using predefined messages
func (r *ServiceComponentK8sReconciler) SendNotifications(serviceComponent *llov1alpha1.ServiceComponentK8s, event string, log logr.Logger) (err error) {
	// Publish message in IOTA tangle
	if r.Config.Iota.Enabled {
		iotaEvent := getIotaEvent(event)
		tangleMessage := iotatangle.NewTangleMessage(iotaEvent, r.Config.LloId, serviceComponent.Name)
		err = r.IotaClient.PublishMessageInTangle(tangleMessage)
		if err != nil {
			log.Error(err, "Failed to publish message in the IOTA tangle")
		} else {
			log.Info("Message successfully published in the IOTA tangle")
		}
	}
	// Portal notification
	if r.Config.PortalNotifications.Enabled {
		ie := contextbroker.GetNgsiLdEntityIdValue("InfrastructureElement", serviceComponent.Spec.SelectedIE.Id)
		description := getNotificationsMessage(event, serviceComponent.Name, ie)
		notificationMessage := notifications.NewNotification(r.Config.Domain, description, notifications.SeverityHigh)
		err = r.NotificationsClient.SendNotification(notificationMessage)
		if err != nil {
			log.Error(err, "Failed to send notification to the Management Portal")
		} else {
			log.Info("Notification successfully sent to the Management Portal")
		}
	}
	return
}

func getNotificationsMessage(event string, scName string, ie string) string {
	switch event {
	case EventDeployed:
		return fmt.Sprintf("Service component %s deployed in IE %s", scName, ie)
	case EventFailed:
		return fmt.Sprintf("Service component %s failed to deploy in IE %s", scName, ie)
	case EventDeleted:
		return fmt.Sprintf("Service component %s removed in IE %s", scName, ie)
	case EventUpdated:
		return fmt.Sprintf("Service component %s updated in IE %s", scName, ie)
	default:
		return fmt.Sprintf("Undefined event for Service component %s in IE %s", scName, ie)
	}
}

func getIotaEvent(event string) string {
	switch event {
	case EventDeployed:
		return iotatangle.EventDeployed
	case EventFailed:
		return iotatangle.EventFailed
	case EventDeleted:
		return iotatangle.EventDeleted
	case EventUpdated:
		return iotatangle.EventUpdated
	default:
		return ""
	}
}
