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
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	. "github.com/onsi/gomega/gstruct"

	appsv1 "k8s.io/api/apps/v1"
	autoscalingv2 "k8s.io/api/autoscaling/v2"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	types "k8s.io/apimachinery/pkg/types"
	intstr "k8s.io/apimachinery/pkg/util/intstr"
	client "sigs.k8s.io/controller-runtime/pkg/client"
	reconcile "sigs.k8s.io/controller-runtime/pkg/reconcile"
	gwapiv1 "sigs.k8s.io/gateway-api/apis/v1"

	corev1alpha1 "github.com/inference-gateway/operator/api/v1alpha1"
	testutil "github.com/inference-gateway/operator/internal/controller/testutil"
)

// newFakeMCPClient builds a controller-runtime fake client with the v1alpha1 scheme
// registered and the given MCP objects pre-loaded - for use in non-envtest unit tests
// that exercise reconciler helpers in isolation.
func newFakeMCPClient(objs ...client.Object) client.Client {
	return testutil.NewFakeClient(objs...)
}

// gatewayTestScheme is a runtime.Scheme prebuilt with the project APIs registered,
// used to satisfy `Scheme` on reconcilers under unit tests.
var gatewayTestScheme = testutil.Scheme()

func checkGatewayDeploymentEnvVars(ctx context.Context, k8sClient client.Client, gateway *corev1alpha1.Gateway, expectedEnvVars, notExpectedEnvVars []corev1.EnvVar, timeout time.Duration, interval time.Duration) {
	gatewayLookupKey := types.NamespacedName{Name: gateway.Name, Namespace: gateway.Namespace}
	createdGateway := &corev1alpha1.Gateway{}

	Eventually(func() bool {
		err := k8sClient.Get(ctx, gatewayLookupKey, createdGateway)
		return err == nil
	}, timeout, interval).Should(BeTrue())

	gatewayReconciler := &GatewayReconciler{
		Client: k8sClient,
		Scheme: k8sClient.Scheme(),
	}

	Eventually(func() error {
		_, err := gatewayReconciler.Reconcile(ctx, reconcile.Request{
			NamespacedName: gatewayLookupKey,
		})
		return err
	}, timeout, interval).Should(Succeed())

	deploymentName := types.NamespacedName{
		Name:      gateway.Name,
		Namespace: gateway.Namespace,
	}
	createdDeployment := &appsv1.Deployment{}
	Eventually(func() bool {
		err := k8sClient.Get(ctx, deploymentName, createdDeployment)
		return err == nil
	}, timeout, interval).Should(BeTrue())

	containers := createdDeployment.Spec.Template.Spec.Containers
	Expect(containers).To(HaveLen(1))
	envVars := containers[0].Env

	for _, expected := range expectedEnvVars {
		Expect(envVars).To(ContainElement(expected))
	}

	for _, notExpected := range notExpectedEnvVars {
		Expect(envVars).NotTo(ContainElement(notExpected))
	}

	Expect(k8sClient.Delete(ctx, gateway)).Should(Succeed())
}

