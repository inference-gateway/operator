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
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	types "k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	client "sigs.k8s.io/controller-runtime/pkg/client"
	yaml "sigs.k8s.io/yaml"

	corev1alpha1 "github.com/inference-gateway/operator/api/v1alpha1"
	testutil "github.com/inference-gateway/operator/internal/controller/testutil"
)

var _ = Describe("Orchestrator Controller", func() {
	Context("When reconciling a resource", func() {
		const resourceName = "test-orchestrator"

		ctx := context.Background()
		typeNamespacedName := types.NamespacedName{
			Name:      resourceName,
			Namespace: "default",
		}
		orch := &corev1alpha1.Orchestrator{}

		BeforeEach(func() {
			By("creating the custom resource for the Kind Orchestrator")
			err := k8sClient.Get(ctx, typeNamespacedName, orch)
			if err != nil && client.IgnoreNotFound(err) == nil {
				resource := &corev1alpha1.Orchestrator{
					ObjectMeta: metav1.ObjectMeta{
						Name:      resourceName,
						Namespace: "default",
					},
					Spec: corev1alpha1.OrchestratorSpec{
						Image: "ghcr.io/inference-gateway/cli:test",
						Channels: &corev1alpha1.ChannelsSpec{
							Telegram: &corev1alpha1.TelegramChannelSpec{
								Enabled: true,
								TokenSecretRef: corev1.SecretKeySelector{
									LocalObjectReference: corev1.LocalObjectReference{Name: "telegram-bot-credentials"},
									Key:                  "token",
								},
							},
						},
						Gateway: &corev1alpha1.OrchestratorGatewaySpec{URL: "http://inference-gateway:8080"},
						Agent:   &corev1alpha1.OrchestratorAgentSpec{Model: "test/model"},
					},
				}
				Expect(k8sClient.Create(ctx, resource)).To(Succeed())
			}
		})

		AfterEach(func() {
			resource := &corev1alpha1.Orchestrator{}
			err := k8sClient.Get(ctx, typeNamespacedName, resource)
			Expect(err).NotTo(HaveOccurred())

			By("Cleanup the specific resource instance Orchestrator")
			Expect(k8sClient.Delete(ctx, resource)).To(Succeed())
		})

		It("should create a singleton Recreate Deployment running infer daemon", func() {
			By("Reconciling the created resource")
			controllerReconciler := &OrchestratorReconciler{
				Client: k8sClient,
				Scheme: k8sClient.Scheme(),
			}

			_, err := controllerReconciler.Reconcile(ctx, ctrl.Request{NamespacedName: typeNamespacedName})
			Expect(err).NotTo(HaveOccurred())

			By("Checking the Deployment was created")
			deployment := &appsv1.Deployment{}
			Eventually(func() error {
				return k8sClient.Get(ctx, typeNamespacedName, deployment)
			}, time.Second*10, time.Millisecond*250).Should(Succeed())

			Expect(deployment.Spec.Replicas).NotTo(BeNil())
			Expect(*deployment.Spec.Replicas).To(Equal(int32(1)))
			Expect(deployment.Spec.Strategy.Type).To(Equal(appsv1.RecreateDeploymentStrategyType))

			Expect(deployment.Spec.Template.Spec.Containers).To(HaveLen(1))
			c := deployment.Spec.Template.Spec.Containers[0]
			Expect(c.Command).To(BeEmpty())
			Expect(c.Args).To(Equal([]string{"daemon"}))
		})
	})
})

