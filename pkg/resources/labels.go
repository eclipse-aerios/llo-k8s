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

package resources

import llov1alpha1 "github.com/eclipse-aerios/llo-k8s/api/v1alpha1"

type Labels struct {
}

type CustomLabels struct {
	Selector map[string]string
	Common   map[string]string
	All      map[string]string
}

func (l *Labels) CreateLabels(serviceComponent *llov1alpha1.ServiceComponentK8s) (labels CustomLabels) {
	// TODO check labels
	labels.Selector = map[string]string{
		"app.kubernetes.io/name":     serviceComponent.Name,
		"app.kubernetes.io/instance": serviceComponent.ObjectMeta.Labels["app.kubernetes.io/instance"],
		"app.kubernetes.io/part-of":  serviceComponent.ObjectMeta.Labels["app.kubernetes.io/part-of"],
	}

	labels.Common = map[string]string{
		"app.kubernetes.io/managed-by": serviceComponent.ObjectMeta.Labels["app.kubernetes.io/managed-by"],
		"app.kubernetes.io/created-by": serviceComponent.ObjectMeta.Labels["app.kubernetes.io/created-by"],
	}

	labels.All = map[string]string{}

	for k, v := range labels.Selector {
		labels.All[k] = v
	}
	for k, v := range labels.Common {
		labels.All[k] = v
	}

	return
}
