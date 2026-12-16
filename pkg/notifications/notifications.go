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

package notifications

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/eclipse-aerios/llo-k8s/pkg/config"
	"sigs.k8s.io/controller-runtime/pkg/log"
)

const (
	SeverityCritical      string = "critical"
	SeverityHigh          string = "high"
	SeverityInformational string = "informational"
	SeverityLow           string = "low"
	SeverityMedium        string = "medium"
)

type NotificationClient struct {
	AuthHttpClient *http.Client
	Config         *config.PortalNotificationsConfig
}

type Notification struct {
	AlertSource string `json:"alertSource"`
	Category    string `json:"category"`
	Description string `json:"description,omitempty"`
	Severity    string `json:"severity"`
}

func NewNotification(alertSource string, description string, severity string) *Notification {
	return &Notification{
		AlertSource: alertSource,
		Category:    "LLO-K8s",
		Description: description,
		Severity:    severity,
	}
}

func (n *NotificationClient) SendNotification(notification *Notification) error {
	log := log.FromContext(context.Background())
	log.Info("Sending a notification to the Management Portal")

	bodyJson, err := json.Marshal(notification)
	if err != nil {
		log.Error(err, "Failed to encode the LLO entity in JSON")
		return err
	}

	fullURL := n.Config.ApiUrl
	req, err := http.NewRequest(http.MethodPost, fullURL, bytes.NewBuffer(bodyJson))
	if err != nil {
		log.Error(err, "HTTP client: could not create request")
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := n.AuthHttpClient.Do(req)
	if err != nil {
		log.Error(err, "Could not make POST request to the Notifications API")
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusCreated {
		return errors.New(strconv.Itoa(res.StatusCode) + " :failed to create notification")
	}
	return nil
}