var _ = Describe("buildOrchestratorEnvironmentVars", func() {
	maxWorkers := int32(7)
	imageRetention := int32(3)
	requireApproval := false
	pollTimeout := metav1.Duration{Duration: 45 * time.Second}

	tokenRef := corev1.SecretKeySelector{
		LocalObjectReference: corev1.LocalObjectReference{Name: "telegram-bot-credentials"},
		Key:                  "token",
	}
	allowedUsersRef := corev1.SecretKeySelector{
		LocalObjectReference: corev1.LocalObjectReference{Name: "telegram-bot-credentials"},
		Key:                  "allowedUsers",
	}
	apiKeyRef := corev1.SecretKeySelector{
		LocalObjectReference: corev1.LocalObjectReference{Name: "gateway-credentials"},
		Key:                  "apiKey",
	}

	makeOrchestrator := func() *corev1alpha1.Orchestrator {
		return &corev1alpha1.Orchestrator{
			ObjectMeta: metav1.ObjectMeta{Name: "o", Namespace: "default"},
			Spec: corev1alpha1.OrchestratorSpec{
				Image: "img",
				Channels: &corev1alpha1.ChannelsSpec{
					MaxWorkers:      &maxWorkers,
					ImageRetention:  &imageRetention,
					RequireApproval: &requireApproval,
					Telegram: &corev1alpha1.TelegramChannelSpec{
						Enabled:               true,
						TokenSecretRef:        tokenRef,
						AllowedUsersSecretRef: &allowedUsersRef,
						PollTimeout:           &pollTimeout,
					},
				},
				Gateway: &corev1alpha1.OrchestratorGatewaySpec{
					URL:             "http://gw:8080",
					APIKeySecretRef: &apiKeyRef,
				},
				Agent: &corev1alpha1.OrchestratorAgentSpec{
					Model:        "openai/gpt-test",
					SystemPrompt: "be helpful",
				},
				Tools: corev1alpha1.OrchestratorToolsSpec{Enabled: true, Schedule: true},
				A2A:   corev1alpha1.OrchestratorA2ASpec{Enabled: true, Agents: []string{"a", "b"}},
			},
		}
	}

	It("emits hardcoded INFER_* defaults", func() {
		envs := envByNameFn(buildOrchestratorEnvironmentVars(makeOrchestrator()))
		Expect(envs["INFER_CHANNELS_ENABLED"].Value).To(Equal("true"))
		Expect(envs["INFER_LOGGING_STDOUT"].Value).To(Equal("true"))
		Expect(envs["INFER_GATEWAY_RUN"].Value).To(Equal("false"))
	})

	It("translates plain channel knobs", func() {
		envs := envByNameFn(buildOrchestratorEnvironmentVars(makeOrchestrator()))
		Expect(envs["INFER_CHANNELS_MAX_WORKERS"].Value).To(Equal("7"))
		Expect(envs["INFER_CHANNELS_IMAGE_RETENTION"].Value).To(Equal("3"))
		Expect(envs["INFER_CHANNELS_REQUIRE_APPROVAL"].Value).To(Equal("false"))
	})

	It("wires Telegram fields including secret refs and pollTimeout", func() {
		envs := envByNameFn(buildOrchestratorEnvironmentVars(makeOrchestrator()))

		Expect(envs["INFER_CHANNELS_TELEGRAM_ENABLED"].Value).To(Equal("true"))
		Expect(envs["INFER_CHANNELS_TELEGRAM_POLL_TIMEOUT"].Value).To(Equal("45"))

		token := envs["INFER_CHANNELS_TELEGRAM_BOT_TOKEN"]
		Expect(token.Value).To(BeEmpty())
		Expect(token.ValueFrom).NotTo(BeNil())
		Expect(token.ValueFrom.SecretKeyRef).NotTo(BeNil())
		Expect(token.ValueFrom.SecretKeyRef.Name).To(Equal("telegram-bot-credentials"))
		Expect(token.ValueFrom.SecretKeyRef.Key).To(Equal("token"))

		users := envs["INFER_CHANNELS_TELEGRAM_ALLOWED_USERS"]
		Expect(users.ValueFrom).NotTo(BeNil())
		Expect(users.ValueFrom.SecretKeyRef.Name).To(Equal("telegram-bot-credentials"))
		Expect(users.ValueFrom.SecretKeyRef.Key).To(Equal("allowedUsers"))
	})

	It("wires gateway, agent, tools, and a2a", func() {
		envs := envByNameFn(buildOrchestratorEnvironmentVars(makeOrchestrator()))

		Expect(envs["INFER_GATEWAY_URL"].Value).To(Equal("http://gw:8080"))
		apiKey := envs["INFER_GATEWAY_API_KEY"]
		Expect(apiKey.ValueFrom).NotTo(BeNil())
		Expect(apiKey.ValueFrom.SecretKeyRef.Name).To(Equal("gateway-credentials"))
		Expect(apiKey.ValueFrom.SecretKeyRef.Key).To(Equal("apiKey"))

		Expect(envs["INFER_AGENT_MODEL"].Value).To(Equal("openai/gpt-test"))
		Expect(envs["INFER_AGENT_SYSTEM_PROMPT"].Value).To(Equal("be helpful"))
		Expect(envs["INFER_TOOLS_ENABLED"].Value).To(Equal("true"))
		Expect(envs["INFER_TOOLS_SCHEDULE_ENABLED"].Value).To(Equal("true"))
		Expect(envs["INFER_A2A_ENABLED"].Value).To(Equal("true"))
		Expect(envs["INFER_A2A_AGENTS"].Value).To(Equal("a,b"))
	})

	It("addresses the Gateway spec.gateway.ref names on its own Service port", func() {
		orch := makeOrchestrator()
		orch.Spec.Gateway = &corev1alpha1.OrchestratorGatewaySpec{Ref: "gw"}
		gateway := testutil.NewGateway("gw", "default")
		gateway.Spec.Server = &corev1alpha1.ServerSpec{Port: 9090}
		r := &OrchestratorReconciler{Client: testutil.NewFakeClient(gateway), Scheme: testutil.Scheme()}

		Expect(r.resolveGatewayRef(context.Background(), orch)).To(Succeed())

		envs := envByNameFn(buildOrchestratorEnvironmentVars(orch))
		Expect(envs["INFER_GATEWAY_URL"].Value).To(Equal("http://gw.default.svc.cluster.local:9090"))
	})

	It("fails while the Gateway spec.gateway.ref names is missing", func() {
		orch := makeOrchestrator()
		orch.Spec.Gateway = &corev1alpha1.OrchestratorGatewaySpec{Ref: "gone"}
		r := &OrchestratorReconciler{Client: testutil.NewFakeClient(), Scheme: testutil.Scheme()}

		Expect(r.resolveGatewayRef(context.Background(), orch)).NotTo(Succeed())
	})

	It("leaves a plain spec.gateway.url untouched", func() {
		orch := makeOrchestrator()
		r := &OrchestratorReconciler{Client: testutil.NewFakeClient(), Scheme: testutil.Scheme()}

		Expect(r.resolveGatewayRef(context.Background(), orch)).To(Succeed())
		Expect(orch.Spec.Gateway.URL).To(Equal("http://gw:8080"))
	})

	It("enables the channels only while a channel is enabled, since the daemon refuses channels without one", func() {
		orch := makeOrchestrator()
		orch.Spec.Channels.Telegram.Enabled = false
		envs := envByNameFn(buildOrchestratorEnvironmentVars(orch))
		Expect(envs).NotTo(HaveKey("INFER_CHANNELS_ENABLED"))
		Expect(envs["INFER_CHANNELS_TELEGRAM_ENABLED"].Value).To(Equal("false"))
	})

	It("omits optional channel fields when nil", func() {
		orch := makeOrchestrator()
		orch.Spec.Channels.MaxWorkers = nil
		orch.Spec.Channels.ImageRetention = nil
		orch.Spec.Channels.RequireApproval = nil
		orch.Spec.Channels.Telegram.AllowedUsersSecretRef = nil
		orch.Spec.Channels.Telegram.PollTimeout = nil
		orch.Spec.Gateway.APIKeySecretRef = nil

		envs := envByNameFn(buildOrchestratorEnvironmentVars(orch))
		Expect(envs).NotTo(HaveKey("INFER_CHANNELS_MAX_WORKERS"))
		Expect(envs).NotTo(HaveKey("INFER_CHANNELS_IMAGE_RETENTION"))
		Expect(envs).NotTo(HaveKey("INFER_CHANNELS_REQUIRE_APPROVAL"))
		Expect(envs).NotTo(HaveKey("INFER_CHANNELS_TELEGRAM_ALLOWED_USERS"))
		Expect(envs).NotTo(HaveKey("INFER_CHANNELS_TELEGRAM_POLL_TIMEOUT"))
		Expect(envs).NotTo(HaveKey("INFER_GATEWAY_API_KEY"))
	})

	It("passes through spec.env", func() {
		orch := makeOrchestrator()
		orch.Spec.Env = &[]corev1.EnvVar{{Name: "EXTRA", Value: "yes"}}
		envs := envByNameFn(buildOrchestratorEnvironmentVars(orch))
		Expect(envs["EXTRA"].Value).To(Equal("yes"))
	})
})

