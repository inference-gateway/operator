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

package v1alpha1

import (
	autoscalingv2 "k8s.io/api/autoscaling/v2"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	gwapiv1 "sigs.k8s.io/gateway-api/apis/v1"
)

// GatewaySpec defines the desired state of Gateway.
type GatewaySpec struct {
	// Replicas is the number of gateway instances to run
	// +optional
	// +kubebuilder:default=1
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=100
	Replicas *int32 `json:"replicas,omitempty"`

	// Image is the container image to use for the gateway deployment
	// +optional
	// +kubebuilder:default="ghcr.io/inference-gateway/inference-gateway:0.71.2"
	Image string `json:"image,omitempty"`

	// Environment defines the environment type (development, staging, production)
	// +optional
	// +kubebuilder:default="production"
	// +kubebuilder:validation:Enum=development;staging;production
	Environment string `json:"environment,omitempty"`

	// Telemetry configuration for observability
	// +optional
	Telemetry *TelemetrySpec `json:"telemetry,omitempty"`

	// Server configuration. Defaults to an empty object so the nested host
	// (0.0.0.0) and port (8080) defaults apply even when server is omitted.
	// +optional
	// +kubebuilder:default={}
	Server *ServerSpec `json:"server,omitempty"`

	// Client configures the outbound HTTP client the gateway uses to reach providers
	// +optional
	Client *ClientSpec `json:"client,omitempty"`

	// Authentication configuration
	// +optional
	Auth *AuthSpec `json:"auth,omitempty"`

	// Provider configurations for AI/ML backends
	// +optional
	Providers []ProviderSpec `json:"providers,omitempty"`

	// MCP (Model Context Protocol) configuration
	// +optional
	MCP *MCPServersSpec `json:"mcp,omitempty"`

	// A2A (Agent-to-Agent) configuration
	// +optional
	A2A *A2ASpec `json:"a2a,omitempty"`

	// Audio configures the gateway's Audio API. Defaults to disabled so the
	// Audio column of the resource table always shows a value.
	// +optional
	// +kubebuilder:default={enabled: false}
	Audio *AudioSpec `json:"audio,omitempty"`

	// Transcriptions configures the gateway's Transcriptions API, served by
	// its built-in whisper.cpp engine. Independent of Audio, so turning it
	// on never downloads the speech synthesis models.
	// +optional
	Transcriptions *TranscriptionsSpec `json:"transcriptions,omitempty"`

	// Resource requirements for the gateway pods
	// +optional
	Resources *ResourceRequirements `json:"resources,omitempty"`

	// Service configuration
	// +optional
	Service *ServiceSpec `json:"service,omitempty"`

	// GatewayAPI configures north-south traffic using the Kubernetes Gateway
	// API (gateway.networking.k8s.io). Successor to the removed Ingress field.
	// +optional
	GatewayAPI *RoutingSpec `json:"gatewayAPI,omitempty"`

	// Routing configures gateway-native round-robin model routing
	// (ROUTING_ENABLED / ROUTING_CONFIG_PATH).
	// +optional
	Routing *ModelRoutingSpec `json:"routing,omitempty"`

	// HPA (Horizontal Pod Autoscaler) configuration
	// +optional
	HPA *HPASpec `json:"hpa,omitempty"`

	// ServiceAccount configuration for RBAC
	// +optional
	ServiceAccount *ServiceAccountSpec `json:"serviceAccount,omitempty"`

	// Guardrails configuration for OPA/Rego policy enforcement
	// +optional
	Guardrails *GuardrailsSpec `json:"guardrails,omitempty"`

	// Pod customizes the pods of the gateway deployment (labels, annotations,
	// nodeSelector, tolerations, affinity)
	// +optional
	Pod *PodSpec `json:"pod,omitempty"`
}

// ServiceAccountSpec contains service account configuration for RBAC
type ServiceAccountSpec struct {
	// Create specifies whether to create a service account
	// +optional
	// +kubebuilder:default=true
	Create bool `json:"create,omitempty"`

	// Name is the name of the service account to use
	// If not set and create is true, a name is generated using the gateway name
	// +optional
	Name string `json:"name,omitempty"`
}

type HPASpec struct {
	// Enable HPA for the gateway deployment
	// +optional
	// +kubebuilder:default=false
	Enabled bool `json:"enabled,omitempty"`

	// Configures the Horizontal Pod Autoscaler for the gateway deployment
	// +optional
	Config *CustomHorizontalPodAutoscalerSpec `json:"config,omitempty"`
}

