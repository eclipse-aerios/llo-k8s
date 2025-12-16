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

package controller

import (
	"context"
	"fmt"

	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/predicate"

	llov1alpha1 "github.com/eclipse-aerios/llo-k8s/api/v1alpha1"
	"github.com/eclipse-aerios/llo-k8s/pkg/config"
	contextbroker "github.com/eclipse-aerios/llo-k8s/pkg/context-broker"
	iotatangle "github.com/eclipse-aerios/llo-k8s/pkg/iota"
	"github.com/eclipse-aerios/llo-k8s/pkg/notifications"
)

// ServiceComponentK8sReconciler reconciles a ServiceComponentK8s object
type ServiceComponentK8sReconciler struct {
	client.Client
	Scheme              *runtime.Scheme
	CbClient            *contextbroker.ContextBroker
	Config              *config.Config
	IotaClient          *iotatangle.IotaClient
	NotificationsClient *notifications.NotificationClient
}

//+kubebuilder:rbac:groups=llo.aeros-project.eu,resources=servicecomponentk8s,verbs=get;list;watch;create;update;patch;delete
//+kubebuilder:rbac:groups=llo.aeros-project.eu,resources=servicecomponentk8s/status,verbs=get;update;patch
//+kubebuilder:rbac:groups=llo.aeros-project.eu,resources=servicecomponentk8s/finalizers,verbs=update
//+kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch;create;update;patch;delete
//+kubebuilder:rbac:groups="",resources=services,verbs=get;list;watch;create;update;patch;delete
//+kubebuilder:rbac:groups="",resources=configmaps,verbs=get;list;watch;create;update;patch;delete
//+kubebuilder:rbac:groups="",resources=secrets,verbs=get;list;watch;create;update;patch;delete
//+kubebuilder:rbac:groups=batch,resources=jobs,verbs=get;list;watch;create;update;patch;delete

func (r *ServiceComponentK8sReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := log.FromContext(ctx)
	// log := ctrl.LoggerFrom(ctx)

	fmt.Println("=================================")
	log.Info("Service Component K8s event received")

	serviceComponent := &llov1alpha1.ServiceComponentK8s{}
	err := r.Get(ctx, req.NamespacedName, serviceComponent)
	if err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	if serviceComponent.DeletionTimestamp != nil {
		if controllerutil.ContainsFinalizer(serviceComponent, "llo.aeros-project.eu/finalizer") {
			r.HandleDelete(ctx, serviceComponent)
		}
		return ctrl.Result{}, nil
	}
	fmt.Println("================")

	// Check if is a new instance of the CR
	if r.IsNewInstance(serviceComponent) {
		if controllerutil.ContainsFinalizer(serviceComponent, "llo.aeros-project.eu/finalizer") {
			log.Info("Reconciliation loop triggered after the CR update to add the finalizer")
			return ctrl.Result{}, nil
		} else {
			log.Info("Adding finalizer to the CR")
			controllerutil.AddFinalizer(serviceComponent, "llo.aeros-project.eu/finalizer")
			err = r.Update(ctx, serviceComponent)
			if err != nil {
				return ctrl.Result{}, err
			}
		}
		return r.HandleCreate(ctx, serviceComponent)
	}

	// Check if CR spec has changed since last reconciliation
	if serviceComponent.Generation != serviceComponent.Status.ObservedGeneration {
		return r.HandleUpdate(ctx, serviceComponent)
	}

	log.Info("No remarkable actions handled")
	return ctrl.Result{}, nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *ServiceComponentK8sReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&llov1alpha1.ServiceComponentK8s{}).
		WithEventFilter(predicate.GenerationChangedPredicate{}).
		Complete(r)
}