var _ = Describe("Gateway controller", func() {
	Context("When reconciling a Gateway resource", func() {
		const (
			GatewayName      = "test-gateway"
			GatewayNamespace = "default"
			timeout          = time.Second * 10
			interval         = time.Millisecond * 250
		)

		ctx := context.Background()

		It("Should create a deployment and configmap with proper configuration", func() {
			By("Creating a new Gateway")
			gateway := &corev1alpha1.Gateway{
				TypeMeta: metav1.TypeMeta{
					APIVersion: "core.inference-gateway.com/v1alpha1",
					Kind:       "Gateway",
				},
				ObjectMeta: metav1.ObjectMeta{
					Name:      GatewayName,
					Namespace: GatewayNamespace,
				},
				Spec: corev1alpha1.GatewaySpec{
					Environment: "production",
					Replicas:    &[]int32{1}[0],
					Image:       "ghcr.io/inference-gateway/inference-gateway:latest",
					Telemetry: &corev1alpha1.TelemetrySpec{
						Enabled: true,
						Metrics: &corev1alpha1.MetricsSpec{
							Enabled: true,
							Port:    9464,
						},
					},
					Auth: &corev1alpha1.AuthSpec{
						Enabled:  true,
						Provider: "oidc",
						OIDC: &corev1alpha1.OIDCSpec{
							IssuerURL: "https://auth.example.com",
							ClientID:  "test-client",
							Audiences: []string{"api://inference-gateway", "inference-gateway-client"},
							ClientSecretRef: &corev1.SecretKeySelector{
								LocalObjectReference: corev1.LocalObjectReference{
									Name: "oidc-secret",
								},
								Key: "client-secret",
							},
						},
					},
					Server: &corev1alpha1.ServerSpec{
						Host: "0.0.0.0",
						Port: 8080,
						Timeouts: &corev1alpha1.ServerTimeouts{
							Read:  "60s",
							Write: "60s",
							Idle:  "300s",
						},
					},
					Providers: []corev1alpha1.ProviderSpec{
						{
							Name: "openai",
							Env: &[]corev1.EnvVar{
								{
									Name: "OPENAI_API_KEY",
									ValueFrom: &corev1.EnvVarSource{
										SecretKeyRef: &corev1.SecretKeySelector{
											LocalObjectReference: corev1.LocalObjectReference{
												Name: "openai-secret",
											},
											Key: "OPENAI_API_KEY",
										},
									},
								},
							},
						},
					},
				},
			}
			secret := &corev1.Secret{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "openai-secret",
					Namespace: GatewayNamespace,
				},
				StringData: map[string]string{
					"OPENAI_API_KEY": "super-secret-value",
				},
			}

			Expect(k8sClient.Create(ctx, gateway)).Should(Succeed())
			Expect(k8sClient.Create(ctx, secret)).Should(Succeed())

			gatewayLookupKey := types.NamespacedName{Name: GatewayName, Namespace: GatewayNamespace}
			createdGateway := &corev1alpha1.Gateway{}

			Eventually(func() bool {
				err := k8sClient.Get(ctx, gatewayLookupKey, createdGateway)
				return err == nil
			}, timeout, interval).Should(BeTrue())

			deploymentName := types.NamespacedName{
				Name:      GatewayName,
				Namespace: GatewayNamespace,
			}
			createdDeployment := &appsv1.Deployment{}
			Eventually(func() bool {
				err := k8sClient.Get(ctx, deploymentName, createdDeployment)
				return err == nil
			}, timeout, interval).Should(BeTrue())

			containers := createdDeployment.Spec.Template.Spec.Containers
			Expect(containers).To(HaveLen(1))
			envVars := containers[0].Env

			Expect(envVars).To(ContainElement(corev1.EnvVar{
				Name:  "ENVIRONMENT",
				Value: "production",
			}))
			Expect(envVars).To(ContainElement(corev1.EnvVar{
				Name:  "TELEMETRY_ENABLED",
				Value: "true",
			}))
			Expect(envVars).To(ContainElement(corev1.EnvVar{
				Name:  "AUTH_ENABLED",
				Value: "true",
			}))
			Expect(envVars).To(ContainElement(corev1.EnvVar{
				Name:  "AUTH_OIDC_ISSUER",
				Value: "https://auth.example.com",
			}))
			Expect(envVars).To(ContainElement(corev1.EnvVar{
				Name:  "AUTH_OIDC_CLIENT_ID",
				Value: "test-client",
			}))
			Expect(envVars).To(ContainElement(corev1.EnvVar{
				Name:  "AUTH_OIDC_AUDIENCE",
				Value: "api://inference-gateway,inference-gateway-client",
			}))
			Expect(envVars).To(ContainElement(MatchFields(IgnoreExtras, Fields{
				"Name":      Equal("AUTH_OIDC_CLIENT_SECRET"),
				"ValueFrom": Not(BeNil()),
			})))
			Expect(envVars).To(ContainElement(MatchFields(IgnoreExtras, Fields{
				"Name":      Equal("OPENAI_API_KEY"),
				"ValueFrom": Not(BeNil()),
			})))

			Expect(k8sClient.Delete(ctx, gateway)).Should(Succeed())
		})

		It("Should mount the OIDC CA certificate and set SSL_CERT_FILE when caCertRef is set", func() {
			By("Creating a Gateway with auth.oidc.caCertRef")
			gateway := &corev1alpha1.Gateway{
				TypeMeta: metav1.TypeMeta{
					APIVersion: "core.inference-gateway.com/v1alpha1",
					Kind:       "Gateway",
				},
				ObjectMeta: metav1.ObjectMeta{
					Name:      GatewayName + "-oidc-ca",
					Namespace: GatewayNamespace,
				},
				Spec: corev1alpha1.GatewaySpec{
					Environment: "production",
					Replicas:    &[]int32{1}[0],
					Auth: &corev1alpha1.AuthSpec{
						Enabled:  true,
						Provider: "oidc",
						OIDC: &corev1alpha1.OIDCSpec{
							IssuerURL: "https://keycloak.example.com/realms/test",
							ClientID:  "test-client",
							ClientSecretRef: &corev1.SecretKeySelector{
								LocalObjectReference: corev1.LocalObjectReference{Name: "oidc-secret"},
								Key:                  "client-secret",
							},
							CACertRef: &corev1.ConfigMapKeySelector{
								LocalObjectReference: corev1.LocalObjectReference{Name: "keycloak-ca"},
								Key:                  "ca.crt",
							},
						},
					},
				},
			}
			Expect(k8sClient.Create(ctx, gateway)).Should(Succeed())

			deploymentName := types.NamespacedName{Name: GatewayName + "-oidc-ca", Namespace: GatewayNamespace}
			createdDeployment := &appsv1.Deployment{}
			Eventually(func() bool {
				return k8sClient.Get(ctx, deploymentName, createdDeployment) == nil
			}, timeout, interval).Should(BeTrue())

			By("Setting SSL_CERT_FILE on the container")
			containers := createdDeployment.Spec.Template.Spec.Containers
			Expect(containers).To(HaveLen(1))
			Expect(containers[0].Env).To(ContainElement(corev1.EnvVar{
				Name:  "SSL_CERT_FILE",
				Value: "/usr/local/share/ca-certificates/oidc-ca.crt",
			}))

			By("Mounting the CA ConfigMap into the pod")
			Expect(containers[0].VolumeMounts).To(ContainElement(MatchFields(IgnoreExtras, Fields{
				"Name":      Equal("oidc-ca"),
				"MountPath": Equal("/usr/local/share/ca-certificates/oidc-ca.crt"),
				"SubPath":   Equal("ca.crt"),
			})))
			Expect(createdDeployment.Spec.Template.Spec.Volumes).To(ContainElement(MatchFields(IgnoreExtras, Fields{
				"Name": Equal("oidc-ca"),
			})))

			Expect(k8sClient.Delete(ctx, gateway)).Should(Succeed())
		})

		It("Should create and manage HPA when enabled", func() {
			gateway := &corev1alpha1.Gateway{
				TypeMeta: metav1.TypeMeta{
					APIVersion: "core.inference-gateway.com/v1alpha1",
					Kind:       "Gateway",
				},
				ObjectMeta: metav1.ObjectMeta{
					Name:      GatewayName + "-hpa",
					Namespace: GatewayNamespace,
				},
				Spec: corev1alpha1.GatewaySpec{
					Environment: "production",
					Replicas:    nil,
					Resources: &corev1alpha1.ResourceRequirements{
						Requests: &corev1alpha1.ResourceList{
							CPU:    "100m",
							Memory: "128Mi",
						},
						Limits: &corev1alpha1.ResourceList{
							CPU:    "500m",
							Memory: "512Mi",
						},
					},
					HPA: &corev1alpha1.HPASpec{
						Enabled: true,
						Config: &corev1alpha1.CustomHorizontalPodAutoscalerSpec{
							MinReplicas: &[]int32{2}[0],
							MaxReplicas: 5,
							Metrics: []autoscalingv2.MetricSpec{
								{
									Type: autoscalingv2.ResourceMetricSourceType,
									Resource: &autoscalingv2.ResourceMetricSource{
										Name: corev1.ResourceCPU,
										Target: autoscalingv2.MetricTarget{
											Type:               autoscalingv2.UtilizationMetricType,
											AverageUtilization: &[]int32{70}[0],
										},
									},
								},
								{
									Type: autoscalingv2.ResourceMetricSourceType,
									Resource: &autoscalingv2.ResourceMetricSource{
										Name: corev1.ResourceMemory,
										Target: autoscalingv2.MetricTarget{
											Type:               autoscalingv2.UtilizationMetricType,
											AverageUtilization: &[]int32{80}[0],
										},
									},
								},
							},
							Behavior: &autoscalingv2.HorizontalPodAutoscalerBehavior{
								ScaleDown: &autoscalingv2.HPAScalingRules{
									StabilizationWindowSeconds: &[]int32{300}[0],
								},
								ScaleUp: &autoscalingv2.HPAScalingRules{
									StabilizationWindowSeconds: &[]int32{60}[0],
								},
							},
						},
					},
					Providers: []corev1alpha1.ProviderSpec{},
				},
			}

			Expect(k8sClient.Create(ctx, gateway)).Should(Succeed())

			gatewayName := types.NamespacedName{Name: GatewayName + "-hpa", Namespace: GatewayNamespace}
			createdGateway := &corev1alpha1.Gateway{}

			Eventually(func() bool {
				err := k8sClient.Get(ctx, gatewayName, createdGateway)
				return err == nil
			}, timeout, interval).Should(BeTrue())

			deploymentName := types.NamespacedName{Name: GatewayName + "-hpa", Namespace: GatewayNamespace}
			createdDeployment := &appsv1.Deployment{}

			Eventually(func() bool {
				err := k8sClient.Get(ctx, deploymentName, createdDeployment)
				return err == nil
			}, timeout, interval).Should(BeTrue())

			hpaName := types.NamespacedName{Name: GatewayName + "-hpa-hpa", Namespace: GatewayNamespace}
			createdHPA := &autoscalingv2.HorizontalPodAutoscaler{}

			Eventually(func() bool {
				err := k8sClient.Get(ctx, hpaName, createdHPA)
				return err == nil
			}, timeout, interval).Should(BeTrue())

			Expect(createdHPA.Spec.MinReplicas).To(Equal(&[]int32{2}[0]))
			Expect(createdHPA.Spec.MaxReplicas).To(Equal(int32(5)))
			Expect(createdHPA.Spec.ScaleTargetRef.Name).To(Equal(GatewayName + "-hpa"))
			Expect(createdHPA.Spec.ScaleTargetRef.Kind).To(Equal("Deployment"))

			Expect(createdHPA.Spec.Metrics).To(HaveLen(2))

			var cpuMetric *autoscalingv2.MetricSpec
			var memoryMetric *autoscalingv2.MetricSpec

			for i := range createdHPA.Spec.Metrics {
				if createdHPA.Spec.Metrics[i].Resource != nil {
					switch createdHPA.Spec.Metrics[i].Resource.Name {
					case corev1.ResourceCPU:
						cpuMetric = &createdHPA.Spec.Metrics[i]
					case corev1.ResourceMemory:
						memoryMetric = &createdHPA.Spec.Metrics[i]
					}
				}
			}

			Expect(cpuMetric).ToNot(BeNil())
			Expect(cpuMetric.Resource.Target.AverageUtilization).To(Equal(&[]int32{70}[0]))

			Expect(memoryMetric).ToNot(BeNil())
			Expect(memoryMetric.Resource.Target.AverageUtilization).To(Equal(&[]int32{80}[0]))

			Expect(createdHPA.Spec.Behavior).ToNot(BeNil())
			Expect(createdHPA.Spec.Behavior.ScaleDown).ToNot(BeNil())
			Expect(createdHPA.Spec.Behavior.ScaleDown.StabilizationWindowSeconds).To(Equal(&[]int32{300}[0]))
			Expect(createdHPA.Spec.Behavior.ScaleUp).ToNot(BeNil())
			Expect(createdHPA.Spec.Behavior.ScaleUp.StabilizationWindowSeconds).To(Equal(&[]int32{60}[0]))

			Expect(k8sClient.Delete(ctx, gateway)).Should(Succeed())
		})

		It("Should delete HPA when disabled", func() {
			gateway := &corev1alpha1.Gateway{
				TypeMeta: metav1.TypeMeta{
					APIVersion: "core.inference-gateway.com/v1alpha1",
					Kind:       "Gateway",
				},
				ObjectMeta: metav1.ObjectMeta{
					Name:      GatewayName + "-hpa-disable",
					Namespace: GatewayNamespace,
				},
				Spec: corev1alpha1.GatewaySpec{
					Environment: "production",
					HPA: &corev1alpha1.HPASpec{
						Enabled: true,
						Config: &corev1alpha1.CustomHorizontalPodAutoscalerSpec{
							MinReplicas: &[]int32{1}[0],
							MaxReplicas: 3,
							Metrics: []autoscalingv2.MetricSpec{
								{
									Type: autoscalingv2.ResourceMetricSourceType,
									Resource: &autoscalingv2.ResourceMetricSource{
										Name: corev1.ResourceCPU,
										Target: autoscalingv2.MetricTarget{
											Type:               autoscalingv2.UtilizationMetricType,
											AverageUtilization: &[]int32{80}[0],
										},
									},
								},
							},
						},
					},
					Providers: []corev1alpha1.ProviderSpec{},
				},
			}

			Expect(k8sClient.Create(ctx, gateway)).Should(Succeed())

			gatewayName := types.NamespacedName{Name: GatewayName + "-hpa-disable", Namespace: GatewayNamespace}
			hpaName := types.NamespacedName{Name: GatewayName + "-hpa-disable-hpa", Namespace: GatewayNamespace}

			createdHPA := &autoscalingv2.HorizontalPodAutoscaler{}
			Eventually(func() bool {
				err := k8sClient.Get(ctx, hpaName, createdHPA)
				return err == nil
			}, timeout, interval).Should(BeTrue())

			createdGateway := &corev1alpha1.Gateway{}
			Expect(k8sClient.Get(ctx, gatewayName, createdGateway)).Should(Succeed())
			createdGateway.Spec.HPA.Enabled = false
			Expect(k8sClient.Update(ctx, createdGateway)).Should(Succeed())

			Eventually(func() bool {
				err := k8sClient.Get(ctx, hpaName, createdHPA)
				return err != nil
			}, timeout, interval).Should(BeTrue())

			deploymentName := types.NamespacedName{Name: GatewayName + "-hpa-disable", Namespace: GatewayNamespace}
			createdDeployment := &appsv1.Deployment{}
			Eventually(func() bool {
				err := k8sClient.Get(ctx, deploymentName, createdDeployment)
				if err != nil {
					return false
				}
				return createdDeployment.Spec.Replicas != nil
			}, timeout, interval).Should(BeTrue())

			Expect(k8sClient.Delete(ctx, gateway)).Should(Succeed())
		})

		DescribeTable("Routing reconciliation in default mode",
			func(name, host string, tlsEnabled bool) {
				ctx := context.Background()
				gwName := name
				gwNs := GatewayNamespace
				gateway := &corev1alpha1.Gateway{
					TypeMeta: metav1.TypeMeta{
						APIVersion: "core.inference-gateway.com/v1alpha1",
						Kind:       "Gateway",
					},
					ObjectMeta: metav1.ObjectMeta{
						Name:      gwName,
						Namespace: gwNs,
					},
					Spec: corev1alpha1.GatewaySpec{
						Environment: "development",
						Image:       "ghcr.io/inference-gateway/inference-gateway:latest",
						GatewayAPI: &corev1alpha1.RoutingSpec{
							Enabled: true,
							Gateway: &corev1alpha1.RoutingGatewaySpec{
								GatewayClassName: "envoy",
								TLS: &corev1alpha1.RoutingTLSSpec{
									Enabled: tlsEnabled,
								},
							},
							HTTPRoute: &corev1alpha1.RoutingHTTPRouteSpec{
								Hostnames: []gwapiv1.Hostname{gwapiv1.Hostname(host)},
							},
						},
					},
				}
				Expect(k8sClient.Create(ctx, gateway)).Should(Succeed())

				key := types.NamespacedName{Name: gwName, Namespace: gwNs}

				createdGateway := &gwapiv1.Gateway{}
				Eventually(func() bool {
					return k8sClient.Get(ctx, key, createdGateway) == nil
				}, timeout, interval).Should(BeTrue())
				Expect(createdGateway.Spec.GatewayClassName).To(Equal(gwapiv1.ObjectName("envoy")))
				Expect(createdGateway.Spec.Listeners).ToNot(BeEmpty())
				if tlsEnabled {
					Expect(createdGateway.Spec.Listeners[0].Protocol).To(Equal(gwapiv1.HTTPSProtocolType))
					Expect(createdGateway.Spec.Listeners[0].Port).To(Equal(gwapiv1.PortNumber(443)))
					Expect(createdGateway.Spec.Listeners[0].TLS).ToNot(BeNil())
					Expect(createdGateway.Spec.Listeners[0].TLS.CertificateRefs).ToNot(BeEmpty())
					Expect(string(createdGateway.Spec.Listeners[0].TLS.CertificateRefs[0].Name)).To(ContainSubstring(gwName))
				} else {
					Expect(createdGateway.Spec.Listeners[0].Protocol).To(Equal(gwapiv1.HTTPProtocolType))
					Expect(createdGateway.Spec.Listeners[0].Port).To(Equal(gwapiv1.PortNumber(80)))
				}

				createdRoute := &gwapiv1.HTTPRoute{}
				Eventually(func() bool {
					return k8sClient.Get(ctx, key, createdRoute) == nil
				}, timeout, interval).Should(BeTrue())
				Expect(createdRoute.Spec.Hostnames).To(ContainElement(gwapiv1.Hostname(host)))
				Expect(createdRoute.Spec.ParentRefs).To(HaveLen(1))
				Expect(createdRoute.Spec.ParentRefs[0].Name).To(Equal(gwapiv1.ObjectName(gwName)))
				Expect(createdRoute.Spec.Rules).To(HaveLen(1))
				Expect(createdRoute.Spec.Rules[0].BackendRefs).To(HaveLen(1))
				Expect(createdRoute.Spec.Rules[0].BackendRefs[0].Name).To(Equal(gwapiv1.ObjectName(gwName)))
				Expect(*createdRoute.Spec.Rules[0].Matches[0].Path.Type).To(Equal(gwapiv1.PathMatchPathPrefix))
				Expect(*createdRoute.Spec.Rules[0].Matches[0].Path.Value).To(Equal("/"))

				Expect(k8sClient.Delete(ctx, gateway)).Should(Succeed())
			},
			Entry("should create Gateway+HTTPRoute without TLS", "routing-no-tls", "test-no-tls.local", false),
			Entry("should create Gateway+HTTPRoute with TLS", "routing-with-tls", "test-with-tls.local", true),
		)

		It("Should add cert-manager.io/cluster-issuer annotation when TLS Issuer is set", func() {
			ctx := context.Background()
			gwName := "routing-issuer"
			gateway := &corev1alpha1.Gateway{
				TypeMeta: metav1.TypeMeta{
					APIVersion: "core.inference-gateway.com/v1alpha1",
					Kind:       "Gateway",
				},
				ObjectMeta: metav1.ObjectMeta{
					Name:      gwName,
					Namespace: GatewayNamespace,
				},
				Spec: corev1alpha1.GatewaySpec{
					Environment: "development",
					Image:       "ghcr.io/inference-gateway/inference-gateway:latest",
					GatewayAPI: &corev1alpha1.RoutingSpec{
						Enabled: true,
						Gateway: &corev1alpha1.RoutingGatewaySpec{
							GatewayClassName: "envoy",
							TLS: &corev1alpha1.RoutingTLSSpec{
								Enabled: true,
								Issuer:  "letsencrypt-prod",
							},
						},
						HTTPRoute: &corev1alpha1.RoutingHTTPRouteSpec{
							Hostnames: []gwapiv1.Hostname{"issuer.example.com"},
						},
					},
				},
			}
			Expect(k8sClient.Create(ctx, gateway)).Should(Succeed())

			createdGateway := &gwapiv1.Gateway{}
			Eventually(func() string {
				if err := k8sClient.Get(ctx, types.NamespacedName{Name: gwName, Namespace: GatewayNamespace}, createdGateway); err != nil {
					return ""
				}
				return createdGateway.Annotations["cert-manager.io/cluster-issuer"]
			}, timeout, interval).Should(Equal("letsencrypt-prod"))

			Expect(k8sClient.Delete(ctx, gateway)).Should(Succeed())
		})

		It("Should skip Gateway creation in advanced mode (parentRefs set)", func() {
			ctx := context.Background()
			gwName := "routing-advanced"
			parentName := gwapiv1.ObjectName("shared-gw")
			parentNs := gwapiv1.Namespace("shared")
			gateway := &corev1alpha1.Gateway{
				TypeMeta: metav1.TypeMeta{
					APIVersion: "core.inference-gateway.com/v1alpha1",
					Kind:       "Gateway",
				},
				ObjectMeta: metav1.ObjectMeta{
					Name:      gwName,
					Namespace: GatewayNamespace,
				},
				Spec: corev1alpha1.GatewaySpec{
					Environment: "development",
					Image:       "ghcr.io/inference-gateway/inference-gateway:latest",
					GatewayAPI: &corev1alpha1.RoutingSpec{
						Enabled: true,
						Gateway: &corev1alpha1.RoutingGatewaySpec{
							ParentRefs: []gwapiv1.ParentReference{
								{Name: parentName, Namespace: &parentNs},
							},
						},
						HTTPRoute: &corev1alpha1.RoutingHTTPRouteSpec{
							Hostnames: []gwapiv1.Hostname{"advanced.example.com"},
						},
					},
				},
			}
			Expect(k8sClient.Create(ctx, gateway)).Should(Succeed())

			key := types.NamespacedName{Name: gwName, Namespace: GatewayNamespace}

			createdRoute := &gwapiv1.HTTPRoute{}
			Eventually(func() bool {
				return k8sClient.Get(ctx, key, createdRoute) == nil
			}, timeout, interval).Should(BeTrue())
			Expect(createdRoute.Spec.ParentRefs).To(HaveLen(1))
			Expect(createdRoute.Spec.ParentRefs[0].Name).To(Equal(parentName))
			Expect(createdRoute.Spec.ParentRefs[0].Namespace).ToNot(BeNil())
			Expect(*createdRoute.Spec.ParentRefs[0].Namespace).To(Equal(parentNs))

			Consistently(func() bool {
				err := k8sClient.Get(ctx, key, &gwapiv1.Gateway{})
				return err != nil
			}, time.Second*2, interval).Should(BeTrue())

			Expect(k8sClient.Delete(ctx, gateway)).Should(Succeed())
		})

		It("Should delete owned Gateway and HTTPRoute when routing is disabled", func() {
			ctx := context.Background()
			gwName := "routing-disable"
			gateway := &corev1alpha1.Gateway{
				TypeMeta: metav1.TypeMeta{
					APIVersion: "core.inference-gateway.com/v1alpha1",
					Kind:       "Gateway",
				},
				ObjectMeta: metav1.ObjectMeta{
					Name:      gwName,
					Namespace: GatewayNamespace,
				},
				Spec: corev1alpha1.GatewaySpec{
					Environment: "development",
					Image:       "ghcr.io/inference-gateway/inference-gateway:latest",
					GatewayAPI: &corev1alpha1.RoutingSpec{
						Enabled: true,
						HTTPRoute: &corev1alpha1.RoutingHTTPRouteSpec{
							Hostnames: []gwapiv1.Hostname{"disable.example.com"},
						},
					},
				},
			}
			Expect(k8sClient.Create(ctx, gateway)).Should(Succeed())

			key := types.NamespacedName{Name: gwName, Namespace: GatewayNamespace}
			Eventually(func() bool {
				return k8sClient.Get(ctx, key, &gwapiv1.HTTPRoute{}) == nil
			}, timeout, interval).Should(BeTrue())

			updated := &corev1alpha1.Gateway{}
			Expect(k8sClient.Get(ctx, key, updated)).To(Succeed())
			updated.Spec.GatewayAPI.Enabled = false
			Expect(k8sClient.Update(ctx, updated)).To(Succeed())

			Eventually(func() bool {
				err := k8sClient.Get(ctx, key, &gwapiv1.HTTPRoute{})
				return err != nil
			}, timeout, interval).Should(BeTrue())
			Eventually(func() bool {
				err := k8sClient.Get(ctx, key, &gwapiv1.Gateway{})
				return err != nil
			}, timeout, interval).Should(BeTrue())

			Expect(k8sClient.Delete(ctx, gateway)).Should(Succeed())
		})

		DescribeTable("Should create a deployment and configmap with correct telemetry configuration",
			func(gatewayName, environment string, telemetrySpec *corev1alpha1.TelemetrySpec, expectedEnvVars, notExpectedEnvVars []corev1.EnvVar) {
				gateway := &corev1alpha1.Gateway{
					TypeMeta: metav1.TypeMeta{
						APIVersion: "core.inference-gateway.com/v1alpha1",
						Kind:       "Gateway",
					},
					ObjectMeta: metav1.ObjectMeta{
						Name:      gatewayName,
						Namespace: GatewayNamespace,
					},
					Spec: corev1alpha1.GatewaySpec{
						Environment: environment,
						Replicas:    &[]int32{1}[0],
						Image:       "ghcr.io/inference-gateway/inference-gateway:latest",
						Telemetry:   telemetrySpec,
						Server: &corev1alpha1.ServerSpec{
							Host: "0.0.0.0",
							Port: 8080,
						},
						Providers: []corev1alpha1.ProviderSpec{},
					},
				}
				Expect(k8sClient.Create(ctx, gateway)).Should(Succeed())
				checkGatewayDeploymentEnvVars(ctx, k8sClient, gateway, expectedEnvVars, notExpectedEnvVars, timeout, interval)
			},
			Entry("OpenTelemetry enabled", GatewayName+"-otel", "production", &corev1alpha1.TelemetrySpec{
				Enabled: true,
				Metrics: &corev1alpha1.MetricsSpec{
					Enabled: true,
					Port:    9464,
				},
			}, []corev1.EnvVar{
				{Name: "ENVIRONMENT", Value: "production"},
				{Name: "TELEMETRY_ENABLED", Value: "true"},
			}, nil),
			Entry("Telemetry enabled in development", GatewayName+"-no-telemetry", "development", &corev1alpha1.TelemetrySpec{
				Enabled: true,
				Metrics: &corev1alpha1.MetricsSpec{
					Enabled: true,
					Port:    9464,
				},
			}, []corev1.EnvVar{
				{Name: "ENVIRONMENT", Value: "development"},
				{Name: "TELEMETRY_ENABLED", Value: "true"},
			}, nil),
			Entry("Traces OTLP exporter", GatewayName+"-traces", "production", &corev1alpha1.TelemetrySpec{
				Enabled: true,
				Traces: &corev1alpha1.TracesSpec{
					Exporter: &corev1alpha1.TracesExporterSpec{
						OTLP: &corev1alpha1.OTLPExporterSpec{
							Endpoint: "http://otel-collector:4318",
							Protocol: "http/protobuf",
						},
					},
				},
			}, []corev1.EnvVar{
				{Name: "ENVIRONMENT", Value: "production"},
				{Name: "TELEMETRY_ENABLED", Value: "true"},
				{Name: "TELEMETRY_TRACING_ENABLED", Value: "true"},
				{Name: "TELEMETRY_TRACING_OTLP_ENDPOINT", Value: "http://otel-collector:4318"},
			}, nil),
			Entry("Telemetry disabled with traces", GatewayName+"-traces-disabled", "production", &corev1alpha1.TelemetrySpec{
				Enabled: false,
				Traces: &corev1alpha1.TracesSpec{
					Exporter: &corev1alpha1.TracesExporterSpec{
						OTLP: &corev1alpha1.OTLPExporterSpec{
							Endpoint: "http://otel-collector:4318",
							Protocol: "http/protobuf",
						},
					},
				},
			}, []corev1.EnvVar{
				{Name: "ENVIRONMENT", Value: "production"},
				{Name: "TELEMETRY_ENABLED", Value: "false"},
			}, []corev1.EnvVar{
				{Name: "TELEMETRY_TRACING_ENABLED", Value: "true"},
			}),
		)

	})
})