type CustomHorizontalPodAutoscalerSpec struct {
	// scaleTargetRef points to the target resource to scale, and is used to the pods for which metrics
	// should be collected, as well as to actually change the replica count.
	// +optional
	ScaleTargetRef *autoscalingv2.CrossVersionObjectReference `json:"scaleTargetRef" protobuf:"bytes,1,opt,name=scaleTargetRef"`

	// minReplicas is the lower limit for the number of replicas to which the autoscaler
	// can scale down.  It defaults to 1 pod.  minReplicas is allowed to be 0 if the
	// alpha feature gate HPAScaleToZero is enabled and at least one Object or External
	// metric is configured.  Scaling is active as long as at least one metric value is
	// available.
	// +optional
	MinReplicas *int32 `json:"minReplicas,omitempty" protobuf:"varint,2,opt,name=minReplicas"`

	// maxReplicas is the upper limit for the number of replicas to which the autoscaler can scale up.
	// It cannot be less that minReplicas.
	MaxReplicas int32 `json:"maxReplicas" protobuf:"varint,3,opt,name=maxReplicas"`

	// metrics contains the specifications for which to use to calculate the
	// desired replica count (the maximum replica count across all metrics will
	// be used).  The desired replica count is calculated multiplying the
	// ratio between the target value and the current value by the current
	// number of pods.  Ergo, metrics used must decrease as the pod count is
	// increased, and vice-versa.  See the individual metric source types for
	// more information about how each type of metric must respond.
	// If not set, the default metric will be set to 80% average CPU utilization.
	// +listType=atomic
	// +optional
	Metrics []autoscalingv2.MetricSpec `json:"metrics,omitempty" protobuf:"bytes,4,rep,name=metrics"`

	// behavior configures the scaling behavior of the target
	// in both Up and Down directions (scaleUp and scaleDown fields respectively).
	// If not set, the default HPAScalingRules for scale up and scale down are used.
	// +optional
	Behavior *autoscalingv2.HorizontalPodAutoscalerBehavior `json:"behavior,omitempty" protobuf:"bytes,5,opt,name=behavior"`
}

// TelemetrySpec contains telemetry and observability configuration.
// The traces/metrics exporter blocks follow the OpenTelemetry SDK
// declarative-config model shared with ADL v0.19.0: each signal nests an
// exporter and the single key beneath it selects the exporter (otlp = push,
// prometheus = pull). Omitting a signal disables it.
type TelemetrySpec struct {
	// Enable telemetry collection. Master switch mapped to the Go ADK's
	// A2A_TELEMETRY_ENABLED - when false the traces/metrics exporter blocks are ignored.
	// +optional
	// +kubebuilder:default=false
	Enabled bool `json:"enabled,omitempty"`

	// Traces configures the tracing (spans) signal exporter.
	// +optional
	Traces *TracesSpec `json:"traces,omitempty"`

	// Metrics configuration
	// +optional
	// +kubebuilder:default={enabled: false, port: 9464}
	Metrics *MetricsSpec `json:"metrics,omitempty"`

	// TeamFromClaim names the claim in the caller's verified bearer token whose
	// string value becomes the team label of the gateway's own metrics
	// (TELEMETRY_TEAM_FROM_CLAIM). Needs auth.enabled - without a verified
	// token the label stays "unknown".
	// +optional
	TeamFromClaim string `json:"teamFromClaim,omitempty"`

	// Receiver configures an OTLP receiver that the orchestrator exposes so
	// that other processes (e.g. the gateway, A2A agents) can push spans to
	// it. Only one process per pod can bind the receiver port - enabling both
	// receiver and channels causes a port conflict because agent subprocesses
	// spawned by the daemon would contend for it.
	// +optional
	Receiver *ReceiverSpec `json:"receiver,omitempty"`
}

// MetricsSpec contains metrics configuration
type MetricsSpec struct {
	// Enable metrics collection
	// +optional
	// +kubebuilder:default=false
	Enabled bool `json:"enabled,omitempty"`

	// Host is the interface the Gateway binds its metrics endpoint to
	// (TELEMETRY_METRICS_HOST). Defaults to 0.0.0.0 so the metrics Service
	// port stays reachable even when spec.server.host is narrower.
	// Gateway only - ignored by Agent and Orchestrator workloads.
	// +optional
	Host string `json:"host,omitempty"`

	// Port for metrics endpoint
	// +optional
	// +kubebuilder:default=9464
	// +kubebuilder:validation:Minimum=1024
	// +kubebuilder:validation:Maximum=65535
	Port int32 `json:"port,omitempty"`

	// Exporter selects how metrics leave the process (OTLP push or Prometheus
	// pull), following the OpenTelemetry declarative-config model. Consumed by
	// Agent workloads via the A2A_OTEL_* env vars.
	// +optional
	Exporter *MetricsExporterSpec `json:"exporter,omitempty"`
}

// TracesSpec configures the tracing (spans) signal.
type TracesSpec struct {
	// Exporter selects how spans leave the process. Omitting it disables tracing.
	// +optional
	Exporter *TracesExporterSpec `json:"exporter,omitempty"`
}

// TracesExporterSpec selects the traces exporter. Only OTLP is supported today.
type TracesExporterSpec struct {
	// OTLP push exporter for spans.
	// +optional
	OTLP *OTLPExporterSpec `json:"otlp,omitempty"`
}

