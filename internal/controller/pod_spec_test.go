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
	"strconv"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	ptr "k8s.io/utils/ptr"

	corev1alpha1 "github.com/inference-gateway/operator/api/v1alpha1"
	testutil "github.com/inference-gateway/operator/internal/controller/testutil"
)

var _ = Describe("spec.pod customization", func() {
	ctx := context.Background()

	podSpec := &corev1alpha1.PodSpec{
		Labels:      map[string]string{"sidecar.example.com/inject": "true", "app": "hijacked"},
		Annotations: map[string]string{"linkerd.io/inject": "enabled"},
		NodeSelector: map[string]string{
			"kubernetes.io/hostname": "worker-0",
		},
		Tolerations: []corev1.Toleration{{
			Key:      "gpu",
			Operator: corev1.TolerationOpExists,
			Effect:   corev1.TaintEffectNoSchedule,
		}},
		Affinity: &corev1.Affinity{
			PodAntiAffinity: &corev1.PodAntiAffinity{
				PreferredDuringSchedulingIgnoredDuringExecution: []corev1.WeightedPodAffinityTerm{{
					Weight:          100,
					PodAffinityTerm: corev1.PodAffinityTerm{TopologyKey: "kubernetes.io/hostname"},
				}},
			},
		},
		Containers: []corev1.Container{{
			Name:  "tailscale",
			Image: "tailscale/tailscale:v1.104.4",
			VolumeMounts: []corev1.VolumeMount{{
				Name:      "tailnet-ca",
				MountPath: "/etc/tailnet-ca",
				ReadOnly:  true,
			}},
		}},
		InitContainers: []corev1.Container{{
			Name:  "sysctler",
			Image: "busybox:1.37",
		}},
		Volumes: []corev1.Volume{{
			Name: "tailnet-ca",
			VolumeSource: corev1.VolumeSource{
				ConfigMap: &corev1.ConfigMapVolumeSource{
					LocalObjectReference: corev1.LocalObjectReference{Name: "tailnet-ca"},
				},
			},
		}},
	}

	gatewayTemplate := func(pod *corev1alpha1.PodSpec) corev1.PodTemplateSpec {
		r := &GatewayReconciler{Client: testutil.NewFakeClient(), Scheme: gatewayTestScheme}
		gw := &corev1alpha1.Gateway{
			ObjectMeta: metav1.ObjectMeta{Name: "workload", Namespace: "default"},
			Spec:       corev1alpha1.GatewaySpec{Pod: pod},
		}
		return r.buildDeployment(ctx, gw, false).Spec.Template
	}

	agentTemplate := func(pod *corev1alpha1.PodSpec) corev1.PodTemplateSpec {
		agent := &corev1alpha1.Agent{
			ObjectMeta: metav1.ObjectMeta{Name: "workload", Namespace: "default"},
			Spec:       corev1alpha1.AgentSpec{Image: "agent:latest", Pod: pod},
		}
		return (&AgentReconciler{}).buildAgentDeployment(agent).Spec.Template
	}

	mcpTemplate := func(pod *corev1alpha1.PodSpec) corev1.PodTemplateSpec {
		mcp := &corev1alpha1.MCP{
			ObjectMeta: metav1.ObjectMeta{Name: "workload", Namespace: "default"},
			Spec:       corev1alpha1.MCPSpec{Image: "node:lts", Pod: pod},
		}
		return (&MCPReconciler{}).buildDeployment(mcp).Spec.Template
	}

	DescribeTable("applies spec.pod to the pod template",
		func(build func(*corev1alpha1.PodSpec) corev1.PodTemplateSpec) {
			base := build(nil)
			template := build(podSpec)

			Expect(template.Labels).To(HaveKeyWithValue("sidecar.example.com/inject", "true"))
			Expect(template.Labels).To(HaveKeyWithValue("app", "workload"))
			Expect(template.Annotations).To(HaveKeyWithValue("linkerd.io/inject", "enabled"))
			Expect(template.Spec.NodeSelector).To(Equal(podSpec.NodeSelector))
			Expect(template.Spec.Tolerations).To(Equal(podSpec.Tolerations))
			Expect(template.Spec.Affinity).To(Equal(podSpec.Affinity))
			Expect(template.Spec.Containers).To(HaveLen(len(base.Spec.Containers) + 1))
			Expect(template.Spec.Containers[0]).To(Equal(base.Spec.Containers[0]))
			Expect(template.Spec.Containers[1]).To(Equal(podSpec.Containers[0]))
			Expect(template.Spec.InitContainers).To(Equal(podSpec.InitContainers))
			Expect(template.Spec.Volumes).To(ContainElement(podSpec.Volumes[0]))
		},
		Entry("Gateway", gatewayTemplate),
		Entry("Agent", agentTemplate),
		Entry("MCP", mcpTemplate),
	)

	DescribeTable("leaves the pod template untouched when spec.pod is unset",
		func(build func(*corev1alpha1.PodSpec) corev1.PodTemplateSpec, volumeNames []string) {
			template := build(nil)

			Expect(template.Labels).To(Equal(map[string]string{"app": "workload"}))
			Expect(template.Annotations).To(BeEmpty())
			Expect(template.Spec.NodeSelector).To(BeNil())
			Expect(template.Spec.Tolerations).To(BeNil())
			Expect(template.Spec.Affinity).To(BeNil())
			Expect(template.Spec.Containers).To(HaveLen(1))
			Expect(template.Spec.InitContainers).To(BeEmpty())
			Expect(template.Spec.Volumes).To(HaveLen(len(volumeNames)))
			for _, name := range volumeNames {
				Expect(template.Spec.Volumes).To(ContainElement(HaveField("Name", name)))
			}
		},
		Entry("Gateway", gatewayTemplate, []string{scratchVolumeName, gatewayHomeVolumeName}),
		Entry("Agent", agentTemplate, []string{scratchVolumeName}),
		Entry("MCP", mcpTemplate, []string{scratchVolumeName}),
	)

	It("gives the gateway a writable nonroot HOME owned by its fsGroup", func() {
		template := gatewayTemplate(nil)

		Expect(*template.Spec.SecurityContext.FSGroup).To(Equal(nonRootUID))
		Expect(template.Spec.Containers[0].Image).To(Equal(defaultGatewayImage))
		Expect(template.Spec.Containers[0].VolumeMounts).To(ContainElement(
			corev1.VolumeMount{Name: gatewayHomeVolumeName, MountPath: "/home/nonroot"}))
		Expect(template.Spec.Volumes).To(ContainElement(SatisfyAll(
			HaveField("Name", gatewayHomeVolumeName),
			HaveField("VolumeSource.EmptyDir", Not(BeNil())))))
	})

	DescribeTable("defaults to restricted security contexts",
		func(build func(*corev1alpha1.PodSpec) corev1.PodTemplateSpec) {
			template := build(nil)

			Expect(*template.Spec.SecurityContext.RunAsUser).To(Equal(nonRootUID))
			Expect(*template.Spec.SecurityContext.RunAsGroup).To(Equal(nonRootUID))
			Expect(*template.Spec.SecurityContext.RunAsNonRoot).To(BeTrue())
			Expect(template.Spec.SecurityContext.SeccompProfile.Type).To(Equal(corev1.SeccompProfileTypeRuntimeDefault))

			container := template.Spec.Containers[0]
			Expect(*container.SecurityContext.AllowPrivilegeEscalation).To(BeFalse())
			Expect(*container.SecurityContext.ReadOnlyRootFilesystem).To(BeTrue())
			Expect(container.SecurityContext.Capabilities.Drop).To(ConsistOf(corev1.Capability("ALL")))
			Expect(container.VolumeMounts).To(ContainElement(
				corev1.VolumeMount{Name: scratchVolumeName, MountPath: scratchMountPath}))
			Expect(template.Spec.Volumes).To(ContainElement(HaveField("VolumeSource.EmptyDir", Not(BeNil()))))
		},
		Entry("Gateway", gatewayTemplate),
		Entry("Agent", agentTemplate),
		Entry("MCP", mcpTemplate),
	)

	DescribeTable("lets spec.pod.securityContext override the pod security context",
		func(build func(*corev1alpha1.PodSpec) corev1.PodTemplateSpec) {
			override := &corev1.PodSecurityContext{RunAsUser: ptr.To(int64(1001)), FSGroup: ptr.To(int64(1001))}

			template := build(&corev1alpha1.PodSpec{SecurityContext: override})

			Expect(template.Spec.SecurityContext).To(Equal(override))
		},
		Entry("Gateway", gatewayTemplate),
		Entry("Agent", agentTemplate),
		Entry("MCP", mcpTemplate),
	)

	gatewayReconcile := func(pod *corev1alpha1.PodSpec) error {
		gw := &corev1alpha1.Gateway{
			ObjectMeta: metav1.ObjectMeta{Name: "workload", Namespace: "default"},
			Spec: corev1alpha1.GatewaySpec{
				Pod:        pod,
				Guardrails: &corev1alpha1.GuardrailsSpec{Enabled: true, ConfigMapRef: &corev1.LocalObjectReference{Name: "policies"}},
			},
		}
		r := &GatewayReconciler{Client: testutil.NewFakeClient(gw), Scheme: gatewayTestScheme}
		_, err := r.reconcileDeployment(ctx, gw, false)
		return err
	}

	agentReconcile := func(pod *corev1alpha1.PodSpec) error {
		agent := &corev1alpha1.Agent{
			ObjectMeta: metav1.ObjectMeta{Name: "workload", Namespace: "default"},
			Spec:       corev1alpha1.AgentSpec{Image: "agent:latest", Pod: pod},
		}
		r := &AgentReconciler{Client: testutil.NewFakeClient(agent), Scheme: testutil.Scheme()}
		return r.reconcileDeployment(ctx, agent)
	}

	mcpReconcile := func(pod *corev1alpha1.PodSpec) error {
		mcp := &corev1alpha1.MCP{
			ObjectMeta: metav1.ObjectMeta{Name: "workload", Namespace: "default"},
			Spec: corev1alpha1.MCPSpec{
				Image: "node:lts",
				Pod:   pod,
				Server: &corev1alpha1.MCPServerSpec{
					TLS: &corev1alpha1.MCPTLSConfig{Enabled: true, SecretName: "mcp-tls"},
				},
			},
		}
		r := &MCPReconciler{Client: testutil.NewFakeClient(mcp), Scheme: testutil.Scheme()}
		_, err := r.reconcileDeployment(ctx, mcp)
		return err
	}

	DescribeTable("rejects spec.pod names the operator already owns",
		func(reconcile func(*corev1alpha1.PodSpec) error, containerName, volumeName string) {
			Expect(reconcile(&corev1alpha1.PodSpec{
				Containers: []corev1.Container{{Name: containerName, Image: "sidecar:latest"}},
			})).To(MatchError(ContainSubstring("spec.pod.containers: " + strconv.Quote(containerName))))

			if volumeName != "" {
				Expect(reconcile(&corev1alpha1.PodSpec{
					Volumes: []corev1.Volume{{Name: volumeName}},
				})).To(MatchError(ContainSubstring("spec.pod.volumes: " + strconv.Quote(volumeName))))
			}

			Expect(reconcile(&corev1alpha1.PodSpec{
				Containers: []corev1.Container{{Name: "tailscale", Image: "tailscale/tailscale:v1.104.4"}},
			})).To(Succeed())
		},
		Entry("Gateway", gatewayReconcile, "inference-gateway", "guardrails-policies"),
		Entry("Agent", agentReconcile, "agent", scratchVolumeName),
		Entry("MCP", mcpReconcile, mcpContainerName, "mcp-tls"+tlsVolumeSuffix),
	)
})
