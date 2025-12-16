/*
Copyright 2024.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	// Import all Kubernetes client auth plugins (e.g. Azure, GCP, OIDC, etc.)
	// to ensure that exec-entrypoint and run can make use of them.

	_ "k8s.io/client-go/plugin/pkg/client/auth"

	"k8s.io/apimachinery/pkg/runtime"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/healthz"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"

	llov1alpha1 "github.com/eclipse-aerios/llo-k8s/api/v1alpha1"
	"github.com/eclipse-aerios/llo-k8s/internal/controller"
	aerosauth "github.com/eclipse-aerios/llo-k8s/pkg/aeros-auth"
	"github.com/eclipse-aerios/llo-k8s/pkg/config"
	contextbroker "github.com/eclipse-aerios/llo-k8s/pkg/context-broker"
	iotatangle "github.com/eclipse-aerios/llo-k8s/pkg/iota"
	"github.com/eclipse-aerios/llo-k8s/pkg/notifications"
	//+kubebuilder:scaffold:imports
)

var (
	scheme   = runtime.NewScheme()
	setupLog = ctrl.Log.WithName("setup")
)

func init() {
	utilruntime.Must(clientgoscheme.AddToScheme(scheme))

	utilruntime.Must(llov1alpha1.AddToScheme(scheme))
	//+kubebuilder:scaffold:scheme
}

func main() {
	var metricsAddr string
	var enableLeaderElection bool
	var probeAddr string
	flag.StringVar(&metricsAddr, "metrics-bind-address", ":8080", "The address the metric endpoint binds to.")
	flag.StringVar(&probeAddr, "health-probe-bind-address", ":8081", "The address the probe endpoint binds to.")
	flag.BoolVar(&enableLeaderElection, "leader-elect", false,
		"Enable leader election for controller manager. "+
			"Enabling this will ensure there is only one active controller manager.")
	opts := zap.Options{
		Development: true,
		// Level:       zapcore.DebugLevel,
	}
	opts.BindFlags(flag.CommandLine)
	flag.Parse()

	ctrl.SetLogger(zap.New(zap.UseFlagOptions(&opts)))

	// Global configuration
	setupLog.Info("Loading global Operator configuration...")
	globalConfig, err := config.Load()
	if err != nil {
		setupLog.Error(err, "Failed to load global Operator configuration")
		os.Exit(1)
	}
	fmt.Println(globalConfig)

	// ContextBroker initialization
	setupLog.Info("Initializing Context Broker client...")
	var cbAuthSvc *aerosauth.AuthSvc
	if globalConfig.ContextBroker.TokenMode == aerosauth.ModeShim {
		cbAuthSvc = aerosauth.NewShimAuthSvc(aerosauth.ServiceContextBroker, globalConfig.aeriosShimUrl)
	} else {
		cbKeycloakConfig := &aerosauth.KeycloakConfig{
			Realm:             globalConfig.Keycloak.Realm,
			Url:               globalConfig.Keycloak.Url,
			OAuthClientId:     globalConfig.ContextBroker.OAuthClientId,
			OAuthClientSecret: globalConfig.ContextBroker.OAuthClientSecret,
		}
		cbAuthSvc = aerosauth.NewKeycloakAuthSvc(aerosauth.ServiceContextBroker, cbKeycloakConfig)
	}
	cbClient := &contextbroker.ContextBroker{
		Config:         globalConfig.ContextBroker,
		AuthHttpClient: aerosauth.NewAuthHttpClient(cbAuthSvc),
	}
	// Check if CB is reachable
	setupLog.Info("Checking the Context Broker health...")
	isCbHealthy, err := cbClient.IsHealthy()
	if err != nil && !isCbHealthy {
		setupLog.Error(err, "Context Broker unhealthy")
		os.Exit(1)
	}
	setupLog.Info("Retrieving local domain entity...")
	// Get Domain info
	domain, _ := cbClient.GetLocalDomainEntity(context.Background(), "simplified", "", "")
	if err != nil {
		setupLog.Error(err, "Failed to get local domain entity")
		os.Exit(1)
	}
	globalConfig.Domain = contextbroker.GetNgsiLdEntityIdValue("Domain", domain.Id)
	setupLog.Info("LLO-K8s Domain: " + globalConfig.Domain)
	setupLog.Info("LLO-K8s Domain entity ID: " + contextbroker.BuildNgsiLdEntityId("Domain", globalConfig.Domain))

	// Create LLO entity if needed
	setupLog.Info("Retrieving LLO-K8s entity...")
	existsLloEntity, err := cbClient.ExistsLloEntity(context.Background(), "simplified", "", "")
	if err != nil {
		setupLog.Error(err, "Failed to get local LLO-K8s entity")
		os.Exit(1)
	}
	if !existsLloEntity {
		setupLog.Info("LLO-K8s entity not present in the Context Broker. Creating it...")
		err = cbClient.CreateLloEntity(globalConfig.Domain)
		if err != nil {
			setupLog.Error(err, "Failed to create the LLO-K8s domain entity")
			os.Exit(1)
		}
	} else {
		setupLog.Info("LLO-K8s entity already present in the Context Broker")
	}
	globalConfig.LloId = globalConfig.Domain + ":Kubernetes"
	setupLog.Info("LLO-K8s ID: " + globalConfig.LloId)
	setupLog.Info("LLO-K8s entity ID: " + contextbroker.BuildNgsiLdEntityId("LowLevelOrchestrator", globalConfig.LloId))

	// Controller Manager configuration
	mgr, err := ctrl.NewManager(ctrl.GetConfigOrDie(), ctrl.Options{
		Scheme:                 scheme,
		MetricsBindAddress:     metricsAddr,
		Port:                   9443,
		HealthProbeBindAddress: probeAddr,
		LeaderElection:         enableLeaderElection,
		LeaderElectionID:       "c99a5006.aeros-project.eu",
		// LeaderElectionReleaseOnCancel defines if the leader should step down voluntarily
		// when the Manager ends. This requires the binary to immediately end when the
		// Manager is stopped, otherwise, this setting is unsafe. Setting this significantly
		// speeds up voluntary leader transitions as the new leader don't have to wait
		// LeaseDuration time first.
		//
		// In the default scaffold provided, the program ends immediately after
		// the manager stops, so would be fine to enable this option. However,
		// if you are doing or is intended to do any operation such as perform cleanups
		// after the manager stops then its usage might be unsafe.
		// LeaderElectionReleaseOnCancel: true,
	})
	if err != nil {
		setupLog.Error(err, "unable to start manager")
		os.Exit(1)
	}

	// Create Portal notifications Auth Service
	var portalAuthSvc *aerosauth.AuthSvc
	if globalConfig.PortalNotifications.TokenMode == aerosauth.ModeShim {
		portalAuthSvc = aerosauth.NewShimAuthSvc(aerosauth.ServicePortalNotifications, globalConfig.aeriosShimUrl)
	} else {
		portalKeycloakConfig := &aerosauth.KeycloakConfig{
			Realm:             globalConfig.Keycloak.Realm,
			Url:               globalConfig.Keycloak.Url,
			OAuthClientId:     globalConfig.PortalNotifications.OAuthClientId,
			OAuthClientSecret: globalConfig.PortalNotifications.OAuthClientSecret,
		}
		portalAuthSvc = aerosauth.NewKeycloakAuthSvc(aerosauth.ServicePortalNotifications, portalKeycloakConfig)
	}

	// Create and set up controller reconciler
	if err = (&controller.ServiceComponentK8sReconciler{
		Client:   mgr.GetClient(),
		Scheme:   mgr.GetScheme(),
		Config:   globalConfig,
		CbClient: cbClient,
		IotaClient: &iotatangle.IotaClient{
			Config: globalConfig.Iota,
		},
		NotificationsClient: &notifications.NotificationClient{
			AuthHttpClient: aerosauth.NewAuthHttpClient(portalAuthSvc),
			Config:         globalConfig.PortalNotifications,
		},
	}).SetupWithManager(mgr); err != nil {
		setupLog.Error(err, "unable to create controller", "controller", "ServiceComponentK8s")
		os.Exit(1)
	}
	//+kubebuilder:scaffold:builder

	if err := mgr.AddHealthzCheck("healthz", healthz.Ping); err != nil {
		setupLog.Error(err, "unable to set up health check")
		os.Exit(1)
	}
	if err := mgr.AddReadyzCheck("readyz", healthz.Ping); err != nil {
		setupLog.Error(err, "unable to set up ready check")
		os.Exit(1)
	}

	setupLog.Info("starting manager")
	if err := mgr.Start(ctrl.SetupSignalHandler()); err != nil {
		setupLog.Error(err, "problem running manager")
		os.Exit(1)
	}

}
