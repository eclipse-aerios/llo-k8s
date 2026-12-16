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

package iotatangle

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"github.com/eclipse-aerios/llo-k8s/pkg/config"
	"sigs.k8s.io/controller-runtime/pkg/log"
)

const messagesPath = "/upload"

// TODO use enum
const (
	EventDeployed = "Service component deployed"
	EventDeleted  = "Service component deleted"
	EventFailed   = "Service component failed"
	EventUpdated  = "Service component updated"
)

type IotaClient struct {
	Config *config.IotaConfig
}

type ApiMessage struct {
	Message Message `json:"message"`
	Tag     string  `json:"tag"`
}

type Message struct {
	Event              string `json:"event"`
	LloId              string `json:"lloId"`
	ServiceComponentId string `json:"serviceComponentId"`
}

func NewTangleMessage(event string, lloId string, serviceComponentId string) *ApiMessage {
	return &ApiMessage{
		Message: Message{
			Event:              event,
			LloId:              lloId,
			ServiceComponentId: serviceComponentId,
		},
		Tag: "LLO-K8s",
	}
}

func (i *IotaClient) PublishMessageInTangle(message *ApiMessage) error {
	log := log.FromContext(context.Background())
	log.Info("Publishing message in the IOTA tangle")

	queryParams := url.Values{}
	queryParams.Add("node", "iota-hornet")

	bodyJson, err := json.Marshal(message)
	if err != nil {
		log.Error(err, "Failed to encode the IOTA message in JSON")
		return err
	}

	fullURL := fmt.Sprintf("%s%s?%s", i.Config.ApiUrl, messagesPath, queryParams.Encode())
	res, err := http.Post(fullURL, "application/json", bytes.NewBuffer(bodyJson))
	if err != nil {
		log.Error(err, "Error publishing message in IOTA tangle")
		return err
	}
	defer res.Body.Close()

	if res.StatusCode >= 400 {
		return errors.New(strconv.Itoa(res.StatusCode) + ": publishing message in IOTA tangle")
	}
	return nil
}
