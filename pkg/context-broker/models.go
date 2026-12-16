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

package contextbroker

import (
	"strings"
	"time"
)

const NgsiLdPrefix = "urn:ngsi-ld:"

const FailedStatus = "Failed"
const FinishedStatus = "Finished"
const RemovingStatus = "Removing"
const RunningStatus = "Running"
const StartingStatus = "Starting"
const UpdatingStatus = "Updating"

type AerosShimToken struct {
	Token string `json:"token"`
}

type DomainSimplified struct {
	Id           string   `json:"id"`
	Type         string   `json:"type"`
	Description  string   `json:"description,omitempty"`
	PublicUrl    string   `json:"publicUrl,omitempty"`
	Owner        []string `json:"owner,omitempty"`
	IsEntrypoint bool     `json:"isEntrypoint,omitempty"`
	DomainStatus string   `json:"domainStatus,omitempty"`
	FederatorUrl string   `json:"federatorUrl,omitempty"`
	PublicKey    string   `json:"publicKey"`
}

type Llo struct {
	Id                string       `json:"id"`
	Type              string       `json:"type"`
	Domain            Relationship `json:"domain"`
	OrchestrationType Relationship `json:"orchestrationType"`
}

type LloSimplified struct {
	Id                string `json:"id"`
	Type              string `json:"type"`
	Domain            string `json:"domain"`
	OrchestrationType string `json:"orchestrationType"`
}

type KeycloakAccessToken struct {
	AccessToken      string `json:"access_token"`
	ExpiresIn        int    `json:"expires_in,omitempty"`
	ExpiresAt        time.Time
	RefreshExpiresIn int    `json:"refresh_expires_in,omitempty"`
	TokenType        string `json:"token_type,omitempty"`
	NotBeforePolicy  int    `json:"not-before-policy,omitempty"`
	Scope            string `json:"scope,omitempty"`
}

type NetworkPort struct {
	Number         int32  `json:"portNumber,omitempty"`
	ExternalNumber int32  `json:"externalPortNumber,omitempty"`
	Protocol       string `json:"portProtocol,omitempty"`
}

type ServiceComponentNetworkPortSimplified struct {
	Id           string   `json:"id"`
	Type         string   `json:"type"`
	NetworkPorts []string `json:"networkPorts"`
}

type Property struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}

type Relationship struct {
	Type   string `json:"type"`
	Object string `json:"object"`
}

type MultipleRelationship struct {
	Type   string   `json:"type"`
	Object []string `json:"object"`
}

type UpdateServiceComponentStatus struct {
	ServiceComponentStatus *Relationship `json:"serviceComponentStatus"`
}

func BuildNgsiLdEntityId(entityType string, value string) string {
	return NgsiLdPrefix + entityType + ":" + value
}

func BuildNgsiLdServiceComponentEntityId(service string, serviceComponent string) string {
	return NgsiLdPrefix + "Service:" + service + ":Component:" + serviceComponent
}

func CreateStatusUpdateBody(status string) (body *UpdateServiceComponentStatus) {
	newStatusEntityId := BuildNgsiLdEntityId("ServiceComponentStatus", status)
	body = &UpdateServiceComponentStatus{
		ServiceComponentStatus: NewRelationship(newStatusEntityId),
	}
	return
}

func GetNgsiLdEntityIdValue(entityType string, value string) string {
	return strings.ReplaceAll(value, NgsiLdPrefix+entityType+":", "")
}

func NewRelationship(object string) *Relationship {
	return &Relationship{
		Type:   "Relationship",
		Object: object,
	}
}