// MetricsExporterSpec selects the metrics exporter. Set exactly one of otlp or prometheus.
type MetricsExporterSpec struct {
	// OTLP push exporter for metrics.
	// +optional
	OTLP *OTLPExporterSpec `json:"otlp,omitempty"`

	// Prometheus pull exporter for metrics (exposes a scrape endpoint).
	// +optional
	Prometheus *PrometheusExporterSpec `json:"prometheus,omitempty"`
}

// ReceiverSpec configures an OTLP receiver (listener) that the orchestrator
// exposes for other processes to push spans to. Only one process per pod can
// bind the receiver port.
type ReceiverSpec struct {
	// Enable the OTLP receiver. When true, the orchestrator controller sets
	// INFER_TELEMETRY_RECEIVER_ADDRESS=0.0.0.0:<port>, adds the containerPort,
	// and creates a Service targeting it.
	// +optional
	// +kubebuilder:default=false
	Enabled bool `json:"enabled,omitempty"`

	// Port is the OTLP HTTP port the receiver listens on.
	// +optional
	// +kubebuilder:default=4318
	// +kubebuilder:validation:Minimum=1024
	// +kubebuilder:validation:Maximum=65535
	Port int32 `json:"port,omitempty"`
}

// OTLPExporterSpec configures an OTLP push exporter for a single signal.
// The Go ADK exposes a single shared OTLP endpoint, so when both traces and
// metrics push over OTLP the endpoint wins (see agent_controller.go).
type OTLPExporterSpec struct {
	// Endpoint is the collector endpoint, e.g. http://localhost:4318.
	// Emitted as A2A_OTEL_EXPORTER_OTLP_ENDPOINT.
	// +optional
	Endpoint string `json:"endpoint,omitempty"`

	// Protocol is the OTLP wire protocol.
	// Emitted as A2A_OTEL_EXPORTER_OTLP_PROTOCOL.
	// +optional
	// +kubebuilder:validation:Enum=grpc;http/protobuf
	Protocol string `json:"protocol,omitempty"`
}

// PrometheusExporterSpec configures a Prometheus pull exporter (metrics only).
type PrometheusExporterSpec struct {
	// Host/interface the scrape endpoint binds to (empty = all interfaces).
	// Emitted as A2A_OTEL_EXPORTER_PROMETHEUS_HOST.
	// +optional
	Host string `json:"host,omitempty"`

	// Port the scrape endpoint listens on (OpenTelemetry default 9464).
	// Emitted as A2A_OTEL_EXPORTER_PROMETHEUS_PORT.
	// +optional
	// +kubebuilder:validation:Minimum=1024
	// +kubebuilder:validation:Maximum=65535
	Port int32 `json:"port,omitempty"`
}

// AuthSpec contains authentication configuration
type AuthSpec struct {
	// Enable authentication
	// +optional
	// +kubebuilder:default=false
	Enabled bool `json:"enabled,omitempty"`

	// Authentication provider type
	// +optional
	// +kubebuilder:default="oidc"
	// +kubebuilder:validation:Enum=oidc;jwt;basic
	Provider string `json:"provider,omitempty"`

	// OIDC configuration
	// +optional
	OIDC *OIDCSpec `json:"oidc,omitempty"`
}

// OIDCSpec contains OIDC authentication configuration
type OIDCSpec struct {
	// +optional
	// +kubebuilder:default="http://keycloak:8080/realms/inference-gateway-realm"
	IssuerURL string `json:"issuerUrl,omitempty"`

	// +optional
	// +kubebuilder:default="inference-gateway-client"
	ClientID string `json:"clientId,omitempty"`

	// Audiences lists the token aud values the gateway accepts, for example an
	// API identifier. Rendered comma-separated into AUTH_OIDC_AUDIENCE. When
	// empty the gateway falls back to ClientID.
	// +optional
	Audiences []string `json:"audiences,omitempty"`

	// Reference to a secret containing the client secret
	// +optional
	ClientSecretRef *corev1.SecretKeySelector `json:"clientSecretRef,omitempty"`

	// CACertRef references a ConfigMap key holding a PEM-encoded CA certificate
	// used to trust the OIDC issuer's TLS endpoint (e.g. a self-signed Keycloak).
	// When set, the operator mounts the certificate into the gateway pod and points
	// SSL_CERT_FILE at it so the Go runtime trusts the issuer during OIDC discovery.
	// +optional
	CACertRef *corev1.ConfigMapKeySelector `json:"caCertRef,omitempty"`
}

// ServerSpec contains server configuration settings
type ServerSpec struct {
	// Server host
	// +optional
	// +kubebuilder:default="0.0.0.0"
	Host string `json:"host,omitempty"`

	// Server port
	// +optional
	// +kubebuilder:default=8080
	// +kubebuilder:validation:Minimum=1024
	// +kubebuilder:validation:Maximum=65535
	Port int32 `json:"port,omitempty"`

	// Server timeouts
	// +optional
	Timeouts *ServerTimeouts `json:"timeouts,omitempty"`

	// TLS configuration
	// +optional
	TLS *TLSConfig `json:"tls,omitempty"`
}