var _ = Describe("Gateway MCP service discovery", func() {
	ctx := context.Background()

	makeGateway := func(static []corev1alpha1.MCPServer, sd *corev1alpha1.MCPServiceDiscoverySpec) *corev1alpha1.Gateway {
		return &corev1alpha1.Gateway{
			ObjectMeta: metav1.ObjectMeta{Name: "gw", Namespace: "default"},
			Spec: corev1alpha1.GatewaySpec{
				MCP: &corev1alpha1.MCPServersSpec{
					Enabled:          true,
					Servers:          static,
					ServiceDiscovery: sd,
				},
			},
		}
	}

	withFakeClient := func(mcps ...*corev1alpha1.MCP) *GatewayReconciler {
		objs := make([]client.Object, 0, len(mcps))
		for _, m := range mcps {
			objs = append(objs, m)
		}
		c := newFakeMCPClient(objs...)
		return &GatewayReconciler{Client: c, Scheme: gatewayTestScheme}
	}

	It("renders only static servers as name=url when service discovery is disabled", func() {
		r := withFakeClient()
		gw := makeGateway(
			[]corev1alpha1.MCPServer{
				{Name: "static-a", URL: "http://static-a:8080"},
				{Name: "static-b", URL: "http://static-b:8080"},
			},
			nil,
		)
		entries := r.assembleMCPServerEntries(ctx, gw)
		Expect(entries).To(Equal([]string{"static-a=http://static-a:8080", "static-b=http://static-b:8080"}))
	})

	It("drops the alias for invalid, reserved and duplicate names", func() {
		r := withFakeClient()
		gw := makeGateway(
			[]corev1alpha1.MCPServer{
				{Name: "Static.A", URL: "http://invalid-alias:8080"},
				{Name: "tools", URL: "http://reserved:8080"},
				{Name: "dup", URL: "http://dup-first:8080"},
				{Name: "dup", URL: "http://dup-second:8080"},
			},
			nil,
		)
		entries := r.assembleMCPServerEntries(ctx, gw)
		Expect(entries).To(ConsistOf(
			"http://invalid-alias:8080",
			"http://reserved:8080",
			"dup=http://dup-first:8080",
			"http://dup-second:8080",
		))
	})

	It("returns the union of static and discovered entries sorted, deduped on URL", func() {
		r := withFakeClient(
			&corev1alpha1.MCP{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "mcp-z",
					Namespace: "default",
					Labels:    map[string]string{"discoverable": "true"},
				},
				Spec:   corev1alpha1.MCPSpec{Server: &corev1alpha1.MCPServerSpec{Port: 3000}},
				Status: corev1alpha1.MCPStatus{URL: "http://mcp-z-service.default.svc.cluster.local:3000"},
			},
			&corev1alpha1.MCP{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "mcp-a",
					Namespace: "default",
					Labels:    map[string]string{"discoverable": "true"},
				},
				Spec:   corev1alpha1.MCPSpec{Server: &corev1alpha1.MCPServerSpec{Port: 3000}},
				Status: corev1alpha1.MCPStatus{URL: "http://static-a:8080"},
			},
		)
		gw := makeGateway(
			[]corev1alpha1.MCPServer{{Name: "static-a", URL: "http://static-a:8080"}},
			&corev1alpha1.MCPServiceDiscoverySpec{
				Enabled:  true,
				Selector: &metav1.LabelSelector{MatchLabels: map[string]string{"discoverable": "true"}},
			},
		)
		entries := r.assembleMCPServerEntries(ctx, gw)
		Expect(entries).To(Equal([]string{
			"mcp-z=http://mcp-z-service.default.svc.cluster.local:3000",
			"static-a=http://static-a:8080",
		}))
	})

	It("filters discovered MCPs by selector and respects an empty selector (matches all)", func() {
		r := withFakeClient(
			&corev1alpha1.MCP{
				ObjectMeta: metav1.ObjectMeta{Name: "m1", Namespace: "mcp", Labels: map[string]string{"a": "1"}},
				Spec:       corev1alpha1.MCPSpec{Server: &corev1alpha1.MCPServerSpec{Port: 3000}},
			},
			&corev1alpha1.MCP{
				ObjectMeta: metav1.ObjectMeta{Name: "m2", Namespace: "mcp", Labels: map[string]string{"a": "2"}},
				Spec:       corev1alpha1.MCPSpec{Server: &corev1alpha1.MCPServerSpec{Port: 3000}},
			},
		)
		gw := makeGateway(nil, &corev1alpha1.MCPServiceDiscoverySpec{
			Enabled:   true,
			Namespace: "mcp",
		})
		entries := r.assembleMCPServerEntries(ctx, gw)
		Expect(entries).To(ConsistOf(
			"m1=http://m1-service.mcp.svc.cluster.local:3000/mcp",
			"m2=http://m2-service.mcp.svc.cluster.local:3000/mcp",
		))
	})

	It("honors a custom spec.server.path on the MCP CR", func() {
		r := withFakeClient(
			&corev1alpha1.MCP{
				ObjectMeta: metav1.ObjectMeta{Name: "sse-srv", Namespace: "mcp"},
				Spec: corev1alpha1.MCPSpec{Server: &corev1alpha1.MCPServerSpec{
					Port: 3001,
					Path: "/sse",
				}},
			},
		)
		gw := makeGateway(nil, &corev1alpha1.MCPServiceDiscoverySpec{Enabled: true, Namespace: "mcp"})
		entries := r.assembleMCPServerEntries(ctx, gw)
		Expect(entries).To(Equal([]string{"sse-srv=http://sse-srv-service.mcp.svc.cluster.local:3001/sse"}))
	})

	It("uses https when the MCP TLS is enabled and a custom port", func() {
		r := withFakeClient(
			&corev1alpha1.MCP{
				ObjectMeta: metav1.ObjectMeta{Name: "secure", Namespace: "mcp"},
				Spec: corev1alpha1.MCPSpec{Server: &corev1alpha1.MCPServerSpec{
					Port: 9443,
					TLS:  &corev1alpha1.MCPTLSConfig{Enabled: true, SecretName: "tls"},
				}},
			},
		)
		gw := makeGateway(nil, &corev1alpha1.MCPServiceDiscoverySpec{Enabled: true, Namespace: "mcp"})
		entries := r.assembleMCPServerEntries(ctx, gw)
		Expect(entries).To(Equal([]string{"secure=https://secure-service.mcp.svc.cluster.local:9443/mcp"}))
	})
})