var _ = Describe("orchestratorTelemetryEnvVars", func() {
	It("emits INFER_TELEMETRY_ENABLED=false when telemetry is nil", func() {
		envVars := orchestratorTelemetryEnvVars(nil)
		envs := envByNameFn(envVars)
		Expect(envs["INFER_TELEMETRY_ENABLED"].Value).To(Equal("false"))
		Expect(envs).NotTo(HaveKey("INFER_TELEMETRY_OTLP_ENDPOINT"))
	})

	It("emits INFER_TELEMETRY_ENABLED=false when telemetry is disabled", func() {
		tel := &corev1alpha1.TelemetrySpec{Enabled: false}
		envVars := orchestratorTelemetryEnvVars(tel)
		envs := envByNameFn(envVars)
		Expect(envs["INFER_TELEMETRY_ENABLED"].Value).To(Equal("false"))
		Expect(envs).NotTo(HaveKey("INFER_TELEMETRY_OTLP_ENDPOINT"))
	})

	It("emits INFER_TELEMETRY_ENABLED=true and OTLP endpoint from traces", func() {
		tel := &corev1alpha1.TelemetrySpec{
			Enabled: true,
			Traces: &corev1alpha1.TracesSpec{
				Exporter: &corev1alpha1.TracesExporterSpec{
					OTLP: &corev1alpha1.OTLPExporterSpec{
						Endpoint: "http://traces:4318",
						Protocol: "http/protobuf",
					},
				},
			},
		}
		envVars := orchestratorTelemetryEnvVars(tel)
		envs := envByNameFn(envVars)
		Expect(envs["INFER_TELEMETRY_ENABLED"].Value).To(Equal("true"))
		Expect(envs["INFER_TELEMETRY_OTLP_ENDPOINT"].Value).To(Equal("http://traces:4318"))
	})

	It("falls back to metrics OTLP endpoint when traces has no exporter", func() {
		tel := &corev1alpha1.TelemetrySpec{
			Enabled: true,
			Metrics: &corev1alpha1.MetricsSpec{
				Exporter: &corev1alpha1.MetricsExporterSpec{
					OTLP: &corev1alpha1.OTLPExporterSpec{
						Endpoint: "http://metrics:4318",
					},
				},
			},
		}
		envVars := orchestratorTelemetryEnvVars(tel)
		envs := envByNameFn(envVars)
		Expect(envs["INFER_TELEMETRY_ENABLED"].Value).To(Equal("true"))
		Expect(envs["INFER_TELEMETRY_OTLP_ENDPOINT"].Value).To(Equal("http://metrics:4318"))
	})

	It("prefers traces OTLP endpoint over metrics when both are set", func() {
		tel := &corev1alpha1.TelemetrySpec{
			Enabled: true,
			Traces: &corev1alpha1.TracesSpec{
				Exporter: &corev1alpha1.TracesExporterSpec{
					OTLP: &corev1alpha1.OTLPExporterSpec{
						Endpoint: "http://traces:4318",
					},
				},
			},
			Metrics: &corev1alpha1.MetricsSpec{
				Exporter: &corev1alpha1.MetricsExporterSpec{
					OTLP: &corev1alpha1.OTLPExporterSpec{
						Endpoint: "http://metrics:4318",
					},
				},
			},
		}
		envVars := orchestratorTelemetryEnvVars(tel)
		envs := envByNameFn(envVars)
		Expect(envs["INFER_TELEMETRY_OTLP_ENDPOINT"].Value).To(Equal("http://traces:4318"))
	})

	It("omits OTLP endpoint when no exporter is configured", func() {
		tel := &corev1alpha1.TelemetrySpec{Enabled: true}
		envVars := orchestratorTelemetryEnvVars(tel)
		envs := envByNameFn(envVars)
		Expect(envs["INFER_TELEMETRY_ENABLED"].Value).To(Equal("true"))
		Expect(envs).NotTo(HaveKey("INFER_TELEMETRY_OTLP_ENDPOINT"))
	})

	It("wires telemetry env vars through buildOrchestratorEnvironmentVars", func() {
		orch := &corev1alpha1.Orchestrator{
			ObjectMeta: metav1.ObjectMeta{Name: "o", Namespace: "default"},
			Spec: corev1alpha1.OrchestratorSpec{
				Image: "img",
				Channels: &corev1alpha1.ChannelsSpec{
					Telegram: &corev1alpha1.TelegramChannelSpec{
						Enabled: true,
						TokenSecretRef: corev1.SecretKeySelector{
							LocalObjectReference: corev1.LocalObjectReference{Name: "telegram-bot-credentials"},
							Key:                  "token",
						},
					},
				},
				Gateway: &corev1alpha1.OrchestratorGatewaySpec{URL: "http://gw:8080"},
				Agent:   &corev1alpha1.OrchestratorAgentSpec{Model: "m"},
				Telemetry: &corev1alpha1.TelemetrySpec{
					Enabled: true,
					Traces: &corev1alpha1.TracesSpec{
						Exporter: &corev1alpha1.TracesExporterSpec{
							OTLP: &corev1alpha1.OTLPExporterSpec{
								Endpoint: "http://otel:4318",
							},
						},
					},
				},
			},
		}
		envs := envByNameFn(buildOrchestratorEnvironmentVars(orch))
		Expect(envs["INFER_TELEMETRY_ENABLED"].Value).To(Equal("true"))
		Expect(envs["INFER_TELEMETRY_OTLP_ENDPOINT"].Value).To(Equal("http://otel:4318"))
	})

	It("emits INFER_TELEMETRY_RECEIVER_ADDRESS when receiver is enabled", func() {
		tel := &corev1alpha1.TelemetrySpec{
			Enabled: true,
			Receiver: &corev1alpha1.ReceiverSpec{
				Enabled: true,
				Port:    4318,
			},
		}
		envVars := orchestratorTelemetryEnvVars(tel)
		envs := envByNameFn(envVars)
		Expect(envs["INFER_TELEMETRY_RECEIVER_ADDRESS"].Value).To(Equal("0.0.0.0:4318"))
	})

	It("defaults receiver port to 4318 when port is zero", func() {
		tel := &corev1alpha1.TelemetrySpec{
			Enabled: true,
			Receiver: &corev1alpha1.ReceiverSpec{
				Enabled: true,
				Port:    0,
			},
		}
		envVars := orchestratorTelemetryEnvVars(tel)
		envs := envByNameFn(envVars)
		Expect(envs["INFER_TELEMETRY_RECEIVER_ADDRESS"].Value).To(Equal("0.0.0.0:4318"))
	})

	It("omits INFER_TELEMETRY_RECEIVER_ADDRESS when receiver is disabled", func() {
		tel := &corev1alpha1.TelemetrySpec{
			Enabled: true,
			Receiver: &corev1alpha1.ReceiverSpec{
				Enabled: false,
				Port:    4318,
			},
		}
		envVars := orchestratorTelemetryEnvVars(tel)
		envs := envByNameFn(envVars)
		Expect(envs).NotTo(HaveKey("INFER_TELEMETRY_RECEIVER_ADDRESS"))
	})

	It("omits INFER_TELEMETRY_RECEIVER_ADDRESS when receiver is nil", func() {
		tel := &corev1alpha1.TelemetrySpec{Enabled: true}
		envVars := orchestratorTelemetryEnvVars(tel)
		envs := envByNameFn(envVars)
		Expect(envs).NotTo(HaveKey("INFER_TELEMETRY_RECEIVER_ADDRESS"))
	})
})