// ServerTimeouts contains server timeout configurations
type ServerTimeouts struct {
	// Read timeout
	// +optional
	// +kubebuilder:default="60s"
	Read string `json:"read,omitempty"`

	// Write timeout
	// +optional
	// +kubebuilder:default="60s"
	Write string `json:"write,omitempty"`

	// Idle timeout
	// +optional
	// +kubebuilder:default="300s"
	Idle string `json:"idle,omitempty"`
}

// TLSConfig contains TLS certificate configuration
// +kubebuilder:validation:XValidation:rule="!has(self.clientCARef) || (has(self.enabled) && self.enabled)",message="spec.server.tls.clientCARef needs spec.server.tls.enabled: true"
type TLSConfig struct {
	// Enable TLS
	// +optional
	// +kubebuilder:default=false
	Enabled bool `json:"enabled,omitempty"`

	// Reference to a secret containing the TLS certificate
	// +optional
	CertificateRef *corev1.SecretKeySelector `json:"certificateRef,omitempty"`

	// Reference to a secret containing the TLS private key
	// +optional
	KeyRef *corev1.SecretKeySelector `json:"keyRef,omitempty"`

	// ClientCARef references a secret key holding a PEM CA bundle. When set the
	// gateway requires and verifies a client certificate signed by that bundle
	// (SERVER_TLS_CLIENT_CA_PATH), and the health probes switch to tcpSocket
	// because the kubelet cannot present a client certificate.
	// +optional
	ClientCARef *corev1.SecretKeySelector `json:"clientCARef,omitempty"`
}

// ClientSpec configures the gateway's outbound calls to providers.
type ClientSpec struct {
	// TLS configuration for outbound provider connections
	// +optional
	TLS *ClientTLSConfig `json:"tls,omitempty"`
}

// ClientTLSConfig configures the TLS material the gateway uses when calling
// providers - a private CA to trust, and a client certificate for provider mTLS.
// +kubebuilder:validation:XValidation:rule="has(self.certificateRef) == has(self.keyRef)",message="spec.client.tls needs certificateRef and keyRef together"
type ClientTLSConfig struct {
	// CARef references a secret key holding a PEM CA bundle trusted on top of the
	// system roots when calling providers (CLIENT_TLS_CA_PATH)
	// +optional
	CARef *corev1.SecretKeySelector `json:"caRef,omitempty"`

	// CertificateRef references a secret key holding the client certificate the
	// gateway presents to providers requiring mTLS (CLIENT_TLS_CERT_PATH)
	// +optional
	CertificateRef *corev1.SecretKeySelector `json:"certificateRef,omitempty"`

	// KeyRef references a secret key holding the client private key (CLIENT_TLS_KEY_PATH)
	// +optional
	KeyRef *corev1.SecretKeySelector `json:"keyRef,omitempty"`
}

// ProviderSpec contains configuration for a specific provider
type ProviderSpec struct {
	// Name of the secret
	// +required
	Name string `json:"name"`

	// Enable provider
	// +optional
	// +kubebuilder:default=true
	Enabled bool `json:"enabled,omitempty"`

	// Environment variables for the provider
	// +optional
	Env *[]corev1.EnvVar `json:"env,omitempty"`
}

// MCPServersSpec contains Model Context Protocol configuration
type MCPServersSpec struct {
	// Enable MCP integration
	// +optional
	// +kubebuilder:default=false
	Enabled bool `json:"enabled,omitempty"`

	// Expose MCP endpoints externally. Emitted as MCP_EXPOSE, which gates both
	// GET /v1/mcp/tools and the JSON-RPC 2.0 POST /mcp endpoint (MCP 2026-07-28
	// only, stateless). /mcp is root-level, not under /v1: it answers POST only
	// (405 otherwise, so never point a probe at it), rejects requests carrying
	// an Origin header with 403, and needs no session affinity. Proxies, Ingress
	// and HTTPRoutes in front of the gateway must forward MCP-Protocol-Version,
	// Mcp-Method and Mcp-Name unchanged or the endpoint fails with 400/-32020.
	// +optional
	// +kubebuilder:default=false
	Expose bool `json:"expose,omitempty"`

	// ResourceURL pins the canonical public /mcp URL the gateway advertises as
	// the RFC 9728 `resource` (served at GET /.well-known/oauth-protected-resource/mcp)
	// and in the resource_metadata of the 401 challenge. Emitted as MCP_RESOURCE_URL.
	// Defaults to "<scheme>://<first GatewayAPI HTTPRoute hostname>/mcp" when routing
	// is enabled - set it explicitly when the ingress rewrites scheme or Host, otherwise
	// the gateway derives the URL from the inbound request and advertises the wrong one.
	// +optional
	ResourceURL string `json:"resourceUrl,omitempty"`

	// ToolMode controls how MCP tools are exposed to the model. "selector" injects
	// two meta-tools (mcp_tools_get / mcp_tools_execute) and resolves discovery and
	// dispatch gateway-side - "direct" injects every tool schema on every request.
	// Emitted as MCP_TOOL_MODE.
	// +optional
	// +kubebuilder:validation:Enum=selector;direct
	// +kubebuilder:default=selector
	ToolMode string `json:"toolMode,omitempty"`

	// MCP client timeouts
	// +optional
	Timeouts *MCPTimeouts `json:"timeouts,omitempty"`

	// HealthCheck tunes how the gateway polls every MCP server with tools/list
	// and reconnects one that stops answering. Emitted as MCP_POLLING_*. Left
	// unset, the gateway polls every 30s with a 5s timeout.
	// +optional
	HealthCheck *MCPHealthCheck `json:"healthCheck,omitempty"`

	// MCP servers configuration. Static entries are unioned with any servers
	// discovered via ServiceDiscovery when both are configured, and rendered into
	// MCP_SERVERS as "<name>=<url>".
	// +optional
	Servers []MCPServer `json:"servers,omitempty"`

	// ServiceDiscovery configures automatic discovery of MCP CRs by label selector.
	// Discovered MCPs are appended to the static Servers list as "<metadata.name>=<url>",
	// deduped on URL, sorted for determinism, and exposed to the gateway pod via the
	// MCP_SERVERS env var. The MCP's metadata.name becomes the tool namespace, so its
	// tools are exposed to the model as mcp_<metadata.name>_<tool>.
	// +optional
	ServiceDiscovery *MCPServiceDiscoverySpec `json:"serviceDiscovery,omitempty"`
}

