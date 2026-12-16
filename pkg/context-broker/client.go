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
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"

	"github.com/eclipse-aerios/llo-k8s/pkg/config"
	"sigs.k8s.io/controller-runtime/pkg/log"
)

const AttrsPath = "/attrs"
const EntitiesPath = "/ngsi-ld/v1/entities"
const ServiceComponentStatusAttr = "serviceComponentStatus"
const VersionPath = "/version"

type ContextBroker struct {
	Config         *config.ContextBrokerConfig
	AuthHttpClient *http.Client
}

func (c *ContextBroker) GetLocalDomainEntity(ctx context.Context, format string, attrs string, options string) (domain *DomainSimplified, err error) {
	log := log.FromContext(ctx)

	queryParams := url.Values{}
	queryParams.Add("type", "Domain")
	queryParams.Add("local", "true")
	queryParams.Add("format", format)
	if attrs != "" {
		queryParams.Add("attrs", attrs)
	}
	if options != "" {
		queryParams.Add("options", options)
	}

	// log.Info("Retrieving the local Domain entity...")
	fullURL := fmt.Sprintf("%s%s?%s", c.Config.Url, EntitiesPath, queryParams.Encode())
	res, err := http.Get(fullURL)
	if err != nil {
		log.Error(err, "Error retrieving local Domain entity")
		return
	}
	defer res.Body.Close()

	if res.StatusCode == http.StatusNotFound {
		return domain, errors.New("local domain entity not found")
	} else if res.StatusCode >= 400 {
		return domain, errors.New(strconv.Itoa(res.StatusCode) + ": error retrieving local Domain entity")
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		log.Error(err, "Error reading response body")
		return
	}
	domains := &[]DomainSimplified{}
	_ = json.Unmarshal(body, &domains)
	d := *domains

	return &d[0], err
}