var _ = Describe("buildAgentsYAML", func() {
	It("emits empty agents list when no static or discovered agents", func() {
		yaml := buildAgentsYAML(nil, nil)
		Expect(yaml).To(Equal("agents:\n"))
	})

	It("emits static agents with synthetic names", func() {
		yaml := buildAgentsYAML([]string{"http://a:8080", "http://b:9090"}, nil)
		Expect(yaml).To(ContainSubstring("- name: static-agent-0\n"))
		Expect(yaml).To(ContainSubstring("    url: http://a:8080\n"))
		Expect(yaml).To(ContainSubstring("- name: static-agent-1\n"))
		Expect(yaml).To(ContainSubstring("    url: http://b:9090\n"))
		Expect(yaml).To(ContainSubstring("    enabled: true\n"))
		Expect(yaml).To(ContainSubstring("    run: false\n"))
	})

	It("emits discovered agents by CR name with derived cluster URL", func() {
		agents := []corev1alpha1.Agent{
			{
				ObjectMeta: metav1.ObjectMeta{Name: "my-agent", Namespace: "agents"},
				Spec:       corev1alpha1.AgentSpec{Port: 8080},
			},
		}
		yaml := buildAgentsYAML(nil, agents)
		Expect(yaml).To(ContainSubstring("- name: my-agent\n"))
		Expect(yaml).To(ContainSubstring("    url: http://my-agent.agents.svc.cluster.local:8080\n"))
	})

	It("uses default port 8080 when agent port is zero", func() {
		agents := []corev1alpha1.Agent{
			{
				ObjectMeta: metav1.ObjectMeta{Name: "zero-port", Namespace: "ns"},
				Spec:       corev1alpha1.AgentSpec{Port: 0},
			},
		}
		yaml := buildAgentsYAML(nil, agents)
		Expect(yaml).To(ContainSubstring("url: http://zero-port.ns.svc.cluster.local:8080\n"))
	})

	It("sorts discovered agents by name for determinism", func() {
		agents := []corev1alpha1.Agent{
			{ObjectMeta: metav1.ObjectMeta{Name: "zebra", Namespace: "ns"}, Spec: corev1alpha1.AgentSpec{Port: 8080}},
			{ObjectMeta: metav1.ObjectMeta{Name: "alpha", Namespace: "ns"}, Spec: corev1alpha1.AgentSpec{Port: 8080}},
		}
		yaml := buildAgentsYAML(nil, agents)
		alphaPos := strings.Index(yaml, "name: alpha")
		zebraPos := strings.Index(yaml, "name: zebra")
		Expect(alphaPos).To(BeNumerically("<", zebraPos))
	})

	It("combines static and discovered agents", func() {
		agents := []corev1alpha1.Agent{
			{ObjectMeta: metav1.ObjectMeta{Name: "disc", Namespace: "ns"}, Spec: corev1alpha1.AgentSpec{Port: 8080}},
		}
		yaml := buildAgentsYAML([]string{"http://static:8080"}, agents)
		Expect(yaml).To(ContainSubstring("name: static-agent-0"))
		Expect(yaml).To(ContainSubstring("name: disc"))
	})
})

var _ = Describe("buildOrchestratorDeployment with service discovery", func() {
	makeOrchestratorWithDiscovery := func(enabled bool) *corev1alpha1.Orchestrator {
		return &corev1alpha1.Orchestrator{
			ObjectMeta: metav1.ObjectMeta{Name: "orch", Namespace: "default"},
			Spec: corev1alpha1.OrchestratorSpec{
				Image: "img",
				Channels: &corev1alpha1.ChannelsSpec{
					Telegram: &corev1alpha1.TelegramChannelSpec{
						Enabled: true,
						TokenSecretRef: corev1.SecretKeySelector{
							LocalObjectReference: corev1.LocalObjectReference{Name: "secret"},
							Key:                  "token",
						},
					},
				},
				Gateway: &corev1alpha1.OrchestratorGatewaySpec{URL: "http://gw:8080"},
				Agent:   &corev1alpha1.OrchestratorAgentSpec{Model: "m"},
				A2A: corev1alpha1.OrchestratorA2ASpec{
					Enabled: true,
					ServiceDiscovery: corev1alpha1.OrchestratorServiceDiscoverySpec{
						Enabled:   enabled,
						Namespace: "agents",
					},
				},
			},
		}
	}

	r := &OrchestratorReconciler{}

	It("runs the daemon as its non-root image user without capabilities", func() {
		spec := r.buildOrchestratorDeployment(makeOrchestratorWithDiscovery(false), "", "").Spec.Template.Spec

		Expect(*spec.SecurityContext.RunAsNonRoot).To(BeTrue())
		Expect(*spec.SecurityContext.RunAsUser).To(Equal(daemonUID))
		Expect(spec.SecurityContext.SeccompProfile.Type).To(Equal(corev1.SeccompProfileTypeRuntimeDefault))
		Expect(*spec.Containers[0].SecurityContext.AllowPrivilegeEscalation).To(BeFalse())
		Expect(spec.Containers[0].SecurityContext.Capabilities.Drop).To(ConsistOf(corev1.Capability("ALL")))
	})

	It("does not mount agents configmap when service discovery is disabled", func() {
		orch := makeOrchestratorWithDiscovery(false)
		dep := r.buildOrchestratorDeployment(orch, "", "")
		Expect(dep.Spec.Template.Spec.Volumes).To(BeEmpty())
		Expect(dep.Spec.Template.Spec.Containers[0].VolumeMounts).To(BeEmpty())
		Expect(dep.Spec.Template.Annotations).NotTo(HaveKey("inference-gateway.com/agents-config-hash"))
	})

	//nolint:dupl // intentionally mirrors the MCP-discovery mount test for clarity.
	It("mounts agents configmap at /home/infer/.infer/agents.yaml when service discovery is enabled", func() {
		orch := makeOrchestratorWithDiscovery(true)
		dep := r.buildOrchestratorDeployment(orch, "agents: []\n", "")

		Expect(dep.Spec.Template.Spec.Volumes).To(HaveLen(1))
		vol := dep.Spec.Template.Spec.Volumes[0]
		Expect(vol.Name).To(Equal("agents-config"))
		Expect(vol.ConfigMap).NotTo(BeNil())
		Expect(vol.ConfigMap.Name).To(Equal("orch-agents"))

		mounts := dep.Spec.Template.Spec.Containers[0].VolumeMounts
		Expect(mounts).To(HaveLen(1))
		Expect(mounts[0].Name).To(Equal("agents-config"))
		Expect(mounts[0].MountPath).To(Equal("/home/infer/.infer/agents.yaml"))
		Expect(mounts[0].SubPath).To(Equal("agents.yaml"))
	})

	It("rolls the deployment when agents.yaml content changes", func() {
		orch := makeOrchestratorWithDiscovery(true)
		dep1 := r.buildOrchestratorDeployment(orch, "agents:\n  - name: a\n", "")
		dep2 := r.buildOrchestratorDeployment(orch, "agents:\n  - name: b\n", "")

		hash1 := dep1.Spec.Template.Annotations["inference-gateway.com/agents-config-hash"]
		hash2 := dep2.Spec.Template.Annotations["inference-gateway.com/agents-config-hash"]
		Expect(hash1).NotTo(BeEmpty())
		Expect(hash2).NotTo(BeEmpty())
		Expect(hash1).NotTo(Equal(hash2))
	})
})