// MCPServiceDiscoverySpec configures automatic discovery of MCP CRs by label selector.
type MCPServiceDiscoverySpec struct {
	// Enabled toggles automatic discovery of MCP CRs.
	Enabled bool `json:"enabled"`

	// Namespace is the namespace to discover MCP CRs in.
	// Defaults to the Gateway's own namespace when empty.
	// +optional
	Namespace string `json:"namespace,omitempty"`

	// Selector filters which MCP CRs are discovered by their labels.
	// A nil or empty selector matches all MCP CRs in the namespace.
	// Supports matchLabels and matchExpressions.
	// +optional
	Selector *metav1.LabelSelector `json:"selector,omitempty"`
}

// A2ASpec contains Agent-to-Agent configuration. When enabled the gateway becomes an
// A2A server that publishes one merged card at GET /.well-known/agent-card.json and
// relays every POST /a2a call to the agent the request names.
type A2ASpec struct {
	// Enabled turns the gateway into an A2A server. Emitted as A2A_ENABLED.
	// +optional
	// +kubebuilder:default=false
	Enabled bool `json:"enabled,omitempty"`

	// Agents are static agent entries, unioned with any agents discovered via
	// ServiceDiscovery and rendered into A2A_AGENTS as "<name>=<url>".
	// +optional
	Agents []A2AAgent `json:"agents,omitempty"`

	// ServiceDiscovery configures automatic discovery of Agent CRs by label selector.
	// Discovered agents are appended to the static Agents list as "<metadata.name>=<url>",
	// deduped on URL and sorted for determinism.
	// +optional
	ServiceDiscovery *A2AServiceDiscoverySpec `json:"serviceDiscovery,omitempty"`

	// ResourceURL pins the canonical public /a2a URL the gateway publishes on its agent
	// card and as the RFC 9728 `resource` at GET /.well-known/oauth-protected-resource/a2a.
	// Emitted as A2A_RESOURCE_URL. Defaults to "<scheme>://<first GatewayAPI HTTPRoute
	// hostname>/a2a" - set it explicitly when the ingress rewrites scheme or Host.
	// +optional
	ResourceURL string `json:"resourceUrl,omitempty"`

	// Timeouts configures the A2A relay timeouts.
	// +optional
	Timeouts *A2ATimeouts `json:"timeouts,omitempty"`

	// CardRefreshInterval is how often agent cards are re-fetched in the background so
	// unreachable agents are retried and skill changes picked up. Emitted as
	// A2A_CARD_REFRESH_INTERVAL - "0" disables the background refresh.
	// +optional
	CardRefreshInterval string `json:"cardRefreshInterval,omitempty"`
}

// A2AAgent is a statically configured A2A agent.
type A2AAgent struct {
	// Name is the agent's alias in A2A_AGENTS ("<name>=<url>"). It prefixes the agent's
	// skill ids on the gateway card and every task id the gateway hands out. To be used
	// as an alias the name must match ^[a-z0-9_-]+$ and be unique across static and
	// discovered agents - otherwise the entry is rendered as a bare URL and the gateway
	// derives an alias from the host.
	// +required
	Name string `json:"name"`

	// URL is the agent's base URL. Per-agent credentials go in the URL as basic auth.
	// The gateway does not forward the caller's bearer token to agents.
	// +required
	URL string `json:"url"`
}