var _ = Describe("Gateway A2A service discovery", func() {
	ctx := context.Background()

	makeGateway := func(static []corev1alpha1.A2AAgent, sd *corev1alpha1.A2AServiceDiscoverySpec) *corev1alpha1.Gateway {
		return &corev1alpha1.Gateway{
			ObjectMeta: metav1.ObjectMeta{Name: "gw", Namespace: "default"},
			Spec: corev1alpha1.GatewaySpec{
				A2A: &corev1alpha1.A2ASpec{
					Enabled:          true,
					Agents:           static,
					ServiceDiscovery: sd,
				},
			},
		}
	}

	withFakeClient := func(agents ...*corev1alpha1.Agent) *GatewayReconciler {
		objs := make([]client.Object, 0, len(agents))
		for _, a := range agents {
			objs = append(objs, a)
		}
		return &GatewayReconciler{Client: testutil.NewFakeClient(objs...), Scheme: gatewayTestScheme}
	}

	It("renders only static agents as name=url when service discovery is disabled", func() {
		r := withFakeClient()
		gw := makeGateway([]corev1alpha1.A2AAgent{
			{Name: "research", URL: "http://research:8080"},
			{Name: "writer", URL: "http://writer:8080"},
		}, nil)
		Expect(r.assembleA2AAgentEntries(ctx, gw)).To(Equal([]string{
			"research=http://research:8080",
			"writer=http://writer:8080",
		}))
	})

	It("drops the alias for invalid and duplicate names but keeps the reserved MCP alias", func() {
		r := withFakeClient()
		gw := makeGateway([]corev1alpha1.A2AAgent{
			{Name: "Research.A", URL: "http://invalid-alias:8080"},
			{Name: "tools", URL: "http://tools:8080"},
			{Name: "dup", URL: "http://dup-first:8080"},
			{Name: "dup", URL: "http://dup-second:8080"},
		}, nil)
		Expect(r.assembleA2AAgentEntries(ctx, gw)).To(ConsistOf(
			"http://invalid-alias:8080",
			"tools=http://tools:8080",
			"dup=http://dup-first:8080",
			"http://dup-second:8080",
		))
	})

	It("returns the union of static and discovered entries sorted, deduped on URL", func() {
		r := withFakeClient(
			&corev1alpha1.Agent{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "agent-z",
					Namespace: "default",
					Labels:    map[string]string{"discoverable": "true"},
				},
				Status: corev1alpha1.AgentStatus{Card: corev1alpha1.Card{URL: "http://agent-z.example.com"}},
			},
			&corev1alpha1.Agent{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "agent-a",
					Namespace: "default",
					Labels:    map[string]string{"discoverable": "true"},
				},
				Status: corev1alpha1.AgentStatus{Card: corev1alpha1.Card{URL: "http://static-a:8080"}},
			},
		)
		gw := makeGateway(
			[]corev1alpha1.A2AAgent{{Name: "static-a", URL: "http://static-a:8080"}},
			&corev1alpha1.A2AServiceDiscoverySpec{
				Enabled:  true,
				Selector: &metav1.LabelSelector{MatchLabels: map[string]string{"discoverable": "true"}},
			},
		)
		Expect(r.assembleA2AAgentEntries(ctx, gw)).To(Equal([]string{
			"agent-z=http://agent-z.example.com",
			"static-a=http://static-a:8080",
		}))
	})

	It("falls back to the in-cluster Service URL when the card URL is not reported yet", func() {
		r := withFakeClient(
			&corev1alpha1.Agent{
				ObjectMeta: metav1.ObjectMeta{Name: "pending", Namespace: "agents"},
				Spec:       corev1alpha1.AgentSpec{Port: 9090},
			},
		)
		gw := makeGateway(nil, &corev1alpha1.A2AServiceDiscoverySpec{Enabled: true, Namespace: "agents"})
		Expect(r.assembleA2AAgentEntries(ctx, gw)).To(Equal([]string{
			"pending=http://pending.agents.svc.cluster.local:9090",
		}))
	})

	It("filters discovered Agents by selector", func() {
		r := withFakeClient(
			&corev1alpha1.Agent{
				ObjectMeta: metav1.ObjectMeta{Name: "a1", Namespace: "default", Labels: map[string]string{"a": "1"}},
			},
			&corev1alpha1.Agent{
				ObjectMeta: metav1.ObjectMeta{Name: "a2", Namespace: "default", Labels: map[string]string{"a": "2"}},
			},
		)
		gw := makeGateway(nil, &corev1alpha1.A2AServiceDiscoverySpec{
			Enabled:  true,
			Selector: &metav1.LabelSelector{MatchLabels: map[string]string{"a": "1"}},
		})
		Expect(r.assembleA2AAgentEntries(ctx, gw)).To(Equal([]string{
			"a1=http://a1.default.svc.cluster.local:8080",
		}))
	})

	It("enqueues only the Gateways whose A2A discovery selects the Agent", func() {
		selecting := makeGateway(nil, &corev1alpha1.A2AServiceDiscoverySpec{
			Enabled:  true,
			Selector: &metav1.LabelSelector{MatchLabels: map[string]string{"discoverable": "true"}},
		})
		other := makeGateway(nil, &corev1alpha1.A2AServiceDiscoverySpec{
			Enabled:  true,
			Selector: &metav1.LabelSelector{MatchLabels: map[string]string{"discoverable": "false"}},
		})
		other.Name = "gw-other"
		disabled := makeGateway(nil, nil)
		disabled.Name = "gw-disabled"

		r := &GatewayReconciler{
			Client: testutil.NewFakeClient(selecting, other, disabled),
			Scheme: gatewayTestScheme,
		}
		agent := &corev1alpha1.Agent{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "a1",
				Namespace: "default",
				Labels:    map[string]string{"discoverable": "true"},
			},
		}
		Expect(r.agentToGatewayRequests(ctx, agent)).To(Equal([]reconcile.Request{
			{NamespacedName: types.NamespacedName{Name: "gw", Namespace: "default"}},
		}))
	})

	It("renders the A2A env vars including the routed resource URL", func() {
		r := withFakeClient()
		gw := makeGateway([]corev1alpha1.A2AAgent{{Name: "research", URL: "http://research:8080"}}, nil)
		gw.Spec.A2A.Timeouts = &corev1alpha1.A2ATimeouts{Client: "45s", StreamIdle: "0"}
		gw.Spec.A2A.CardRefreshInterval = "2m"
		gw.Spec.GatewayAPI = &corev1alpha1.RoutingSpec{
			Enabled:   true,
			HTTPRoute: &corev1alpha1.RoutingHTTPRouteSpec{Hostnames: []gwapiv1.Hostname{"gw.example.com"}},
		}

		Expect(r.buildContainer(ctx, gw, nil, nil).Env).To(ContainElements(
			corev1.EnvVar{Name: "A2A_ENABLED", Value: "true"},
			corev1.EnvVar{Name: "A2A_AGENTS", Value: "research=http://research:8080"},
			corev1.EnvVar{Name: "A2A_RESOURCE_URL", Value: "http://gw.example.com/a2a"},
			corev1.EnvVar{Name: "A2A_CLIENT_TIMEOUT", Value: "45s"},
			corev1.EnvVar{Name: "A2A_STREAM_IDLE_TIMEOUT", Value: "0"},
			corev1.EnvVar{Name: "A2A_CARD_REFRESH_INTERVAL", Value: "2m"},
		))
	})

	It("emits no A2A env vars when A2A is disabled", func() {
		r := withFakeClient()
		gw := makeGateway(nil, nil)
		gw.Spec.A2A.Enabled = false

		for _, env := range r.buildContainer(ctx, gw, nil, nil).Env {
			Expect(env.Name).NotTo(HavePrefix("A2A_"))
		}
	})
})