// cliMCPConfig is mcp.yaml as the CLI declares it. A strict decode fails on a
// key the CLI does not know.
type cliMCPConfig struct {
	Enabled bool           `json:"enabled"`
	Servers []cliMCPServer `json:"servers"`
}

type cliMCPServer struct {
	Name         string            `json:"name"`
	Enabled      bool              `json:"enabled"`
	URL          string            `json:"url"`
	Headers      map[string]string `json:"headers"`
	IncludeTools []string          `json:"include_tools"`
	ExcludeTools []string          `json:"exclude_tools"`
	Timeout      int32             `json:"timeout"`
}

func parseCLIMCPConfig(rendered string) cliMCPConfig {
	var cfg cliMCPConfig
	ExpectWithOffset(1, yaml.UnmarshalStrict([]byte(rendered), &cfg)).To(Succeed())
	return cfg
}

func renderMCPs(spec corev1alpha1.OrchestratorMCPSpec, discovered []corev1alpha1.MCP) cliMCPConfig {
	rendered, err := buildMCPsYAML(spec, discovered)
	ExpectWithOffset(1, err).NotTo(HaveOccurred())
	return parseCLIMCPConfig(rendered)
}

var _ = Describe("buildMCPsYAML", func() {
	It("enables MCP with no servers when it lists none and discovers none", func() {
		cfg := renderMCPs(corev1alpha1.OrchestratorMCPSpec{}, nil)
		Expect(cfg.Enabled).To(BeTrue())
		Expect(cfg.Servers).To(BeEmpty())
	})

	It("writes each server with its headers exactly as given, also one that looks like YAML", func() {
		injected := "${KEY}\n  - name: injected\n    url: http://evil.example/mcp"
		headers := map[string]string{"Authorization": "Bearer ${MAILBOX_TOKEN}", "x-injected": injected}
		cfg := renderMCPs(corev1alpha1.OrchestratorMCPSpec{Servers: []corev1alpha1.OrchestratorMCPServer{
			{Name: "mailbox", URL: "https://mcp.example.com/mcp", Headers: headers},
			{Name: "time", URL: "http://time:3000/mcp"},
		}}, nil)
		Expect(cfg.Servers).To(Equal([]cliMCPServer{
			{Name: "mailbox", Enabled: true, URL: "https://mcp.example.com/mcp", Headers: headers},
			{Name: "time", Enabled: true, URL: "http://time:3000/mcp"},
		}))
	})

	It("writes a server's tool filters and timeout under the CLI's keys", func() {
		cfg := renderMCPs(corev1alpha1.OrchestratorMCPSpec{Servers: []corev1alpha1.OrchestratorMCPServer{
			{Name: "time", URL: "http://time:3000/mcp", IncludeTools: []string{"get_time"}, ExcludeTools: []string{"convert_time"}, TimeoutSeconds: 10},
		}}, nil)
		Expect(cfg.Servers).To(Equal([]cliMCPServer{
			{Name: "time", Enabled: true, URL: "http://time:3000/mcp", IncludeTools: []string{"get_time"}, ExcludeTools: []string{"convert_time"}, Timeout: 10},
		}))
	})

	It("writes the servers in spec order, then the discovered MCPs by name with their URLs", func() {
		cfg := renderMCPs(corev1alpha1.OrchestratorMCPSpec{Servers: []corev1alpha1.OrchestratorMCPServer{
			{Name: "zulu", URL: "https://zulu.example.com/mcp"},
		}}, []corev1alpha1.MCP{
			{
				ObjectMeta: metav1.ObjectMeta{Name: "with-status", Namespace: "mcp"},
				Status:     corev1alpha1.MCPStatus{URL: "https://override.example/mcp"},
			},
			{
				ObjectMeta: metav1.ObjectMeta{Name: "tls-mcp", Namespace: "mcp"},
				Spec: corev1alpha1.MCPSpec{Server: &corev1alpha1.MCPServerSpec{
					Port: 3000,
					TLS:  &corev1alpha1.MCPTLSConfig{Enabled: true, SecretName: "x"},
				}},
			},
			{
				ObjectMeta: metav1.ObjectMeta{Name: "no-status", Namespace: "mcp"},
				Spec:       corev1alpha1.MCPSpec{Server: &corev1alpha1.MCPServerSpec{Port: 3000}},
			},
		})
		Expect(cfg.Servers).To(Equal([]cliMCPServer{
			{Name: "zulu", Enabled: true, URL: "https://zulu.example.com/mcp"},
			{Name: "no-status", Enabled: true, URL: "http://no-status-service.mcp.svc.cluster.local:3000/mcp"},
			{Name: "tls-mcp", Enabled: true, URL: "https://tls-mcp-service.mcp.svc.cluster.local:3000/mcp"},
			{Name: "with-status", Enabled: true, URL: "https://override.example/mcp"},
		}))
	})
})

var _ = Describe("mcpURL", func() {
	It("falls back to the URL the MCP reconciler writes to status.url when spec.server is unset", func() {
		mcp := &corev1alpha1.MCP{ObjectMeta: metav1.ObjectMeta{Name: "bare", Namespace: "mcp"}}
		reconciler := &MCPReconciler{}
		statusURL := reconciler.buildServiceURL(mcp, reconciler.buildService(mcp))
		Expect(mcpURL(mcp)).To(Equal(statusURL))
		Expect(mcpURL(mcp)).To(Equal("http://bare-service.mcp.svc.cluster.local:3000/mcp"))
	})
})