// A2AServiceDiscoverySpec configures automatic discovery of Agent CRs by label selector.
type A2AServiceDiscoverySpec struct {
	// Enabled toggles automatic discovery of Agent CRs.
	Enabled bool `json:"enabled"`

	// Namespace is the namespace to discover Agent CRs in.
	// Defaults to the Gateway's own namespace when empty.
	// +optional
	Namespace string `json:"namespace,omitempty"`

	// Selector filters which Agent CRs are discovered by their labels.
	// A nil or empty selector matches all Agent CRs in the namespace.
	// Supports matchLabels and matchExpressions.
	// +optional
	Selector *metav1.LabelSelector `json:"selector,omitempty"`
}

// A2ATimeouts contains timeout configurations for the A2A relay.
type A2ATimeouts struct {
	// Client is the timeout for one non-streaming call to an agent, including the agent
	// card fetch. Emitted as A2A_CLIENT_TIMEOUT.
	// +optional
	// +kubebuilder:default="30s"
	Client string `json:"client,omitempty"`

	// StreamIdle is the idle cutoff for a relayed stream: the relay closes when the agent
	// sends nothing for this long. Emitted as A2A_STREAM_IDLE_TIMEOUT - "0" disables it.
	// +optional
	// +kubebuilder:default="5m"
	StreamIdle string `json:"streamIdle,omitempty"`
}

// MCPTimeouts contains timeout configurations for MCP
// MCPHealthCheck configures the gateway's MCP server health polling.
type MCPHealthCheck struct {
	// Enable health polling (MCP_POLLING_ENABLED)
	// +optional
	// +kubebuilder:default=true
	Enabled bool `json:"enabled,omitempty"`

	// Interval between polls (MCP_POLLING_INTERVAL), such as "30s"
	// +optional
	Interval string `json:"interval,omitempty"`

	// Timeout for one poll (MCP_POLLING_TIMEOUT), such as "5s"
	// +optional
	Timeout string `json:"timeout,omitempty"`
}

type MCPTimeouts struct {
	// Client timeout
	// +optional
	// +kubebuilder:default="10s"
	Client string `json:"client,omitempty"`

	// Dial timeout
	// +optional
	// +kubebuilder:default="5s"
	Dial string `json:"dial,omitempty"`

	// TLS handshake timeout
	// +optional
	// +kubebuilder:default="5s"
	TLSHandshake string `json:"tlsHandshake,omitempty"`

	// Response header timeout
	// +optional
	// +kubebuilder:default="5s"
	ResponseHeader string `json:"responseHeader,omitempty"`

	// Request timeout
	// +optional
	// +kubebuilder:default="10s"
	Request string `json:"request,omitempty"`
}

// MCPServer contains MCP server configuration
type MCPServer struct {
	// Server name. Rendered as the server's alias in MCP_SERVERS ("<name>=<url>"), so
	// it becomes the tool namespace: tools are exposed to the model as mcp_<name>_<tool>.
	// To be used as an alias the name must match ^[a-z0-9_-]+$, be unique across static
	// and discovered servers, and must not be the reserved alias "tools" - otherwise the
	// entry is rendered as a bare URL and the gateway derives an alias from the host.
	// +required
	Name string `json:"name"`

	// Server URL
	// +required
	URL string `json:"url"`
}

// ResourceRequirements contains resource requirements for the gateway
type ResourceRequirements struct {
	// Resource requests
	// +optional
	Requests *ResourceList `json:"requests,omitempty"`

	// Resource limits
	// +optional
	Limits *ResourceList `json:"limits,omitempty"`
}

// ResourceList contains CPU and memory resource specifications
type ResourceList struct {
	// CPU resource specification
	// +optional
	CPU string `json:"cpu,omitempty"`

	// Memory resource specification
	// +optional
	Memory string `json:"memory,omitempty"`
}

// ServiceSpec contains service configuration
type ServiceSpec struct {
	// Service type
	// +optional
	// +kubebuilder:default="ClusterIP"
	// +kubebuilder:validation:Enum=ClusterIP;NodePort;LoadBalancer;ExternalName
	Type string `json:"type,omitempty"`

	// Service port
	// +optional
	// +kubebuilder:default=8080
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=65535
	Port int32 `json:"port,omitempty"`

	// Service annotations
	// +optional
	Annotations map[string]string `json:"annotations,omitempty"`
}

// RoutingSpec configures north-south traffic using the Kubernetes Gateway
// API. It is the v1alpha1 successor to the (removed) Ingress field. The "Gateway" it
// references is the upstream gateway.networking.k8s.io/v1.Gateway listener resource -
// NOT this CRD's own Gateway type.
type RoutingSpec struct {
	// Enable routing (operator-managed Gateway and/or HTTPRoute creation).
	// +optional
	// +kubebuilder:default=false
	Enabled bool `json:"enabled,omitempty"`

	// Gateway configures the upstream Gateway API Gateway resource.
	// If ParentRefs is set, the operator does NOT create a Gateway - it
	// only creates an HTTPRoute attached to the referenced parents.
	// +optional
	Gateway *RoutingGatewaySpec `json:"gateway,omitempty"`

	// HTTPRoute configures the HTTPRoute resource the operator creates
	// to bind incoming traffic to the gateway Service.
	// +optional
	HTTPRoute *RoutingHTTPRouteSpec `json:"httpRoute,omitempty"`
}