var _ = Describe("Gateway model routing", func() {
	ctx := context.Background()

	newReconciler := func(objs ...client.Object) *GatewayReconciler {
		return &GatewayReconciler{Client: testutil.NewFakeClient(objs...), Scheme: gatewayTestScheme}
	}

	makeGateway := func(mr *corev1alpha1.ModelRoutingSpec) *corev1alpha1.Gateway {
		return &corev1alpha1.Gateway{
			ObjectMeta: metav1.ObjectMeta{Name: "gw", Namespace: "default"},
			Spec:       corev1alpha1.GatewaySpec{Routing: mr},
		}
	}

	hasEnv := func(env []corev1.EnvVar, name string) bool {
		for _, e := range env {
			if e.Name == name {
				return true
			}
		}
		return false
	}

	hasVolume := func(vols []corev1.Volume, name string) *corev1.Volume {
		for i := range vols {
			if vols[i].Name == name {
				return &vols[i]
			}
		}
		return nil
	}

	It("emits no routing env vars or volume when model routing is unset", func() {
		r := newReconciler()
		dep := r.buildDeployment(ctx, makeGateway(nil), false)
		env := dep.Spec.Template.Spec.Containers[0].Env
		Expect(hasEnv(env, "ROUTING_ENABLED")).To(BeFalse())
		Expect(hasEnv(env, "ROUTING_CONFIG_PATH")).To(BeFalse())
		Expect(hasVolume(dep.Spec.Template.Spec.Volumes, "model-routing")).To(BeNil())
	})

	It("wires env, volume and an owned ConfigMap for inline config", func() {
		gw := makeGateway(&corev1alpha1.ModelRoutingSpec{
			Enabled: true,
			Config:  "models:\n  fast-chat:\n    deployments:\n      - provider: groq\n        model: a\n      - provider: openai\n        model: b\n",
		})
		r := newReconciler()

		dep := r.buildDeployment(ctx, gw, false)
		env := dep.Spec.Template.Spec.Containers[0].Env
		Expect(env).To(ContainElement(corev1.EnvVar{Name: "ROUTING_ENABLED", Value: "true"}))
		Expect(env).To(ContainElement(corev1.EnvVar{Name: "ROUTING_CONFIG_PATH", Value: "/etc/inference-gateway/routing/routing.yaml"}))

		vol := hasVolume(dep.Spec.Template.Spec.Volumes, "model-routing")
		Expect(vol).NotTo(BeNil())
		Expect(vol.ConfigMap.Name).To(Equal("gw-routing"))

		Expect(r.reconcileModelRoutingConfig(ctx, gw)).To(Succeed())
		cm := &corev1.ConfigMap{}
		Expect(r.Get(ctx, types.NamespacedName{Name: "gw-routing", Namespace: "default"}, cm)).To(Succeed())
		Expect(cm.Data["routing.yaml"]).To(Equal(gw.Spec.Routing.Config))
	})

	It("uses the referenced ConfigMap key and does not create an owned one", func() {
		gw := makeGateway(&corev1alpha1.ModelRoutingSpec{
			Enabled: true,
			ConfigMapRef: &corev1.ConfigMapKeySelector{
				LocalObjectReference: corev1.LocalObjectReference{Name: "my-routing"},
				Key:                  "custom.yaml",
			},
		})
		r := newReconciler()

		dep := r.buildDeployment(ctx, gw, false)
		env := dep.Spec.Template.Spec.Containers[0].Env
		Expect(env).To(ContainElement(corev1.EnvVar{Name: "ROUTING_CONFIG_PATH", Value: "/etc/inference-gateway/routing/custom.yaml"}))
		vol := hasVolume(dep.Spec.Template.Spec.Volumes, "model-routing")
		Expect(vol).NotTo(BeNil())
		Expect(vol.ConfigMap.Name).To(Equal("my-routing"))

		Expect(r.reconcileModelRoutingConfig(ctx, gw)).To(Succeed())
		cm := &corev1.ConfigMap{}
		err := r.Get(ctx, types.NamespacedName{Name: "gw-routing", Namespace: "default"}, cm)
		Expect(err).To(HaveOccurred())
	})

	It("deletes a previously-owned ConfigMap when routing is disabled", func() {
		existing := &corev1.ConfigMap{
			ObjectMeta: metav1.ObjectMeta{Name: "gw-routing", Namespace: "default"},
			Data:       map[string]string{"routing.yaml": "models: {}"},
		}
		r := newReconciler(existing)

		Expect(r.reconcileModelRoutingConfig(ctx, makeGateway(nil))).To(Succeed())
		cm := &corev1.ConfigMap{}
		err := r.Get(ctx, types.NamespacedName{Name: "gw-routing", Namespace: "default"}, cm)
		Expect(err).To(HaveOccurred())
	})
})

var _ = Describe("Gateway guardrails", func() {
	ctx := context.Background()

	newReconciler := func() *GatewayReconciler {
		return &GatewayReconciler{Client: testutil.NewFakeClient(), Scheme: gatewayTestScheme}
	}

	makeGateway := func(gr *corev1alpha1.GuardrailsSpec) *corev1alpha1.Gateway {
		return &corev1alpha1.Gateway{
			ObjectMeta: metav1.ObjectMeta{Name: "gw", Namespace: "default"},
			Spec:       corev1alpha1.GatewaySpec{Guardrails: gr},
		}
	}

	hasEnv := func(env []corev1.EnvVar, name string) bool {
		for _, e := range env {
			if e.Name == name {
				return true
			}
		}
		return false
	}

	hasVolume := func(vols []corev1.Volume, name string) *corev1.Volume {
		for i := range vols {
			if vols[i].Name == name {
				return &vols[i]
			}
		}
		return nil
	}

	It("emits no guardrails env vars or volume when guardrails is unset", func() {
		r := newReconciler()
		dep := r.buildDeployment(ctx, makeGateway(nil), false)
		env := dep.Spec.Template.Spec.Containers[0].Env
		Expect(hasEnv(env, "GUARDRAILS_ENABLED")).To(BeFalse())
		Expect(hasEnv(env, "GUARDRAILS_POLICY_DIR")).To(BeFalse())
		Expect(hasEnv(env, "GUARDRAILS_FAIL_MODE")).To(BeFalse())
		Expect(hasVolume(dep.Spec.Template.Spec.Volumes, "guardrails-policies")).To(BeNil())
	})

	It("wires env vars and a ConfigMap volume when guardrails is enabled with configMapRef", func() {
		r := newReconciler()
		dep := r.buildDeployment(ctx, makeGateway(&corev1alpha1.GuardrailsSpec{
			Enabled:      true,
			ConfigMapRef: &corev1.LocalObjectReference{Name: "guardrails-policies"},
		}), false)
		env := dep.Spec.Template.Spec.Containers[0].Env
		Expect(env).To(ContainElement(corev1.EnvVar{Name: "GUARDRAILS_ENABLED", Value: "true"}))
		Expect(env).To(ContainElement(corev1.EnvVar{Name: "GUARDRAILS_POLICY_DIR", Value: "/etc/inference-gateway/guardrails"}))

		vol := hasVolume(dep.Spec.Template.Spec.Volumes, "guardrails-policies")
		Expect(vol).NotTo(BeNil())
		Expect(vol.ConfigMap.Name).To(Equal("guardrails-policies"))
		Expect(dep.Spec.Template.Spec.Containers[0].VolumeMounts).To(ContainElement(
			corev1.VolumeMount{Name: "guardrails-policies", MountPath: "/etc/inference-gateway/guardrails", ReadOnly: true},
		))
	})

	DescribeTable("maps failMode onto the gateway's fail mode values",
		func(failMode, expected string) {
			r := newReconciler()
			dep := r.buildDeployment(ctx, makeGateway(&corev1alpha1.GuardrailsSpec{Enabled: true, FailMode: failMode}), false)
			env := dep.Spec.Template.Spec.Containers[0].Env
			Expect(env).To(ContainElement(corev1.EnvVar{Name: "GUARDRAILS_FAIL_MODE", Value: expected}))
		},
		Entry("deny fails closed", "deny", "closed"),
		Entry("allow fails open", "allow", "open"),
	)

	It("omits GUARDRAILS_FAIL_MODE when failMode is unset", func() {
		r := newReconciler()
		dep := r.buildDeployment(ctx, makeGateway(&corev1alpha1.GuardrailsSpec{Enabled: true}), false)
		Expect(hasEnv(dep.Spec.Template.Spec.Containers[0].Env, "GUARDRAILS_FAIL_MODE")).To(BeFalse())
	})
})

var _ = Describe("Gateway API gates", func() {
	ctx := context.Background()

	envOf := func(spec corev1alpha1.GatewaySpec) []corev1.EnvVar {
		r := &GatewayReconciler{Client: testutil.NewFakeClient(), Scheme: gatewayTestScheme}
		gateway := &corev1alpha1.Gateway{
			ObjectMeta: metav1.ObjectMeta{Name: "gw", Namespace: "default"},
			Spec:       spec,
		}
		return r.buildDeployment(ctx, gateway, false).Spec.Template.Spec.Containers[0].Env
	}

	DescribeTable("emits a gate variable only when its API is enabled",
		func(spec corev1alpha1.GatewaySpec, name string, want bool) {
			if want {
				Expect(envOf(spec)).To(ContainElement(corev1.EnvVar{Name: name, Value: "true"}))
				return
			}
			Expect(envOf(spec)).NotTo(ContainElement(HaveField("Name", name)))
		},
		Entry("audio unset", corev1alpha1.GatewaySpec{}, "AUDIO_ENABLED", false),
		Entry("audio disabled", corev1alpha1.GatewaySpec{Audio: &corev1alpha1.AudioSpec{}}, "AUDIO_ENABLED", false),
		Entry("audio enabled", corev1alpha1.GatewaySpec{Audio: &corev1alpha1.AudioSpec{Enabled: true}}, "AUDIO_ENABLED", true),
		Entry("transcriptions unset", corev1alpha1.GatewaySpec{}, "TRANSCRIPTIONS_ENABLED", false),
		Entry("transcriptions disabled", corev1alpha1.GatewaySpec{Transcriptions: &corev1alpha1.TranscriptionsSpec{}}, "TRANSCRIPTIONS_ENABLED", false),
		Entry("transcriptions enabled", corev1alpha1.GatewaySpec{Transcriptions: &corev1alpha1.TranscriptionsSpec{Enabled: true}}, "TRANSCRIPTIONS_ENABLED", true),
	)
})

