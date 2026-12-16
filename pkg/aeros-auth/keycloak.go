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

import "time"

const KeycloakRealmPath = "/realms/"
const KeycloakTokenPath = "/protocol/openid-connect/token"
const KeycloakTokenValidationPath = "/protocol/openid-connect/userinfo"

type KeycloakConfig struct {
	Realm             string
	Url               string
	OAuthClientId     string
	OAuthClientSecret string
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

func createInitialKeycloakToken() *KeycloakAccessToken {
	return &KeycloakAccessToken{
		AccessToken: "",
		ExpiresAt:   time.Now().Add(-1 * time.Minute), // Token is expired
	}
}

func (token *KeycloakAccessToken) IsTokenExpired() bool {
	return time.Now().After(token.ExpiresAt)
}