// RoutingGatewaySpec configures the upstream Gateway API Gateway resource
// (gateway.networking.k8s.io/v1.Gateway), not this CRD's Gateway type.
type RoutingGatewaySpec struct {
	// GatewayClassName selects the GatewayClass implementing the Gateway.
	// Ignored when ParentRefs is set.
	// +optional
	// +kubebuilder:default="envoy"
	GatewayClassName string `json:"gatewayClassName,omitempty"`

	// ParentRefs, when non-empty, switches the operator into advanced
	// mode: it does NOT create a Gateway and the HTTPRoute attaches to
	// these parents (typically a platform-team-managed shared Gateway).
	// +optional
	ParentRefs []gwapiv1.ParentReference `json:"parentRefs,omitempty"`

	// TLS terminates at the Gateway listener, not the HTTPRoute.
	// No effect in advanced mode (the shared Gateway owner controls TLS).
	// +optional
	TLS *RoutingTLSSpec `json:"tls,omitempty"`
}

// RoutingTLSSpec configures listener-level TLS termination.
type RoutingTLSSpec struct {
	// Enable TLS on the default listener.
	// +optional
	// +kubebuilder:default=false
	Enabled bool `json:"enabled,omitempty"`

	// Issuer is a cert-manager ClusterIssuer name. When set, the
	// cert-manager.io/cluster-issuer annotation is added to the Gateway.
	// Examples: "letsencrypt-prod", "letsencrypt-staging", "selfsigned-issuer"
	// +optional
	Issuer string `json:"issuer,omitempty"`

	// SecretName is the Secret referenced by the listener certificateRefs.
	// Auto-generated as "<gateway-name>-tls" if empty.
	// +optional
	SecretName string `json:"secretName,omitempty"`
}

// RoutingHTTPRouteSpec configures the HTTPRoute the operator owns.
type RoutingHTTPRouteSpec struct {
	// Hostnames the HTTPRoute matches. In default mode they also become
	// the hostnames of the operator-managed Gateway listener.
	// +optional
	Hostnames []gwapiv1.Hostname `json:"hostnames,omitempty"`
}

// ModelRoutingSpec configures gateway-native round-robin model routing over
// upstream provider pools (gateway env vars ROUTING_ENABLED / ROUTING_CONFIG_PATH).
// It is unrelated to RoutingSpec, which configures north-south Kubernetes Gateway API
// traffic. ModelRoutingSpec configures the gateway's model-alias -> provider/model pools.
type ModelRoutingSpec struct {
	// Enable model routing. Maps to ROUTING_ENABLED on the gateway container.
	// +optional
	// +kubebuilder:default=false
	Enabled bool `json:"enabled,omitempty"`

	// Config is the inline routing YAML (a `models:` map of alias -> ordered
	// provider/model deployment pool). The operator renders it into a ConfigMap
	// mounted at ROUTING_CONFIG_PATH. Mutually exclusive with ConfigMapRef.
	// +optional
	Config string `json:"config,omitempty"`

	// ConfigMapRef mounts an existing ConfigMap key holding the routing YAML
	// instead of rendering Config. Mutually exclusive with Config.
	// +optional
	ConfigMapRef *corev1.ConfigMapKeySelector `json:"configMapRef,omitempty"`
}

// AudioSpec contains the Audio API configuration: speech, sound effects and
// music under /v1/audio. The gateway serves none of them unless it is enabled.
type AudioSpec struct {
	// Enabled turns the Audio API on. Emitted as AUDIO_ENABLED.
	// +optional
	// +kubebuilder:default=false
	Enabled bool `json:"enabled,omitempty"`
}

// TranscriptionsSpec contains the Transcriptions API configuration:
// POST /v1/audio/transcriptions, transcribed in the pod by whisper.cpp with
// the local/whisper-tiny model the gateway downloads when it starts.
type TranscriptionsSpec struct {
	// Enabled turns the Transcriptions API on. Emitted as TRANSCRIPTIONS_ENABLED.
	// +optional
	// +kubebuilder:default=false
	Enabled bool `json:"enabled,omitempty"`
}

// GuardrailsSpec contains guardrails (OPA/Rego policy enforcement) configuration.
type GuardrailsSpec struct {
	// Enable guardrails policy enforcement
	// +optional
	// +kubebuilder:default=false
	Enabled bool `json:"enabled,omitempty"`

	// FailMode determines behavior when a policy evaluation fails
	// +optional
	// +kubebuilder:validation:Enum=deny;allow
	// +kubebuilder:default="deny"
	FailMode string `json:"failMode,omitempty"`

	// ExternalURL is the URL of an external OPA policy evaluation endpoint
	// +optional
	ExternalURL string `json:"externalUrl,omitempty"`

	// ExternalTimeout is the timeout for external OPA policy evaluation
	// +optional
	// +kubebuilder:default="5s"
	ExternalTimeout string `json:"externalTimeout,omitempty"`

	// ConfigMapRef references a ConfigMap containing Rego policy files
	// to be mounted into the policy directory
	// +optional
	ConfigMapRef *corev1.LocalObjectReference `json:"configMapRef,omitempty"`
}