var _ = Describe("Gateway MCP tool mode", func() {
	ctx := context.Background()

	buildEnv := func(mcp *corev1alpha1.MCPServersSpec) []corev1.EnvVar {
		r := &GatewayReconciler{Client: testutil.NewFakeClient(), Scheme: gatewayTestScheme}
		gw := &corev1alpha1.Gateway{
			ObjectMeta: metav1.ObjectMeta{Name: "gw", Namespace: "default"},
			Spec:       corev1alpha1.GatewaySpec{MCP: mcp},
		}
		return r.buildDeployment(ctx, gw, false).Spec.Template.Spec.Containers[0].Env
	}

	It("defaults MCP_TOOL_MODE to selector when unset", func() {
		env := buildEnv(&corev1alpha1.MCPServersSpec{Enabled: true})
		Expect(env).To(ContainElement(corev1.EnvVar{Name: "MCP_TOOL_MODE", Value: "selector"}))
	})

	It("emits the configured MCP_TOOL_MODE", func() {
		env := buildEnv(&corev1alpha1.MCPServersSpec{Enabled: true, ToolMode: "direct"})
		Expect(env).To(ContainElement(corev1.EnvVar{Name: "MCP_TOOL_MODE", Value: "direct"}))
	})

	It("omits MCP_TOOL_MODE when MCP is disabled", func() {
		Expect(findEnvVar(buildEnv(nil), "MCP_TOOL_MODE")).To(BeNil())
	})

	It("emits spec.mcp.healthCheck as MCP_POLLING_*", func() {
		env := buildEnv(&corev1alpha1.MCPServersSpec{Enabled: true, HealthCheck: &corev1alpha1.MCPHealthCheck{Enabled: false, Interval: "10s", Timeout: "2s"}})
		Expect(env).To(ContainElements(
			corev1.EnvVar{Name: "MCP_POLLING_ENABLED", Value: "false"},
			corev1.EnvVar{Name: "MCP_POLLING_INTERVAL", Value: "10s"},
			corev1.EnvVar{Name: "MCP_POLLING_TIMEOUT", Value: "2s"},
		))
	})

	It("leaves the gateway's polling defaults when healthCheck is unset", func() {
		Expect(findEnvVar(buildEnv(&corev1alpha1.MCPServersSpec{Enabled: true}), "MCP_POLLING_ENABLED")).To(BeNil())
	})
})

var _ = Describe("Gateway MCP resource URL", func() {
	ctx := context.Background()

	buildEnv := func(mcp *corev1alpha1.MCPServersSpec, routing *corev1alpha1.RoutingSpec) []corev1.EnvVar {
		r := &GatewayReconciler{Client: testutil.NewFakeClient(), Scheme: gatewayTestScheme}
		gw := &corev1alpha1.Gateway{
			ObjectMeta: metav1.ObjectMeta{Name: "gw", Namespace: "default"},
			Spec:       corev1alpha1.GatewaySpec{MCP: mcp, GatewayAPI: routing},
		}
		return r.buildDeployment(ctx, gw, false).Spec.Template.Spec.Containers[0].Env
	}

	routingWith := func(tls bool, hostnames ...gwapiv1.Hostname) *corev1alpha1.RoutingSpec {
		return &corev1alpha1.RoutingSpec{
			Enabled:   true,
			Gateway:   &corev1alpha1.RoutingGatewaySpec{TLS: &corev1alpha1.RoutingTLSSpec{Enabled: tls}},
			HTTPRoute: &corev1alpha1.RoutingHTTPRouteSpec{Hostnames: hostnames},
		}
	}

	It("emits the explicitly configured resourceUrl", func() {
		env := buildEnv(&corev1alpha1.MCPServersSpec{
			Enabled:     true,
			Expose:      true,
			ResourceURL: "https://api.example.com/mcp",
		}, routingWith(false, "internal.example.com"))
		Expect(env).To(ContainElement(corev1.EnvVar{Name: "MCP_RESOURCE_URL", Value: "https://api.example.com/mcp"}))
	})

	It("defaults to the first HTTPRoute hostname plus /mcp", func() {
		env := buildEnv(&corev1alpha1.MCPServersSpec{Enabled: true}, routingWith(true, "api.example.com", "other.example.com"))
		Expect(env).To(ContainElement(corev1.EnvVar{Name: "MCP_RESOURCE_URL", Value: "https://api.example.com/mcp"}))
	})

	It("uses http when routing TLS is disabled", func() {
		env := buildEnv(&corev1alpha1.MCPServersSpec{Enabled: true}, routingWith(false, "api.example.com"))
		Expect(env).To(ContainElement(corev1.EnvVar{Name: "MCP_RESOURCE_URL", Value: "http://api.example.com/mcp"}))
	})

	It("omits MCP_RESOURCE_URL for a wildcard hostname", func() {
		env := buildEnv(&corev1alpha1.MCPServersSpec{Enabled: true}, routingWith(true, "*.example.com"))
		Expect(findEnvVar(env, "MCP_RESOURCE_URL")).To(BeNil())
	})

	It("omits MCP_RESOURCE_URL when routing is disabled and nothing is set", func() {
		Expect(findEnvVar(buildEnv(&corev1alpha1.MCPServersSpec{Enabled: true}, nil), "MCP_RESOURCE_URL")).To(BeNil())
	})

	It("omits MCP_RESOURCE_URL when MCP is disabled", func() {
		Expect(findEnvVar(buildEnv(nil, routingWith(true, "api.example.com")), "MCP_RESOURCE_URL")).To(BeNil())
	})
})

var _ = Describe("Gateway service configuration", func() {
	ctx := context.Background()

	gatewayWith := func(svc *corev1alpha1.ServiceSpec) *corev1alpha1.Gateway {
		return &corev1alpha1.Gateway{
			ObjectMeta: metav1.ObjectMeta{Name: "gw", Namespace: "default"},
			Spec:       corev1alpha1.GatewaySpec{Service: svc},
		}
	}

	reconcileInto := func(r *GatewayReconciler, gw *corev1alpha1.Gateway) *corev1.Service {
		Expect(r.reconcileService(ctx, gw)).To(Succeed())
		svc := &corev1.Service{}
		Expect(r.Get(ctx, types.NamespacedName{Name: gw.Name, Namespace: gw.Namespace}, svc)).To(Succeed())
		return svc
	}

	It("applies the configured type and annotations on create", func() {
		r := &GatewayReconciler{Client: testutil.NewFakeClient(), Scheme: gatewayTestScheme}
		svc := reconcileInto(r, gatewayWith(&corev1alpha1.ServiceSpec{
			Type:        "LoadBalancer",
			Port:        8080,
			Annotations: map[string]string{"service.beta.kubernetes.io/aws-load-balancer-type": "nlb"},
		}))

		Expect(svc.Spec.Type).To(Equal(corev1.ServiceTypeLoadBalancer))
		Expect(svc.Annotations).To(HaveKeyWithValue("service.beta.kubernetes.io/aws-load-balancer-type", "nlb"))
	})

	It("defaults to ClusterIP when no service spec is given", func() {
		r := &GatewayReconciler{Client: testutil.NewFakeClient(), Scheme: gatewayTestScheme}
		Expect(reconcileInto(r, gatewayWith(nil)).Spec.Type).To(Equal(corev1.ServiceTypeClusterIP))
	})

	It("updates type and annotations when the spec changes", func() {
		r := &GatewayReconciler{Client: testutil.NewFakeClient(), Scheme: gatewayTestScheme}
		reconcileInto(r, gatewayWith(&corev1alpha1.ServiceSpec{
			Type:        "LoadBalancer",
			Port:        8080,
			Annotations: map[string]string{"example.com/test": "true"},
		}))

		svc := reconcileInto(r, gatewayWith(&corev1alpha1.ServiceSpec{
			Type:        "NodePort",
			Port:        8080,
			Annotations: map[string]string{"example.com/other": "1"},
		}))

		Expect(svc.Spec.Type).To(Equal(corev1.ServiceTypeNodePort))
		Expect(svc.Annotations).To(HaveKeyWithValue("example.com/other", "1"))
		Expect(svc.Annotations).NotTo(HaveKey("example.com/test"))
	})

	It("keeps node ports assigned by the API server", func() {
		r := &GatewayReconciler{Client: testutil.NewFakeClient(), Scheme: gatewayTestScheme}
		gw := gatewayWith(&corev1alpha1.ServiceSpec{Type: "NodePort", Port: 8080})

		svc := reconcileInto(r, gw)
		svc.Spec.Ports[0].NodePort = 31234
		Expect(r.Update(ctx, svc)).To(Succeed())

		Expect(reconcileInto(r, gw).Spec.Ports[0].NodePort).To(Equal(int32(31234)))
	})
})

