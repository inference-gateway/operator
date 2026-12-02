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
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	appsv1 "k8s.io/api/apps/v1"
	ptr "k8s.io/utils/ptr"
)

var _ = Describe("applyDeploymentDrift", func() {
	live := func() *appsv1.Deployment {
		d := &appsv1.Deployment{}
		d.Spec.Replicas = ptr.To(int32(3))
		d.Spec.Strategy = appsv1.DeploymentStrategy{Type: appsv1.RollingUpdateDeploymentStrategyType}
		d.Spec.Template.Annotations = map[string]string{restartedAtAnnotation: "now"}
		return d
	}

	It("leaves HPA-owned replicas and a server-defaulted strategy alone", func() {
		latest := live()
		desired := &appsv1.Deployment{}
		desired.Spec.Template.Annotations = map[string]string{}

		Expect(applyDeploymentDrift(latest, desired)).To(BeEmpty())
		Expect(*latest.Spec.Replicas).To(Equal(int32(3)))
		Expect(latest.Spec.Template.Annotations).To(HaveKeyWithValue(restartedAtAnnotation, "now"))
	})

	It("applies pinned replicas and strategy", func() {
		latest := live()
		desired := &appsv1.Deployment{}
		desired.Spec.Replicas = ptr.To(int32(1))
		desired.Spec.Strategy = appsv1.DeploymentStrategy{Type: appsv1.RecreateDeploymentStrategyType}
		desired.Spec.Template.Annotations = map[string]string{}

		Expect(applyDeploymentDrift(latest, desired)).To(ConsistOf("replicas: 3 -> 1", "strategy"))
		Expect(*latest.Spec.Replicas).To(Equal(int32(1)))
		Expect(latest.Spec.Strategy.Type).To(Equal(appsv1.RecreateDeploymentStrategyType))
	})
})
