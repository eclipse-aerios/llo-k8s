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

import "net/http"

type AuthInterceptor struct {
	core    http.RoundTripper
	authSvc *AuthSvc
}

func NewAuthHttpClient(authSvc *AuthSvc) *http.Client {
	return &http.Client{
		Transport: &AuthInterceptor{
			core:    http.DefaultTransport,
			authSvc: authSvc,
		},
	}
}

func (i *AuthInterceptor) RoundTrip(req *http.Request) (*http.Response, error) {

	// Modify before the request is sent
	accessToken, err := i.authSvc.GetAuthToken()
	if err != nil {
		return nil, err
	}
	// Set the Authorization header with the valid token
	req.Header.Set("Authorization", "Bearer "+accessToken)

	// Send the request using the DefaultTransport
	return i.core.RoundTrip(req)
}