// TODO if external library, input orchestration type (Kubernetes in this case) as parameter
func (c *ContextBroker) CreateLloEntity(domainName string) error {
	log := log.FromContext(context.Background())
	lloId := BuildNgsiLdEntityId("LowLevelOrchestrator", domainName+":Kubernetes")
	llo := &Llo{
		Id:                lloId,
		Type:              "LowLevelOrchestrator",
		Domain:            *NewRelationship(BuildNgsiLdEntityId("Domain", domainName)),
		OrchestrationType: *NewRelationship(BuildNgsiLdEntityId("OrchestrationType", "Kubernetes")),
	}

	bodyJson, err := json.Marshal(llo)
	if err != nil {
		log.Error(err, "Failed to encode the LLO entity in JSON")
		return err
	}

	fullURL := fmt.Sprintf("%s%s", c.Config.Url, EntitiesPath)
	res, err := http.Post(fullURL, "application/json", bytes.NewBuffer(bodyJson))
	if err != nil {
		log.Error(err, "Could not make POST request to the Orion-LD API")
		return err
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusConflict {
		return errors.New(strconv.Itoa(res.StatusCode) + ": the LLO entity is already present in the context broker")
	} else if res.StatusCode != http.StatusCreated {
		return errors.New(strconv.Itoa(res.StatusCode) + " :failed to create LLO entity")
	}
	return nil
}

// TODO if external library, input orchestration type (Kubernetes in this case) as parameter
func (c *ContextBroker) ExistsLloEntity(ctx context.Context, format string, attrs string, options string) (exists bool, err error) {
	log := log.FromContext(ctx)

	queryParams := url.Values{}
	queryParams.Add("type", "LowLevelOrchestrator")
	queryParams.Add("local", "true")
	queryParams.Add("q", "orchestrationType==\"urn:ngsi-ld:OrchestrationType:Kubernetes\"")
	queryParams.Add("format", format)
	// queryParams.Add("onlyIds", strconv.FormatBool(true))
	queryParams.Add("pick", "id")

	fullURL := fmt.Sprintf("%s%s?%s", c.Config.Url, EntitiesPath, queryParams.Encode())
	res, err := http.Get(fullURL)
	if err != nil {
		log.Error(err, "Error retrieving LLO entity")
		return
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		log.Error(err, "Error reading response body")
		return
	}
	// lloIds := &[]string{}
	lloIds := &[]LloSimplified{}
	err = json.Unmarshal(body, &lloIds)
	if err != nil {
		return
	}

	if len(*lloIds) == 0 {
		return false, nil
	} else if res.StatusCode >= 400 {
		return false, errors.New(strconv.Itoa(res.StatusCode) + ": error retrieving LLO entity")
	} else {
		return true, nil
	}
}

func (c *ContextBroker) IsHealthy() (bool, error) {
	log := log.FromContext(context.Background())
	if c.Config.HealthcheckMode == "endpoint" {
		log.Info("Performing an HTTP GET request to the /version endpoint...")
		fullURL := fmt.Sprintf("%s%s", c.Config.Url, VersionPath)
		res, err := http.Get(fullURL)
		if err != nil {
			log.Info("Error reaching the version endpoint")
			return false, err
		}
		defer res.Body.Close()
		if res.StatusCode != http.StatusOK {
			return false, errors.New(strconv.Itoa(res.StatusCode) + ": error reaching the version endpoint")
		}
		return true, nil
	} else {
		log.Info("Orion healthcheck in TCP socket mode")
		// Connect to the server
		conn, err := net.Dial("tcp", c.Config.HealthUrl)
		if err != nil {
			if conn != nil {
				// Close the connection
				conn.Close()
			}
			return false, err
		}
		// Close the connection
		conn.Close()
		return true, nil
	}

}

func (c *ContextBroker) UpdateComponentStatus(ctx context.Context, scId string, status string) (err error) {
	log := log.FromContext(ctx)

	queryParams := url.Values{}
	queryParams.Add("type", "ServiceComponent")

	log.Info("Sending the update request to the Context Broker")
	body := CreateStatusUpdateBody(status)
	bodyJSON, err := json.Marshal(body)
	if err != nil {
		log.Error(err, "Failed to create request body")
		return
	}

	fullURL := fmt.Sprintf("%s%s/%s", c.Config.Url, EntitiesPath, scId)
	req, err := http.NewRequest(http.MethodPatch, fullURL, bytes.NewBuffer(bodyJSON))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("aerOS", "true")
	if err != nil {
		log.Error(err, "HTTP client: could not create request")
		return
	}
	// Use access token for Context Broker federation
	res, err := c.AuthHttpClient.Do(req)
	if err != nil {
		return
	}
	defer res.Body.Close()

	if res.StatusCode == http.StatusNotFound {
		return errors.New("ServiceComponent entity not found")
	} else if res.StatusCode >= 400 {
		return errors.New(strconv.Itoa(res.StatusCode) + ": failed to update ServiceComponent status")
	} else {
		return nil
	}
}

func (c *ContextBroker) GetServiceComponentNetworkPorts(ctx context.Context, scId string) (ids []string, err error) {
	log := log.FromContext(ctx)

	queryParams := url.Values{}
	queryParams.Add("type", "ServiceComponent")
	queryParams.Add("format", "simplified")
	queryParams.Add("attrs", "networkPorts")

	fullURL := fmt.Sprintf("%s%s/%s?%s", c.Config.Url, EntitiesPath, scId, queryParams.Encode())
	req, err := http.NewRequest(http.MethodGet, fullURL, nil)
	req.Header.Set("aerOS", "true")
	if err != nil {
		log.Error(err, "HTTP client: could not create request")
		return
	}
	// Use access token for Context Broker federation
	res, err := c.AuthHttpClient.Do(req)
	if err != nil {
		return
	}
	defer res.Body.Close()

	if res.StatusCode >= 400 {
		return nil, errors.New(strconv.Itoa(res.StatusCode) + ": error retrieving ServiceComponent entity")
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		log.Error(err, "Error reading response body")
		return
	}
	scomponent := &ServiceComponentNetworkPortSimplified{}
	err = json.Unmarshal(body, &scomponent)
	if err != nil {
		return
	}
	if scomponent.NetworkPorts == nil {
		scomponent.NetworkPorts = []string{}
	}
	return scomponent.NetworkPorts, nil
}

func (c *ContextBroker) UpdateNetworkPort(ctx context.Context, portId string, port NetworkPort) (err error) {
	log := log.FromContext(ctx)

	queryParams := url.Values{}
	queryParams.Add("type", "NetworkPort")

	log.Info("Sending the update request to the Context Broker")
	bodyJSON, err := json.Marshal(port)
	if err != nil {
		log.Error(err, "Failed to create request body")
		return
	}

	fullURL := fmt.Sprintf("%s%s/%s?%s", c.Config.Url, EntitiesPath, portId, queryParams.Encode())
	req, err := http.NewRequest(http.MethodPatch, fullURL, bytes.NewBuffer(bodyJSON))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("aerOS", "true")
	if err != nil {
		log.Error(err, "HTTP client: could not create request")
		return
	}
	// Use access token for Context Broker federation
	res, err := c.AuthHttpClient.Do(req)
	if err != nil {
		return
	}
	defer res.Body.Close()

	if res.StatusCode == http.StatusNotFound {
		return errors.New("NetworkPort entity not found")
	} else if res.StatusCode >= 400 {
		return errors.New(strconv.Itoa(res.StatusCode) + ": failed to update NetworkPort")
	} else {
		return nil
	}
}
