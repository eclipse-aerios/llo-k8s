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

const ShimTokenPath = "/token/"

type AerosShim struct {
	Url  string
	Path string
}

type AerosShimToken struct {
	Token string `json:"token"`
}

func getShimPath(service string) string {
	switch service {
	case "ContextBroker":
		return ShimTokenPath + "cb"
	case "hlo":
		return ShimTokenPath + "hlo"
	// FIXME
	case ServicePortalNotifications:
		return ShimTokenPath + "cb"
	case "portal":
		return ShimTokenPath + "cb"
	default:
		return ShimTokenPath
	}
}