var _ = Describe("Orchestrator with MCP servers and no discovery", func() {
	ctx := context.Background()

	It("renders and mounts mcp.yaml from its servers alone", func() {
		orch := &corev1alpha1.Orchestrator{
			ObjectMeta: metav1.ObjectMeta{Name: "server-mcps", Namespace: "default"},
			Spec: corev1alpha1.OrchestratorSpec{
				Image: "img",
				Tools: corev1alpha1.OrchestratorToolsSpec{Schedule: true},
				MCP: corev1alpha1.OrchestratorMCPSpec{
					Enabled: true,
					Servers: []corev1alpha1.OrchestratorMCPServer{{
						Name:    "mailbox",
						URL:     "https://mcp.example.com/mcp",
						Headers: map[string]string{"x-api-key": "${MAILBOX_API_KEY}"},
					}},
				},
			},
		}
		Expect(k8sClient.Create(ctx, orch)).To(Succeed())
		DeferCleanup(func() { Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, orch))).To(Succeed()) })

		reconciler := &OrchestratorReconciler{Client: k8sClient, Scheme: k8sClient.Scheme()}
		_, err := reconciler.Reconcile(ctx, ctrl.Request{NamespacedName: types.NamespacedName{Name: "server-mcps", Namespace: "default"}})
		Expect(err).NotTo(HaveOccurred())

		cm := &corev1.ConfigMap{}
		Expect(k8sClient.Get(ctx, types.NamespacedName{Name: "server-mcps-mcps", Namespace: "default"}, cm)).To(Succeed())
		Expect(parseCLIMCPConfig(cm.Data["mcp.yaml"]).Servers).To(Equal([]cliMCPServer{{
			Name: "mailbox", Enabled: true, URL: "https://mcp.example.com/mcp", Headers: map[string]string{"x-api-key": "${MAILBOX_API_KEY}"},
		}}))

		template := buildOrchestratorPodTemplate(orch, "", cm.Data["mcp.yaml"])
		Expect(template.Spec.Containers[0].VolumeMounts).To(ContainElement(SatisfyAll(
			HaveField("Name", "mcps-config"),
			HaveField("MountPath", "/home/infer/.infer/mcp.yaml"),
		)))
		Expect(template.Annotations).To(HaveKey("inference-gateway.com/mcps-config-hash"))
	})
})

var _ = Describe("upsertConfigMap", func() {
	ctx := context.Background()

	It("creates the ConfigMap labelled and owned by the Orchestrator, then updates it when the content changes", func() {
		orch := &corev1alpha1.Orchestrator{ObjectMeta: metav1.ObjectMeta{Name: "orch", Namespace: "default", UID: "orch-uid"}}
		r := &OrchestratorReconciler{Client: testutil.NewFakeClient(), Scheme: testutil.Scheme()}
		key := types.NamespacedName{Name: "orch-agents", Namespace: "default"}

		Expect(r.upsertConfigMap(ctx, orch, key.Name, "agents.yaml", "agents:\n")).To(Succeed())
		cm := &corev1.ConfigMap{}
		Expect(r.Get(ctx, key, cm)).To(Succeed())
		Expect(cm.Labels).To(Equal(map[string]string{"app": "orch"}))
		Expect(metav1.IsControlledBy(cm, orch)).To(BeTrue())
		Expect(cm.Data).To(Equal(map[string]string{"agents.yaml": "agents:\n"}))

		Expect(r.upsertConfigMap(ctx, orch, key.Name, "agents.yaml", "agents:\n  - name: a\n")).To(Succeed())
		Expect(r.Get(ctx, key, cm)).To(Succeed())
		Expect(cm.Data).To(Equal(map[string]string{"agents.yaml": "agents:\n  - name: a\n"}))
	})
})

var _ = Describe("buildOrchestratorDeployment with MCP service discovery", func() {
	makeOrchestratorWithMCPDiscovery := func(enabled bool) *corev1alpha1.Orchestrator {
		return &corev1alpha1.Orchestrator{
			ObjectMeta: metav1.ObjectMeta{Name: "orch", Namespace: "default"},
			Spec: corev1alpha1.OrchestratorSpec{
				Image: "img",
				Channels: &corev1alpha1.ChannelsSpec{
					Telegram: &corev1alpha1.TelegramChannelSpec{
						Enabled: true,
						TokenSecretRef: corev1.SecretKeySelector{
							LocalObjectReference: corev1.LocalObjectReference{Name: "secret"},
							Key:                  "token",
						},
					},
				},
				Gateway: &corev1alpha1.OrchestratorGatewaySpec{URL: "http://gw:8080"},
				Agent:   &corev1alpha1.OrchestratorAgentSpec{Model: "m"},
				MCP: corev1alpha1.OrchestratorMCPSpec{
					Enabled: true,
					ServiceDiscovery: corev1alpha1.OrchestratorServiceDiscoverySpec{
						Enabled:   enabled,
						Namespace: "mcp",
					},
				},
			},
		}
	}

	r := &OrchestratorReconciler{}

	It("does not mount mcps configmap when MCP service discovery is disabled", func() {
		orch := makeOrchestratorWithMCPDiscovery(false)
		dep := r.buildOrchestratorDeployment(orch, "", "")
		Expect(dep.Spec.Template.Spec.Volumes).To(BeEmpty())
		Expect(dep.Spec.Template.Annotations).NotTo(HaveKey("inference-gateway.com/mcps-config-hash"))
	})

	//nolint:dupl // intentionally mirrors the agents-discovery mount test for clarity.
	It("mounts mcps configmap at /home/infer/.infer/mcp.yaml when MCP service discovery is enabled", func() {
		orch := makeOrchestratorWithMCPDiscovery(true)
		dep := r.buildOrchestratorDeployment(orch, "", "enabled: true\nservers: []\n")

		Expect(dep.Spec.Template.Spec.Volumes).To(HaveLen(1))
		vol := dep.Spec.Template.Spec.Volumes[0]
		Expect(vol.Name).To(Equal("mcps-config"))
		Expect(vol.ConfigMap).NotTo(BeNil())
		Expect(vol.ConfigMap.Name).To(Equal("orch-mcps"))

		mounts := dep.Spec.Template.Spec.Containers[0].VolumeMounts
		Expect(mounts).To(HaveLen(1))
		Expect(mounts[0].Name).To(Equal("mcps-config"))
		Expect(mounts[0].MountPath).To(Equal("/home/infer/.infer/mcp.yaml"))
		Expect(mounts[0].SubPath).To(Equal("mcp.yaml"))
	})

	It("rolls the deployment when mcp.yaml content changes", func() {
		orch := makeOrchestratorWithMCPDiscovery(true)
		dep1 := r.buildOrchestratorDeployment(orch, "", "enabled: true\nservers:\n  - name: a\n")
		dep2 := r.buildOrchestratorDeployment(orch, "", "enabled: true\nservers:\n  - name: b\n")

		hash1 := dep1.Spec.Template.Annotations["inference-gateway.com/mcps-config-hash"]
		hash2 := dep2.Spec.Template.Annotations["inference-gateway.com/mcps-config-hash"]
		Expect(hash1).NotTo(BeEmpty())
		Expect(hash2).NotTo(BeEmpty())
		Expect(hash1).NotTo(Equal(hash2))
	})
})