var _ = Describe("Gateway server and telemetry configuration", func() {
	ctx := context.Background()

	containerOf := func(gw *corev1alpha1.Gateway) corev1.Container {
		r := &GatewayReconciler{Client: testutil.NewFakeClient(), Scheme: gatewayTestScheme}
		return r.buildDeployment(ctx, gw, false).Spec.Template.Spec.Containers[0]
	}

	gatewayWith := func(spec corev1alpha1.GatewaySpec) *corev1alpha1.Gateway {
		return &corev1alpha1.Gateway{
			ObjectMeta: metav1.ObjectMeta{Name: "gw", Namespace: "default"},
			Spec:       spec,
		}
	}

	volumeOf := func(gw *corev1alpha1.Gateway, name string) *corev1.Volume {
		r := &GatewayReconciler{Client: testutil.NewFakeClient(), Scheme: gatewayTestScheme}
		vols := r.buildDeployment(ctx, gw, false).Spec.Template.Spec.Volumes
		for i := range vols {
			if vols[i].Name == name {
				return &vols[i]
			}
		}
		return nil
	}

	It("emits the default host and port when no server spec is given", func() {
		env := containerOf(gatewayWith(corev1alpha1.GatewaySpec{})).Env
		Expect(env).To(ContainElement(corev1.EnvVar{Name: "SERVER_HOST", Value: "0.0.0.0"}))
		Expect(env).To(ContainElement(corev1.EnvVar{Name: "SERVER_PORT", Value: "8080"}))
	})

	It("emits SERVER_PORT matching the container port and probes", func() {
		container := containerOf(gatewayWith(corev1alpha1.GatewaySpec{
			Server: &corev1alpha1.ServerSpec{Host: "127.0.0.1", Port: 9000},
		}))

		Expect(container.Env).To(ContainElement(corev1.EnvVar{Name: "SERVER_HOST", Value: "127.0.0.1"}))
		Expect(container.Env).To(ContainElement(corev1.EnvVar{Name: "SERVER_PORT", Value: "9000"}))
		Expect(container.Ports[0].ContainerPort).To(Equal(int32(9000)))
		Expect(container.LivenessProbe.HTTPGet.Port.IntValue()).To(Equal(9000))
		Expect(container.ReadinessProbe.HTTPGet.Port.IntValue()).To(Equal(9000))
	})

	It("passes spec.server.timeouts and spec.mcp.timeouts.request to the gateway", func() {
		env := containerOf(gatewayWith(corev1alpha1.GatewaySpec{
			Server: &corev1alpha1.ServerSpec{
				Timeouts: &corev1alpha1.ServerTimeouts{Read: "5s", Write: "6s", Idle: "10s"},
			},
			MCP: &corev1alpha1.MCPServersSpec{
				Enabled:  true,
				Timeouts: &corev1alpha1.MCPTimeouts{Request: "2s"},
			},
		})).Env

		Expect(env).To(ContainElements(
			corev1.EnvVar{Name: "SERVER_READ_TIMEOUT", Value: "5s"},
			corev1.EnvVar{Name: "SERVER_WRITE_TIMEOUT", Value: "6s"},
			corev1.EnvVar{Name: "SERVER_IDLE_TIMEOUT", Value: "10s"},
			corev1.EnvVar{Name: "MCP_REQUEST_TIMEOUT", Value: "2s"},
		))
	})

	It("leaves the timeouts to the gateway defaults when they are unset", func() {
		for _, e := range containerOf(gatewayWith(corev1alpha1.GatewaySpec{
			Server: &corev1alpha1.ServerSpec{Timeouts: &corev1alpha1.ServerTimeouts{Read: "5s"}},
			MCP:    &corev1alpha1.MCPServersSpec{Enabled: true},
		})).Env {
			Expect(e.Name).NotTo(BeElementOf("SERVER_WRITE_TIMEOUT", "SERVER_IDLE_TIMEOUT", "MCP_REQUEST_TIMEOUT"))
		}
	})

	It("emits TELEMETRY_METRICS_PORT only when metrics are enabled", func() {
		gw := gatewayWith(corev1alpha1.GatewaySpec{
			Telemetry: &corev1alpha1.TelemetrySpec{
				Enabled: true,
				Metrics: &corev1alpha1.MetricsSpec{Enabled: true, Port: 9465},
			},
		})
		Expect(containerOf(gw).Env).To(ContainElement(corev1.EnvVar{Name: "TELEMETRY_METRICS_PORT", Value: "9465"}))

		disabled := gatewayWith(corev1alpha1.GatewaySpec{
			Telemetry: &corev1alpha1.TelemetrySpec{Enabled: true},
		})
		for _, e := range containerOf(disabled).Env {
			Expect(e.Name).NotTo(Equal("TELEMETRY_METRICS_PORT"))
		}
	})

	It("defaults TELEMETRY_METRICS_PORT to the metrics container port", func() {
		gw := gatewayWith(corev1alpha1.GatewaySpec{
			Telemetry: &corev1alpha1.TelemetrySpec{
				Enabled: true,
				Metrics: &corev1alpha1.MetricsSpec{Enabled: true},
			},
		})
		container := containerOf(gw)
		Expect(container.Env).To(ContainElement(corev1.EnvVar{Name: "TELEMETRY_METRICS_PORT", Value: "9464"}))
		Expect(container.Ports).To(ContainElement(corev1.ContainerPort{ContainerPort: 9464, Name: "metrics"}))
	})

	It("binds metrics to all interfaces regardless of the server host", func() {
		gw := gatewayWith(corev1alpha1.GatewaySpec{
			Server: &corev1alpha1.ServerSpec{Host: "127.0.0.1"},
			Telemetry: &corev1alpha1.TelemetrySpec{
				Enabled: true,
				Metrics: &corev1alpha1.MetricsSpec{Enabled: true},
			},
		})
		Expect(containerOf(gw).Env).To(ContainElement(corev1.EnvVar{Name: "TELEMETRY_METRICS_HOST", Value: "0.0.0.0"}))
	})

	It("emits TELEMETRY_METRICS_HOST from spec.telemetry.metrics.host", func() {
		gw := gatewayWith(corev1alpha1.GatewaySpec{
			Telemetry: &corev1alpha1.TelemetrySpec{
				Enabled: true,
				Metrics: &corev1alpha1.MetricsSpec{Enabled: true, Host: "10.0.0.5"},
			},
		})
		Expect(containerOf(gw).Env).To(ContainElement(corev1.EnvVar{Name: "TELEMETRY_METRICS_HOST", Value: "10.0.0.5"}))
	})

	It("emits TELEMETRY_TEAM_FROM_CLAIM only when it is set", func() {
		gw := gatewayWith(corev1alpha1.GatewaySpec{
			Telemetry: &corev1alpha1.TelemetrySpec{Enabled: true, TeamFromClaim: "team"},
		})
		Expect(containerOf(gw).Env).To(ContainElement(corev1.EnvVar{Name: "TELEMETRY_TEAM_FROM_CLAIM", Value: "team"}))

		unset := gatewayWith(corev1alpha1.GatewaySpec{
			Telemetry: &corev1alpha1.TelemetrySpec{Enabled: true},
		})
		for _, e := range containerOf(unset).Env {
			Expect(e.Name).NotTo(Equal("TELEMETRY_TEAM_FROM_CLAIM"))
		}
	})

	It("probes over HTTPS on the single server port when TLS is enabled", func() {
		container := containerOf(gatewayWith(corev1alpha1.GatewaySpec{
			Server: &corev1alpha1.ServerSpec{Port: 8443, TLS: &corev1alpha1.TLSConfig{Enabled: true}},
		}))

		Expect(container.Ports).To(Equal([]corev1.ContainerPort{{ContainerPort: 8443, Name: "https"}}))
		Expect(container.LivenessProbe.HTTPGet.Scheme).To(Equal(corev1.URISchemeHTTPS))
		Expect(container.ReadinessProbe.HTTPGet.Scheme).To(Equal(corev1.URISchemeHTTPS))
		Expect(container.ReadinessProbe.HTTPGet.Port.IntValue()).To(Equal(8443))
	})

	It("keeps the probes on HTTP and exposes no 8443 port when TLS is off", func() {
		container := containerOf(gatewayWith(corev1alpha1.GatewaySpec{}))

		Expect(container.Ports).To(Equal([]corev1.ContainerPort{{ContainerPort: 8080, Name: "http"}}))
		Expect(container.LivenessProbe.HTTPGet.Scheme).To(Equal(corev1.URISchemeHTTP))
	})

	It("serves the Service on the server port under TLS, with no phantom 8443 port", func() {
		svc := desiredService(ctx, gatewayWith(corev1alpha1.GatewaySpec{
			Server: &corev1alpha1.ServerSpec{TLS: &corev1alpha1.TLSConfig{Enabled: true}},
		}))

		Expect(svc.Spec.Ports).To(HaveLen(1))
		Expect(svc.Spec.Ports[0].Port).To(Equal(int32(8080)))
		Expect(svc.Spec.Ports[0].Name).To(Equal("https"))
		Expect(svc.Spec.Ports[0].TargetPort).To(Equal(intstr.FromString("https")))
	})

	It("points the TLS path env vars at the conventional Secret mount by default", func() {
		gw := gatewayWith(corev1alpha1.GatewaySpec{
			Server: &corev1alpha1.ServerSpec{Port: 8080, TLS: &corev1alpha1.TLSConfig{Enabled: true}},
		})

		Expect(containerOf(gw).Env).To(ContainElements(
			corev1.EnvVar{Name: "SERVER_TLS_CERT_PATH", Value: "/app/tls/tls.crt"},
			corev1.EnvVar{Name: "SERVER_TLS_KEY_PATH", Value: "/app/tls/tls.key"},
		))
		Expect(volumeOf(gw, "inference-gateway-tls").Secret.SecretName).To(Equal("inference-gateway-tls"))
	})

	It("mounts certificateRef and keyRef and points the env vars at them", func() {
		gw := gatewayWith(corev1alpha1.GatewaySpec{
			Server: &corev1alpha1.ServerSpec{
				Port: 8080,
				TLS: &corev1alpha1.TLSConfig{
					Enabled: true,
					CertificateRef: &corev1.SecretKeySelector{
						LocalObjectReference: corev1.LocalObjectReference{Name: "my-certs"},
						Key:                  "server.pem",
					},
					KeyRef: &corev1.SecretKeySelector{
						LocalObjectReference: corev1.LocalObjectReference{Name: "my-keys"},
						Key:                  "server-key.pem",
					},
				},
			},
		})

		Expect(containerOf(gw).Env).To(ContainElements(
			corev1.EnvVar{Name: "SERVER_TLS_CERT_PATH", Value: "/app/tls/cert/server.pem"},
			corev1.EnvVar{Name: "SERVER_TLS_KEY_PATH", Value: "/app/tls/key/server-key.pem"},
		))
		Expect(volumeOf(gw, "tls-cert").Secret.SecretName).To(Equal("my-certs"))
		Expect(volumeOf(gw, "tls-key").Secret.SecretName).To(Equal("my-keys"))
		Expect(volumeOf(gw, "inference-gateway-tls")).To(BeNil())
		Expect(containerOf(gw).VolumeMounts).To(ContainElement(corev1.VolumeMount{
			Name:      "tls-cert",
			MountPath: "/app/tls/cert",
			ReadOnly:  true,
		}))
	})

	It("emits no TLS path env vars when TLS is disabled", func() {
		for _, e := range containerOf(gatewayWith(corev1alpha1.GatewaySpec{})).Env {
			Expect(e.Name).NotTo(HavePrefix("SERVER_TLS_"))
		}
	})

	It("mounts clientCARef, sets SERVER_TLS_CLIENT_CA_PATH and probes over TCP", func() {
		gw := gatewayWith(corev1alpha1.GatewaySpec{
			Server: &corev1alpha1.ServerSpec{
				Port: 8443,
				TLS: &corev1alpha1.TLSConfig{
					Enabled: true,
					ClientCARef: &corev1.SecretKeySelector{
						LocalObjectReference: corev1.LocalObjectReference{Name: "gateway-server-tls"},
						Key:                  "ca.crt",
					},
				},
			},
		})
		container := containerOf(gw)

		Expect(container.Env).To(ContainElement(corev1.EnvVar{
			Name:  "SERVER_TLS_CLIENT_CA_PATH",
			Value: "/app/tls/client-ca/ca.crt",
		}))
		Expect(volumeOf(gw, "tls-client-ca").Secret.SecretName).To(Equal("gateway-server-tls"))
		Expect(container.VolumeMounts).To(ContainElement(corev1.VolumeMount{
			Name:      "tls-client-ca",
			MountPath: "/app/tls/client-ca",
			ReadOnly:  true,
		}))
		Expect(container.LivenessProbe.HTTPGet).To(BeNil())
		Expect(container.LivenessProbe.TCPSocket.Port.IntValue()).To(Equal(8443))
		Expect(container.ReadinessProbe.TCPSocket.Port.IntValue()).To(Equal(8443))
	})

	It("mounts spec.client.tls and points the CLIENT_TLS_* env vars at it", func() {
		gw := gatewayWith(corev1alpha1.GatewaySpec{
			Client: &corev1alpha1.ClientSpec{
				TLS: &corev1alpha1.ClientTLSConfig{
					CARef: &corev1.SecretKeySelector{
						LocalObjectReference: corev1.LocalObjectReference{Name: "provider-ca"},
						Key:                  "ca.crt",
					},
					CertificateRef: &corev1.SecretKeySelector{
						LocalObjectReference: corev1.LocalObjectReference{Name: "gateway-client-tls"},
						Key:                  "tls.crt",
					},
					KeyRef: &corev1.SecretKeySelector{
						LocalObjectReference: corev1.LocalObjectReference{Name: "gateway-client-tls"},
						Key:                  "tls.key",
					},
				},
			},
		})
		container := containerOf(gw)

		Expect(container.Env).To(ContainElements(
			corev1.EnvVar{Name: "CLIENT_TLS_CA_PATH", Value: "/app/tls/client/ca/ca.crt"},
			corev1.EnvVar{Name: "CLIENT_TLS_CERT_PATH", Value: "/app/tls/client/cert/tls.crt"},
			corev1.EnvVar{Name: "CLIENT_TLS_KEY_PATH", Value: "/app/tls/client/key/tls.key"},
		))
		Expect(volumeOf(gw, "client-tls-ca").Secret.SecretName).To(Equal("provider-ca"))
		Expect(volumeOf(gw, "client-tls-cert").Secret.Items).To(Equal([]corev1.KeyToPath{{Key: "tls.crt", Path: "tls.crt"}}))
		Expect(volumeOf(gw, "client-tls-key").Secret.SecretName).To(Equal("gateway-client-tls"))
		Expect(container.LivenessProbe.HTTPGet.Scheme).To(Equal(corev1.URISchemeHTTP))
	})

	It("emits no CLIENT_TLS_ env vars when spec.client.tls is unset", func() {
		for _, e := range containerOf(gatewayWith(corev1alpha1.GatewaySpec{})).Env {
			Expect(e.Name).NotTo(HavePrefix("CLIENT_TLS_"))
		}
	})
})