// GatewayStatus defines the observed state of Gateway.
type GatewayStatus struct {
	// Current number of ready replicas
	// +optional
	ReadyReplicas int32 `json:"readyReplicas,omitempty"`

	// Current number of available replicas
	// +optional
	AvailableReplicas int32 `json:"availableReplicas,omitempty"`

	// Current deployment conditions
	// +optional
	Conditions []GatewayCondition `json:"conditions,omitempty"`

	// Phase represents the current phase of the Gateway
	// +optional
	// +kubebuilder:validation:Enum=Pending;Running;Failed;Unknown
	Phase string `json:"phase,omitempty"`

	// Message provides additional information about the current state
	// +optional
	Message string `json:"message,omitempty"`

	// ObservedGeneration is the most recent generation observed
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`

	// ProviderSummary is a comma-separated list of provider names
	// +optional
	ProviderSummary string `json:"providerSummary,omitempty"`

	// URL presents the address the gateway can be accessed at
	// If ingress is enabled, it will use the host from the ingress configuration
	// otherwise it will use the service URL
	// +optional
	URL string `json:"url,omitempty"`

	// ServiceAccountName is the name of the created service account
	// +optional
	ServiceAccountName string `json:"serviceAccountName,omitempty"`

	// MCPServers is the sorted list of MCP server entries (static + discovered) that
	// the gateway pod is configured with, each rendered as "<name>=<url>". Mirrors the
	// value of MCP_SERVERS passed to the container.
	// +optional
	MCPServers []string `json:"mcpServers,omitempty"`

	// MCPServerCount is the number of MCP servers (static + discovered) currently
	// wired into the gateway pod. Not omitempty so the column always renders as
	// a number (0 when MCP is disabled or no servers configured).
	MCPServerCount int32 `json:"mcpServerCount"`

	// A2AAgents is the sorted list of A2A agent entries (static + discovered) that the
	// gateway pod is configured with, each rendered as "<name>=<url>". Mirrors the value
	// of A2A_AGENTS passed to the container.
	// +optional
	A2AAgents []string `json:"a2aAgents,omitempty"`

	// A2AAgentCount is the number of A2A agents (static + discovered) currently wired
	// into the gateway pod. Not omitempty so the column always renders as a number
	// (0 when A2A is disabled or no agents configured).
	A2AAgentCount int32 `json:"a2aAgentCount"`
}

// GatewayCondition represents a condition of a Gateway deployment
type GatewayCondition struct {
	// Type of Gateway condition
	// +required
	// +kubebuilder:validation:Enum=Available;Progressing;ReplicaFailure
	Type string `json:"type"`

	// Status of the condition (True, False, Unknown)
	// +required
	// +kubebuilder:validation:Enum=True;False;Unknown
	Status string `json:"status"`

	// Last time the condition transitioned
	// +optional
	LastTransitionTime *metav1.Time `json:"lastTransitionTime,omitempty"`

	// Reason for the condition's last transition
	// +optional
	Reason string `json:"reason,omitempty"`

	// Human readable message indicating details about last transition
	// +optional
	Message string `json:"message,omitempty"`
}

// +kubebuilder:printcolumn:name="URL",type=string,JSONPath=".status.url",description="Kubernetes service DNS address"
// +kubebuilder:printcolumn:name="Port",type=integer,JSONPath=".spec.server.port",description="Gateway port"
// +kubebuilder:printcolumn:name="Providers",type=string,JSONPath=".status.providerSummary",description="Configured providers"
// +kubebuilder:printcolumn:name="MCPS",type=integer,JSONPath=".status.mcpServerCount",description="Number of MCP servers connected (static + discovered)"
// +kubebuilder:printcolumn:name="A2A",type=integer,JSONPath=".status.a2aAgentCount",description="Number of A2A agents registered (static + discovered)"
// +kubebuilder:printcolumn:name="Audio",type=boolean,JSONPath=".spec.audio.enabled",description="Whether the Audio API is enabled"
// +kubebuilder:printcolumn:name="AGE",type=date,JSONPath=".metadata.creationTimestamp",description="Age of the resource"
// +kubebuilder:object:root=true
// +kubebuilder:subresource:status

// Gateway is the Schema for the gateways API.
type Gateway struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   GatewaySpec   `json:"spec,omitempty"`
	Status GatewayStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// GatewayList contains a list of Gateway.
type GatewayList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Gateway `json:"items"`
}

func init() {
	SchemeBuilder.Register(&Gateway{}, &GatewayList{})
}