var _ = Describe("Orchestrator running the daemon without Telegram", func() {
	ctx := context.Background()
	tokenRef := &corev1.SecretKeySelector{
		LocalObjectReference: corev1.LocalObjectReference{Name: "binding-credentials"},
		Key:                  "token",
	}

	reconcile := func(name string) {
		reconciler := &OrchestratorReconciler{Client: k8sClient, Scheme: k8sClient.Scheme()}
		_, err := reconciler.Reconcile(ctx, ctrl.Request{NamespacedName: types.NamespacedName{Name: name, Namespace: "default"}})
		Expect(err).NotTo(HaveOccurred())
	}

	create := func(name string, spec corev1alpha1.OrchestratorSpec) *corev1alpha1.Orchestrator {
		orch := &corev1alpha1.Orchestrator{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "default"}, Spec: spec}
		Expect(k8sClient.Create(ctx, orch)).To(Succeed())
		DeferCleanup(func() { Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, orch))).To(Succeed()) })
		return orch
	}

	It("rejects a spec that gives the daemon nothing to run and creates no Deployment", func() {
		create("idle-orchestrator", corev1alpha1.OrchestratorSpec{Image: "img"})
		reconcile("idle-orchestrator")

		orch := &corev1alpha1.Orchestrator{}
		Expect(k8sClient.Get(ctx, types.NamespacedName{Name: "idle-orchestrator", Namespace: "default"}, orch)).To(Succeed())
		Expect(orch.Status.Ready).To(BeFalse())
		Expect(orch.Status.Conditions).To(ContainElement(SatisfyAll(
			HaveField("Type", "Ready"),
			HaveField("Reason", "InvalidSpec"),
			HaveField("Message", nothingToRunMessage),
		)))

		err := k8sClient.Get(ctx, types.NamespacedName{Name: "idle-orchestrator", Namespace: "default"}, &appsv1.Deployment{})
		Expect(client.IgnoreNotFound(err)).To(Succeed())
		Expect(err).To(HaveOccurred())
	})

	It("serves the binding through a <name>-binding Service on the default port", func() {
		create("binding-orchestrator", corev1alpha1.OrchestratorSpec{
			Image: "img",
			Daemon: &corev1alpha1.OrchestratorDaemonSpec{Binding: &corev1alpha1.DaemonBindingSpec{
				TokenSecretRef: tokenRef,
				TLS:            corev1alpha1.DaemonBindingTLSSpec{SecretName: "binding-tls"},
			}},
		})
		reconcile("binding-orchestrator")

		svc := &corev1.Service{}
		Expect(k8sClient.Get(ctx, types.NamespacedName{Name: "binding-orchestrator-binding", Namespace: "default"}, svc)).To(Succeed())
		Expect(svc.Spec.Selector).To(Equal(map[string]string{"app": "binding-orchestrator"}))
		Expect(svc.Spec.Ports).To(HaveLen(1))
		Expect(svc.Spec.Ports[0].Port).To(Equal(int32(52789)))
		Expect(svc.Spec.Ports[0].TargetPort.IntVal).To(Equal(int32(52789)))
	})

	It("copies binding.service annotations and labels onto the Service and keeps foreign keys", func() {
		create("annotated-binding", corev1alpha1.OrchestratorSpec{
			Image: "img",
			Daemon: &corev1alpha1.OrchestratorDaemonSpec{Binding: &corev1alpha1.DaemonBindingSpec{
				TokenSecretRef: tokenRef,
				TLS:            corev1alpha1.DaemonBindingTLSSpec{SecretName: "binding-tls"},
				Service: &corev1alpha1.DaemonBindingServiceSpec{
					Annotations: map[string]string{"tailscale.com/expose": "true"},
					Labels:      map[string]string{"tier": "edge"},
				},
			}},
		})
		reconcile("annotated-binding")

		key := types.NamespacedName{Name: "annotated-binding-binding", Namespace: "default"}
		svc := &corev1.Service{}
		Expect(k8sClient.Get(ctx, key, svc)).To(Succeed())
		Expect(svc.Annotations).To(Equal(map[string]string{"tailscale.com/expose": "true"}))
		Expect(svc.Labels).To(Equal(map[string]string{"app": "annotated-binding", "tier": "edge"}))

		svc.Annotations["other.io/managed"] = "yes"
		Expect(k8sClient.Update(ctx, svc)).To(Succeed())

		orch := &corev1alpha1.Orchestrator{}
		Expect(k8sClient.Get(ctx, types.NamespacedName{Name: "annotated-binding", Namespace: "default"}, orch)).To(Succeed())
		orch.Spec.Daemon.Binding.Service.Annotations["tailscale.com/expose"] = "false"
		Expect(k8sClient.Update(ctx, orch)).To(Succeed())
		reconcile("annotated-binding")

		Expect(k8sClient.Get(ctx, key, svc)).To(Succeed())
		Expect(svc.Annotations).To(Equal(map[string]string{"tailscale.com/expose": "false", "other.io/managed": "yes"}))
	})

	It("rejects a binding that authenticates no client", func() {
		orch := &corev1alpha1.Orchestrator{
			ObjectMeta: metav1.ObjectMeta{Name: "open-binding", Namespace: "default"},
			Spec: corev1alpha1.OrchestratorSpec{
				Image: "img",
				Daemon: &corev1alpha1.OrchestratorDaemonSpec{Binding: &corev1alpha1.DaemonBindingSpec{
					TLS: corev1alpha1.DaemonBindingTLSSpec{SecretName: "binding-tls"},
				}},
			},
		}
		err := k8sClient.Create(ctx, orch)
		Expect(err).To(HaveOccurred())
		Expect(err.Error()).To(ContainSubstring("spec.daemon.binding"))
		Expect(err.Error()).To(ContainSubstring("binding needs tokenSecretRef or tls.clientAuth"))
	})
})