var _ = Describe("Gateway mutual TLS validation", func() {
	ctx := context.Background()

	secretRef := func(name, key string) *corev1.SecretKeySelector {
		return &corev1.SecretKeySelector{
			LocalObjectReference: corev1.LocalObjectReference{Name: name},
			Key:                  key,
		}
	}

	create := func(name string, spec corev1alpha1.GatewaySpec) error {
		return k8sClient.Create(ctx, &corev1alpha1.Gateway{
			ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "default"},
			Spec:       spec,
		})
	}

	It("rejects a server client CA without server TLS enabled", func() {
		err := create("mtls-no-server-tls", corev1alpha1.GatewaySpec{
			Server: &corev1alpha1.ServerSpec{
				TLS: &corev1alpha1.TLSConfig{ClientCARef: secretRef("gateway-server-tls", "ca.crt")},
			},
		})
		Expect(err).To(HaveOccurred())
		Expect(err.Error()).To(ContainSubstring("spec.server.tls.clientCARef needs spec.server.tls.enabled: true"))
	})

	It("accepts a server client CA alongside server TLS", func() {
		Expect(create("mtls-server-tls", corev1alpha1.GatewaySpec{
			Server: &corev1alpha1.ServerSpec{
				TLS: &corev1alpha1.TLSConfig{
					Enabled:     true,
					ClientCARef: secretRef("gateway-server-tls", "ca.crt"),
				},
			},
		})).To(Succeed())
	})

	It("rejects an outbound client certificate without its key", func() {
		err := create("mtls-cert-no-key", corev1alpha1.GatewaySpec{
			Client: &corev1alpha1.ClientSpec{
				TLS: &corev1alpha1.ClientTLSConfig{CertificateRef: secretRef("gateway-client-tls", "tls.crt")},
			},
		})
		Expect(err).To(HaveOccurred())
		Expect(err.Error()).To(ContainSubstring("spec.client.tls needs certificateRef and keyRef together"))
	})

	It("rejects an outbound client key without its certificate", func() {
		err := create("mtls-key-no-cert", corev1alpha1.GatewaySpec{
			Client: &corev1alpha1.ClientSpec{
				TLS: &corev1alpha1.ClientTLSConfig{KeyRef: secretRef("gateway-client-tls", "tls.key")},
			},
		})
		Expect(err).To(HaveOccurred())
		Expect(err.Error()).To(ContainSubstring("spec.client.tls needs certificateRef and keyRef together"))
	})

	It("accepts an outbound CA bundle on its own", func() {
		Expect(create("mtls-client-ca-only", corev1alpha1.GatewaySpec{
			Client: &corev1alpha1.ClientSpec{
				TLS: &corev1alpha1.ClientTLSConfig{CARef: secretRef("provider-ca", "ca.crt")},
			},
		})).To(Succeed())
	})
})

var _ = Describe("Gateway providers summary", func() {
	ctx := context.Background()

	gatewayWithProviders := func(ps ...corev1alpha1.ProviderSpec) *corev1alpha1.Gateway {
		return &corev1alpha1.Gateway{
			ObjectMeta: metav1.ObjectMeta{Name: "gw", Namespace: "default"},
			Spec:       corev1alpha1.GatewaySpec{Providers: ps},
		}
	}

	It("skips a provider without an env block instead of panicking", func() {
		gw := gatewayWithProviders(corev1alpha1.ProviderSpec{Name: "ollama", Enabled: true})
		r := &GatewayReconciler{Client: testutil.NewFakeClient(gw), Scheme: gatewayTestScheme}

		Expect(r.updateProvidersSummary(ctx, gw)).To(Succeed())
		Expect(gw.Status.ProviderSummary).To(BeEmpty())
	})

	It("lists an enabled provider whose secret holds the API key", func() {
		gw := gatewayWithProviders(
			corev1alpha1.ProviderSpec{Name: "ollama", Enabled: true},
			corev1alpha1.ProviderSpec{
				Name:    "openai",
				Enabled: true,
				Env: &[]corev1.EnvVar{{
					Name: "OPENAI_API_KEY",
					ValueFrom: &corev1.EnvVarSource{
						SecretKeyRef: &corev1.SecretKeySelector{
							LocalObjectReference: corev1.LocalObjectReference{Name: "openai-secret"},
							Key:                  "apiKey",
						},
					},
				}},
			},
		)
		secret := &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{Name: "openai-secret", Namespace: "default"},
			Data:       map[string][]byte{"apiKey": []byte("sk-test")},
		}
		r := &GatewayReconciler{Client: testutil.NewFakeClient(gw, secret), Scheme: gatewayTestScheme}

		Expect(r.updateProvidersSummary(ctx, gw)).To(Succeed())
		Expect(gw.Status.ProviderSummary).To(Equal("openai"))
	})
})

var _ = Describe("Gateway scaling with its Orchestrators", func() {
	ctx := context.Background()

	gw := testutil.NewGateway("gw", "default", testutil.WithGatewayReplicas(2))

	makeOrchestrator := func(name, ref string, mode corev1alpha1.SandboxOperatingMode) *corev1alpha1.Orchestrator {
		orch := &corev1alpha1.Orchestrator{
			ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "default"},
			Spec: corev1alpha1.OrchestratorSpec{
				Image:   "ghcr.io/inference-gateway/cli:latest",
				Runtime: corev1alpha1.RuntimeSandbox,
				Sandbox: &corev1alpha1.OrchestratorSandboxSpec{OperatingMode: mode},
			},
		}
		if ref != "" {
			orch.Spec.Gateway = &corev1alpha1.OrchestratorGatewaySpec{Ref: ref}
		}
		return orch
	}

	parked := func(objs ...client.Object) bool {
		r := &GatewayReconciler{Client: testutil.NewFakeClient(objs...), Scheme: gatewayTestScheme}
		isParked, err := r.gatewayParked(ctx, gw)
		Expect(err).NotTo(HaveOccurred())
		return isParked
	}

	replicasOf := func(isParked bool, hpa *corev1alpha1.HPASpec) *int32 {
		gateway := gw.DeepCopy()
		gateway.Spec.HPA = hpa
		deployment := &appsv1.Deployment{}
		(&GatewayReconciler{}).setDeploymentReplicas(gateway, deployment, isParked)
		return deployment.Spec.Replicas
	}

	It("parks the Gateway once every Orchestrator referencing it is suspended", func() {
		Expect(parked(
			makeOrchestrator("one", "gw", corev1alpha1.SandboxSuspended),
			makeOrchestrator("two", "gw", corev1alpha1.SandboxSuspended),
		)).To(BeTrue())
		Expect(replicasOf(true, nil)).To(HaveValue(Equal(int32(0))))
	})

	It("keeps the Gateway running while one of them runs", func() {
		Expect(parked(
			makeOrchestrator("one", "gw", corev1alpha1.SandboxSuspended),
			makeOrchestrator("two", "gw", corev1alpha1.SandboxRunning),
		)).To(BeFalse())
	})

	It("leaves a Gateway no Orchestrator references alone", func() {
		Expect(parked()).To(BeFalse())
		Expect(parked(makeOrchestrator("other", "other-gw", corev1alpha1.SandboxSuspended))).To(BeFalse())
		Expect(parked(makeOrchestrator("no-gateway", "", corev1alpha1.SandboxSuspended))).To(BeFalse())
		Expect(replicasOf(false, nil)).To(HaveValue(Equal(int32(2))))
		Expect(replicasOf(false, &corev1alpha1.HPASpec{Enabled: true})).To(BeNil())
	})

	It("takes the HPA out of the way of a parked Gateway", func() {
		Expect(replicasOf(true, &corev1alpha1.HPASpec{Enabled: true})).To(HaveValue(Equal(int32(0))))

		deployment := &appsv1.Deployment{ObjectMeta: metav1.ObjectMeta{Name: "gw", Namespace: "default"}}
		hpa := &autoscalingv2.HorizontalPodAutoscaler{
			ObjectMeta: metav1.ObjectMeta{Name: "gw-hpa", Namespace: "default"},
		}
		gateway := gw.DeepCopy()
		gateway.Spec.HPA = &corev1alpha1.HPASpec{Enabled: true}
		r := &GatewayReconciler{Client: testutil.NewFakeClient(gateway, hpa), Scheme: gatewayTestScheme}

		Expect(r.reconcileHPA(ctx, gateway, deployment, true)).To(Succeed())
		err := r.Get(ctx, types.NamespacedName{Name: "gw-hpa", Namespace: "default"}, hpa)
		Expect(err).To(HaveOccurred())
	})

	It("maps an Orchestrator event to the Gateway it references", func() {
		Expect(orchestratorToGatewayRequests(ctx, makeOrchestrator("one", "gw", corev1alpha1.SandboxRunning))).
			To(ConsistOf(reconcile.Request{NamespacedName: types.NamespacedName{Name: "gw", Namespace: "default"}}))
		Expect(orchestratorToGatewayRequests(ctx, makeOrchestrator("one", "", corev1alpha1.SandboxRunning))).To(BeEmpty())
		Expect(orchestratorToGatewayRequests(ctx, gw)).To(BeEmpty())
	})
})
