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

package config

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"

	aerosauth "github.com/eclipse-aerios/llo-k8s/pkg/aeros-auth"
	"github.com/joho/godotenv"
	"sigs.k8s.io/controller-runtime/pkg/log"
)

type Config struct {
	AeriosShimUrl            string
	ContextBroker            *ContextBrokerConfig
	Domain                   string
	Iota                     *IotaConfig
	Keycloak                 *KeycloakConfig
	LloId                    string
	Mode                     string
	PortalNotifications      *PortalNotificationsConfig
	Namespace                string
	TlsCertificatevalidation bool
}

type ContextBrokerConfig struct {
	HealthUrl         string
	HealthcheckMode   string
	OAuthClientId     string
	OAuthClientSecret string
	TokenMode         string
	Url               string
}

type IotaConfig struct {
	Enabled bool
	ApiUrl  string
}

type KeycloakConfig struct {
	Realm string
	Url   string
}

type PortalNotificationsConfig struct {
	ApiUrl            string
	Enabled           bool
	OAuthClientId     string
	OAuthClientSecret string
	TokenMode         string
}

// TODO custom error type and improve validation
// type ConfigError struct {
// 	Type      string
// 	Message   string
// 	Parameter string
// }

func init() {
	log := log.FromContext(context.Background())
	log.Info("Global configuration pkg init function")

	// os.Setenv("APP_ENV", "production")
	appEnv, isAppEnvPresent := os.LookupEnv("APP_ENV")
	if !isAppEnvPresent || appEnv != "production" {
		log.Info("Loading environment variables from .env file")
		err := godotenv.Load(".env")
		if err != nil {
			log.Error(err, "Error loading .env file")
			os.Exit(1)
		}
	}
	log.Info("Application environment mode: " + appEnv)
}

func (c *Config) String() (configString string) {
	configString = "-> Global LLO Operator K8s configuration:\n" //+
	// "   -> AuthTokenMode: %s\n", c.AuthTokenMode)
	if c.ContextBroker.TokenMode == aerosauth.ModeShim || c.PortalNotifications.TokenMode == aerosauth.ModeShim {
		configString += fmt.Sprintf("   -> Shim URL: %s\n", c.AeriosShimUrl)
	}
	if c.ContextBroker.TokenMode == aerosauth.ModeKeycloak || c.PortalNotifications.TokenMode == aerosauth.ModeKeycloak {
		configString += fmt.Sprintf(
			"   -> Keycloak: \n"+
				"      -> URL: %s\n"+
				"      -> Realm: %s\n",
			c.Keycloak.Url, c.Keycloak.Realm)
	}
	configString += fmt.Sprintf(
		"   -> Context Broker: \n"+
			"      -> URL: %s\n"+
			"      -> Healthcheck Mode: %s\n"+
			"      -> HealthUrl: %s\n"+
			"      -> Auth mode: %s\n"+
			"      -> OAuth Client ID: %s\n"+
			"      -> OAuth Client Secret: %s\n"+
			"   -> IOTA: \n"+
			"      -> Enabled: %t\n"+
			"      -> API URL: %s\n"+
			"   -> Portal Notifictions: \n"+
			"      -> Enabled: %t\n"+
			"      -> API URL: %s\n"+
			"      -> Auth mode: %s\n"+
			"      -> OAuth Client ID: %s\n"+
			"      -> OAuth Client Secret: %s\n",
		c.ContextBroker.Url, c.ContextBroker.HealthcheckMode, c.ContextBroker.HealthUrl, c.ContextBroker.TokenMode, c.ContextBroker.OAuthClientId, c.ContextBroker.OAuthClientSecret, c.Iota.Enabled, c.Iota.ApiUrl, c.PortalNotifications.Enabled, c.PortalNotifications.ApiUrl, c.PortalNotifications.TokenMode, c.PortalNotifications.OAuthClientId, c.PortalNotifications.OAuthClientSecret,
	)
	return
}