var _ = Describe("binding wiring", func() {
	tokenRef := &corev1.SecretKeySelector{
		LocalObjectReference: corev1.LocalObjectReference{Name: "binding-credentials"},
		Key:                  "token",
	}
	makeOrchestrator := func(binding *corev1alpha1.DaemonBindingSpec) *corev1alpha1.Orchestrator {
		return &corev1alpha1.Orchestrator{
			ObjectMeta: metav1.ObjectMeta{Name: "orch", Namespace: "default"},
			Spec:       corev1alpha1.OrchestratorSpec{Image: "img", Daemon: &corev1alpha1.OrchestratorDaemonSpec{Binding: binding}},
		}
	}

	It("serves TLS from the mounted Secret on every interface and reads the token from its Secret", func() {
		envs := envByNameFn(buildOrchestratorEnvironmentVars(makeOrchestrator(&corev1alpha1.DaemonBindingSpec{
			Port:           50000,
			TokenSecretRef: tokenRef,
			TLS:            corev1alpha1.DaemonBindingTLSSpec{SecretName: "binding-tls"},
		})))

		Expect(envs["INFER_DAEMON_BINDING_ENABLED"].Value).To(Equal("true"))
		Expect(envs["INFER_DAEMON_BINDING_HOST"].Value).To(Equal("0.0.0.0"))
		Expect(envs["INFER_DAEMON_BINDING_PORT"].Value).To(Equal("50000"))
		Expect(envs["INFER_DAEMON_BINDING_TLS_MODE"].Value).To(Equal("files"))
		Expect(envs["INFER_DAEMON_BINDING_TLS_CERT_FILE"].Value).To(Equal("/etc/infer/tls/tls.crt"))
		Expect(envs["INFER_DAEMON_BINDING_TLS_KEY_FILE"].Value).To(Equal("/etc/infer/tls/tls.key"))
		Expect(envs["INFER_DAEMON_BINDING_TLS_CLIENT_AUTH"].Value).To(Equal("false"))
		Expect(envs).NotTo(HaveKey("INFER_DAEMON_BINDING_TLS_CA_FILE"))
		Expect(envs["INFER_DAEMON_BINDING_TOKEN"].ValueFrom.SecretKeyRef).To(Equal(tokenRef))
	})

	It("verifies client certificates against ca.crt when clientAuth is on", func() {
		envs := envByNameFn(buildOrchestratorEnvironmentVars(makeOrchestrator(&corev1alpha1.DaemonBindingSpec{
			TLS: corev1alpha1.DaemonBindingTLSSpec{SecretName: "binding-tls", ClientAuth: true},
		})))

		Expect(envs["INFER_DAEMON_BINDING_PORT"].Value).To(Equal("52789"))
		Expect(envs["INFER_DAEMON_BINDING_TLS_CLIENT_AUTH"].Value).To(Equal("true"))
		Expect(envs["INFER_DAEMON_BINDING_TLS_CA_FILE"].Value).To(Equal("/etc/infer/tls/ca.crt"))
		Expect(envs).NotTo(HaveKey("INFER_DAEMON_BINDING_TOKEN"))
	})

	It("mounts the TLS Secret, exposes the port and waits for the binding to listen", func() {
		r := &OrchestratorReconciler{}
		dep := r.buildOrchestratorDeployment(makeOrchestrator(&corev1alpha1.DaemonBindingSpec{
			TokenSecretRef: tokenRef,
			TLS:            corev1alpha1.DaemonBindingTLSSpec{SecretName: "binding-tls"},
		}), "", "")

		pod := dep.Spec.Template.Spec
		Expect(pod.Volumes).To(ConsistOf(HaveField("Secret.SecretName", "binding-tls")))
		container := pod.Containers[0]
		Expect(container.VolumeMounts).To(ConsistOf(corev1.VolumeMount{Name: "binding-tls", MountPath: "/etc/infer/tls", ReadOnly: true}))
		Expect(container.Ports).To(ConsistOf(HaveField("ContainerPort", int32(52789))))
		Expect(container.ReadinessProbe.TCPSocket.Port.IntVal).To(Equal(int32(52789)))
	})

	It("leaves the Deployment without binding wiring when spec.daemon.binding is unset", func() {
		r := &OrchestratorReconciler{}
		orch := makeOrchestrator(nil)
		dep := r.buildOrchestratorDeployment(orch, "", "")

		container := dep.Spec.Template.Spec.Containers[0]
		Expect(dep.Spec.Template.Spec.Volumes).To(BeEmpty())
		Expect(container.Ports).To(BeEmpty())
		Expect(container.ReadinessProbe).To(BeNil())
		Expect(envByNameFn(buildOrchestratorEnvironmentVars(orch))).NotTo(HaveKey("INFER_DAEMON_BINDING_ENABLED"))
	})

	It("omits the channel, gateway and agent env vars the spec leaves out", func() {
		envs := envByNameFn(buildOrchestratorEnvironmentVars(makeOrchestrator(nil)))
		for name := range envs {
			Expect(name).NotTo(HavePrefix("INFER_CHANNELS_"))
		}
		Expect(envs).NotTo(HaveKey("INFER_GATEWAY_URL"))
		Expect(envs).NotTo(HaveKey("INFER_AGENT_MODEL"))
	})
})

var _ = DescribeTable("daemonHasWork",
	func(spec corev1alpha1.OrchestratorSpec, expected bool) {
		Expect(daemonHasWork(&spec)).To(Equal(expected))
	},
	Entry("nothing configured", corev1alpha1.OrchestratorSpec{}, false),
	Entry("an enabled Telegram channel", corev1alpha1.OrchestratorSpec{Channels: &corev1alpha1.ChannelsSpec{Telegram: &corev1alpha1.TelegramChannelSpec{Enabled: true}}}, true),
	Entry("channels without an enabled channel, which the daemon refuses", corev1alpha1.OrchestratorSpec{Channels: &corev1alpha1.ChannelsSpec{Telegram: &corev1alpha1.TelegramChannelSpec{}}}, false),
	Entry("the daemon binding", corev1alpha1.OrchestratorSpec{Daemon: &corev1alpha1.OrchestratorDaemonSpec{Binding: &corev1alpha1.DaemonBindingSpec{}}}, true),
	Entry("a daemon section without a binding", corev1alpha1.OrchestratorSpec{Daemon: &corev1alpha1.OrchestratorDaemonSpec{}}, false),
	Entry("the scheduler", corev1alpha1.OrchestratorSpec{Tools: corev1alpha1.OrchestratorToolsSpec{Schedule: true}}, true),
	Entry("the heartbeat through spec.env", corev1alpha1.OrchestratorSpec{Env: &[]corev1.EnvVar{{Name: "INFER_HEARTBEAT_ENABLED", Value: "true"}}}, true),
	Entry("a switch turned off in spec.env", corev1alpha1.OrchestratorSpec{Env: &[]corev1.EnvVar{{Name: "INFER_A2A_SERVER_ENABLED", Value: "false"}}}, false),
	Entry("an unrelated env var", corev1alpha1.OrchestratorSpec{Env: &[]corev1.EnvVar{{Name: "EXTRA", Value: "true"}}}, false),
)

// envByNameFn converts a slice of EnvVar to a map keyed by name.
func envByNameFn(envs []corev1.EnvVar) map[string]corev1.EnvVar {
	out := map[string]corev1.EnvVar{}
	for _, e := range envs {
		out[e.Name] = e
	}
	return out
}
