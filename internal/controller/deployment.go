/*
Copyright 2026 Inference Gateway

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
	"reflect"
	"strconv"
	"strings"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	retry "k8s.io/client-go/util/retry"
	client "sigs.k8s.io/controller-runtime/pkg/client"
	log "sigs.k8s.io/controller-runtime/pkg/log"
)

const (
	restartedAtAnnotation = "kubectl.kubernetes.io/restartedAt"
	revisionAnnotation    = "deployment.kubernetes.io/revision"
)

// createOrUpdateDeployment creates desired when it is missing, otherwise applies
// its replicas, strategy, pod template and selector onto the live copy, retrying
// on conflict. A nil desired replica count (HPA-owned) or an empty strategy
// (server-defaulted) leaves the live value alone.
func createOrUpdateDeployment(ctx context.Context, c client.Client, desired *appsv1.Deployment) (*appsv1.Deployment, error) {
	logger := log.FromContext(ctx)

	latest := &appsv1.Deployment{}
	err := retry.RetryOnConflict(retry.DefaultRetry, func() error {
		if err := c.Get(ctx, client.ObjectKeyFromObject(desired), latest); err != nil {
			return err
		}
		changes := applyDeploymentDrift(latest, desired)
		if len(changes) == 0 {
			return nil
		}
		logger.Info("updating deployment", "Deployment.Name", desired.Name, "changes", strings.Join(changes, ", "))
		return c.Update(ctx, latest)
	})
	if apierrors.IsNotFound(err) {
		logger.Info("creating deployment", "Deployment.Name", desired.Name)
		if err := c.Create(ctx, desired); err != nil {
			return nil, err
		}
		return desired, nil
	}
	if err != nil {
		return nil, err
	}
	return latest, nil
}

// applyDeploymentDrift copies every field of desired that differs onto latest
// and returns the names of the changed fields.
func applyDeploymentDrift(latest, desired *appsv1.Deployment) []string {
	var changes []string

	if desired.Spec.Replicas != nil && !reflect.DeepEqual(latest.Spec.Replicas, desired.Spec.Replicas) {
		changes = append(changes, fmt.Sprintf("replicas: %s -> %d", replicaCount(latest.Spec.Replicas), *desired.Spec.Replicas))
		latest.Spec.Replicas = desired.Spec.Replicas
	}

	if desired.Spec.Strategy != (appsv1.DeploymentStrategy{}) && !reflect.DeepEqual(latest.Spec.Strategy, desired.Spec.Strategy) {
		latest.Spec.Strategy = desired.Spec.Strategy
		changes = append(changes, "strategy")
	}

	desiredTemplate := templateWithPreservedAnnotations(desired, latest)
	if !reflect.DeepEqual(latest.Spec.Template, *desiredTemplate) {
		latest.Spec.Template = *desiredTemplate
		changes = append(changes, "pod template")
	}

	if !reflect.DeepEqual(latest.Spec.Selector, desired.Spec.Selector) {
		latest.Spec.Selector = desired.Spec.Selector
		changes = append(changes, "selector")
	}

	return changes
}

// templateWithPreservedAnnotations returns desired's pod template carrying the
// restart and revision annotations from latest, so a `kubectl rollout restart`
// is not reverted on the next reconcile.
func templateWithPreservedAnnotations(desired, latest *appsv1.Deployment) *corev1.PodTemplateSpec {
	template := desired.Spec.Template.DeepCopy()
	if template.Annotations == nil {
		template.Annotations = map[string]string{}
	}
	for _, key := range []string{restartedAtAnnotation, revisionAnnotation} {
		if value, ok := latest.Spec.Template.Annotations[key]; ok {
			template.Annotations[key] = value
		}
	}
	return template
}

// replicaCount renders a Deployment's replica count for a log line.
func replicaCount(replicas *int32) string {
	if replicas == nil {
		return "nil"
	}
	return strconv.Itoa(int(*replicas))
}