func Load() (*Config, error) {
	log := log.FromContext(context.Background())

	cbUrl, isCbUrlPresent := os.LookupEnv("CB_URL")
	if !isCbUrlPresent {
		err := errors.New("the Context Broker URL is not present")
		return nil, err
	} else if !isValidURL(cbUrl) {
		err := errors.New("the Context Broker URL is not valid")
		return nil, err
	}

	cbTokenMode, isCBTokenModePresent := os.LookupEnv("CB_AUTH_MODE")
	if !isCBTokenModePresent {
		log.Info("CB_AUTH_MODE env var not present, setting to shim")
		cbTokenMode = "shim"
	} else {
		if cbTokenMode != "shim" && cbTokenMode != "keycloak" {
			log.Info("CB_AUTH_MODE has no valid value: " + cbTokenMode + ", so setting to shim")
			cbTokenMode = "shim"
		}
	}

	var iotaEnabled bool
	_, isIotaPresent := os.LookupEnv("IOTA")
	if !isIotaPresent {
		log.Info("IOTA env var not present. Assuming that IOTA is disabled so setting to false")
		iotaEnabled = false
	} else {
		var err error
		iotaEnabled, err = strconv.ParseBool(os.Getenv("IOTA"))
		if err != nil {
			log.Error(err, "Error loading the IOTA environment variable, setting to false")
			iotaEnabled = false
		}
	}

	var portalNotificationsEnabled bool
	_, isPortalNotificationsPresent := os.LookupEnv("MANAGEMENT_PORTAL_NOTIFICATIONS")
	if !isPortalNotificationsPresent {
		log.Info("MANAGEMENT_PORTAL_NOTIFICATIONS env var not present. Assuming that the Portal notifications are disabled so setting to false")
		portalNotificationsEnabled = false
	} else {
		var err error
		portalNotificationsEnabled, err = strconv.ParseBool(os.Getenv("MANAGEMENT_PORTAL_NOTIFICATIONS"))
		if err != nil {
			log.Error(err, "Error loading the MANAGEMENT_PORTAL_NOTIFICATIONS environment variable, setting to false")
			portalNotificationsEnabled = false
		}
	}

	portalNotificationsTokenMode, isPortalTokenModePresent := os.LookupEnv("MANAGEMENT_PORTAL_AUTH_MODE")
	if !isPortalTokenModePresent {
		log.Info("MANAGEMENT_PORTAL_AUTH_MODE env var not present, setting to shim")
		portalNotificationsTokenMode = "shim"
	} else {
		if portalNotificationsTokenMode != "shim" && portalNotificationsTokenMode != "keycloak" {
			log.Info("MANAGEMENT_PORTAL_AUTH_MODE has no valid value: " + portalNotificationsTokenMode + ", so setting to shim")
			portalNotificationsTokenMode = "shim"
		}
	}

	// TODO use
	var tlsCertificateValidation bool
	_, isTlsValPresent := os.LookupEnv("TLS_CERTIFICATE_VALIDATION")
	if !isTlsValPresent {
		log.Info("TLS_CERTIFICATE_VALIDATION env var not present, setting to false")
		tlsCertificateValidation = false
	} else {
		var err error
		tlsCertificateValidation, err = strconv.ParseBool(os.Getenv("TLS_CERTIFICATE_VALIDATION"))
		if err != nil {
			log.Error(err, "Error loading the TLS_CERTIFICATE_VALIDATION environment variable, setting to false")
			tlsCertificateValidation = false
		}
	}

	namespace, isNamespacePresent := os.LookupEnv("RESOURCES_NAMESPACE")
	if !isNamespacePresent {
		namespace = "default"
	}

	AeriosShimUrl := os.Getenv("AERIOS_SHIM_URL")

	return &Config{
		AeriosShimUrl: AeriosShimUrl,
		ContextBroker: &ContextBrokerConfig{
			HealthUrl:         os.Getenv("DOMAIN_CB_HEALTH_URL"),
			HealthcheckMode:   os.Getenv("CB_HEALTH_CHECK_MODE"),
			OAuthClientId:     os.Getenv("CB_OAUTH_CLIENT_ID"),
			OAuthClientSecret: os.Getenv("CB_OAUTH_CLIENT_SECRET"),
			Url:               cbUrl,
			TokenMode:         cbTokenMode,
		},
		Iota: &IotaConfig{
			Enabled: iotaEnabled,
			ApiUrl:  os.Getenv("IOTA_API_URL"),
		},
		Keycloak: &KeycloakConfig{
			Realm: os.Getenv("KEYCLOAK_REALM"),
			Url:   os.Getenv("KEYCLOAK_URL"),
		},
		Mode:      os.Getenv("APP_ENV"),
		Namespace: namespace,
		PortalNotifications: &PortalNotificationsConfig{
			ApiUrl:            os.Getenv("MANAGEMENT_PORTAL_NOTIFICATIONS_URL"),
			Enabled:           portalNotificationsEnabled,
			OAuthClientId:     os.Getenv("MANAGEMENT_PORTAL_CLIENT_ID"),
			OAuthClientSecret: os.Getenv("MANAGEMENT_PORTAL_CLIENT_SECRET"),
			TokenMode:         portalNotificationsTokenMode,
		},
		TlsCertificatevalidation: tlsCertificateValidation,
	}, nil
}

func isValidURL(str string) bool {
	parsedURL, err := url.Parse(str)
	if err != nil {
		return false
	}
	// Check if the scheme is http or https and the host is non-empty
	if !(parsedURL.Scheme == "http" || parsedURL.Scheme == "https") || parsedURL.Host == "" {
		return false
	}
	// Extract and validate the port (if present)
	port := parsedURL.Port()
	if port != "" {
		portNum, err := strconv.Atoi(port)
		if err != nil || portNum < 1 || portNum > 65535 {
			return false
		}
	}
	return true
}
