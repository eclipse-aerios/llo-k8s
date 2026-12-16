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

package aerosauth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"sigs.k8s.io/controller-runtime/pkg/log"
)

const (
	ModeKeycloak               string = "keycloak"
	ModeShim                   string = "shim"
	ServiceContextBroker       string = "ContextBroker"
	ServiceHlo                 string = "HLO"
	ServicePortalNotifications string = "PortalNotifications"
)

// type Mode string
// type Service string

type AuthSvc struct {
	AerosShim *AerosShim
	Keycloak  *KeycloakConfig
	Service   string
	Token     *KeycloakAccessToken
	TokenMode string
	// GetToken  func() (token string, err error)
}

func NewKeycloakAuthSvc(service string, keycloakConfig *KeycloakConfig) *AuthSvc {
	return &AuthSvc{
		Keycloak:  keycloakConfig,
		Service:   service,
		Token:     createInitialKeycloakToken(),
		TokenMode: ModeKeycloak,
	}
}

func NewShimAuthSvc(service string, aeriosShimUrl string) *AuthSvc {
	return &AuthSvc{
		AerosShim: &AerosShim{
			Url:  aeriosShimUrl,
			Path: getShimPath(service),
		},
		Token:     &KeycloakAccessToken{},
		Service:   service,
		TokenMode: ModeShim,
	}
}

func (s *AuthSvc) GetTokenFromShim() (token string, err error) {
	log := log.FromContext(context.Background())
	log.Info("Retrieving the token from the aeros-shim module...")
	fullURL := fmt.Sprintf("%s%s", s.AerosShim.Url, s.AerosShim.Path)
	res, err := http.Get(fullURL)
	if err != nil {
		log.Info("Error retrieving CB token")
		return
	}
	defer res.Body.Close()

	if res.StatusCode >= 400 {
		return "", errors.New(strconv.Itoa(res.StatusCode) + ": error retrieving the token from the aeros-shim")
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		log.Error(err, "Error reading response body")
		return
	}
	response := &AerosShimToken{}
	err = json.Unmarshal(body, &response)
	if err != nil {
		log.Info("Error unmarshalling response body")
		return
	}
	s.Token.AccessToken = response.Token

	return response.Token, err
}

func (s *AuthSvc) GetTokenFromKeycloak() (token string, err error) {
	log := log.FromContext(context.Background())
	if !s.Token.IsTokenExpired() {
		log.Info("The stored Keycloak token is still valid")
		return s.Token.AccessToken, nil
	}

	log.Info("Retrieving the token from Keycloak...")
	fullURL := fmt.Sprintf("%s%s%s%s", s.Keycloak.Url, KeycloakRealmPath, s.Keycloak.Realm, KeycloakTokenPath)
	payload := strings.NewReader("client_id=" + s.Keycloak.OAuthClientId + "&client_secret=" + s.Keycloak.OAuthClientSecret + "&grant_type=client_credentials")
	req, err := http.NewRequest(http.MethodPost, fullURL, payload)
	if err != nil {
		log.Info("HTTP client: could not create request")
		return
	}
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Info("Error retrieving the CB token")
		return
	}
	defer res.Body.Close()

	if res.StatusCode == http.StatusUnauthorized {
		return "", errors.New(strconv.Itoa(res.StatusCode) + ": unauthorized, the Keycloak credentials are not valid")
	} else if res.StatusCode >= http.StatusBadRequest {
		return "", errors.New(strconv.Itoa(res.StatusCode) + ": not possible to retrieve the token from Keycloak")
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		log.Error(err, "Error reading response body")
		return
	}
	response := &KeycloakAccessToken{}
	err = json.Unmarshal(body, &response)
	if err != nil {
		log.Info("Error unmarshalling response body")
		return
	}
	response.ExpiresAt = time.Now().Add(time.Duration(response.ExpiresIn) * time.Second)
	s.Token = response

	return response.AccessToken, err
}

func (s *AuthSvc) CheckTokenValidityInKeycloak(token string) (validToken bool, err error) {
	log := log.FromContext(context.Background())
	log.Info("Validating the token in Keycloak...")
	fullURL := fmt.Sprintf("%s%s%s%s", s.Keycloak.Url, KeycloakRealmPath, s.Keycloak.Realm, KeycloakTokenValidationPath)

	req, err := http.NewRequest(http.MethodGet, fullURL, nil)
	if err != nil {
		log.Info("HTTP client: could not create request")
		return
	}
	req.Header.Set("Authorization", "Bearer "+token)

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Info("Error validating the token")
		return
	}
	defer res.Body.Close()

	if res.StatusCode == http.StatusUnauthorized {
		return false, errors.New(strconv.Itoa(res.StatusCode) + ": unauthorized, the token is not valid")
	} else {
		return true, nil
	}
}

func (s *AuthSvc) GetAuthToken() (token string, err error) {
	if s.TokenMode == ModeShim {
		token, err = s.GetTokenFromShim()
	} else if s.TokenMode == ModeKeycloak {
		token, err = s.GetTokenFromKeycloak()
	} else {
		return "", errors.New("the Authentication token retrieval mode has not been configured")
	}
	return
}
