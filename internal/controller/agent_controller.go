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
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	meta "k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	runtime "k8s.io/apimachinery/pkg/runtime"
	intstr "k8s.io/apimachinery/pkg/util/intstr"
	ptr "k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	client "sigs.k8s.io/controller-runtime/pkg/client"
	controllerutil "sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	handler "sigs.k8s.io/controller-runtime/pkg/handler"
	log "sigs.k8s.io/controller-runtime/pkg/log"

	corev1alpha1 "github.com/inference-gateway/operator/api/v1alpha1"
)

// AgentReconciler reconciles a Agent object
type AgentReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=core.inference-gateway.com,resources=agents,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=core.inference-gateway.com,resources=agents/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=core.inference-gateway.com,resources=agents/finalizers,verbs=update
// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=core,resources=services,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=core,resources=namespaces,verbs=get;list;watch

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
func (r *AgentReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	if !namespaceWatched(ctx, r.Client, req.Namespace) {
		logger.Info("skipping agent, namespace does not match WATCH_NAMESPACE_SELECTOR",
			"agent", req.NamespacedName, "namespace", req.Namespace,
			"selector", os.Getenv("WATCH_NAMESPACE_SELECTOR"))
		return ctrl.Result{}, nil
	}

	var agent corev1alpha1.Agent
	if err := r.Get(ctx, req.NamespacedName, &agent); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	if !agent.DeletionTimestamp.IsZero() {
		return ctrl.Result{}, nil
	}

	if agent.Spec.Image == "" {
		logger.Info("rejecting Agent with invalid spec", "reason", "spec.image is required")
		if statusErr := r.patchStatusInvalidSpec(ctx, &agent, "spec.image is required"); statusErr != nil {
			logger.Error(statusErr, "unable to update agent status with invalid spec")
			return ctrl.Result{}, statusErr
		}
		return ctrl.Result{}, nil
	}

	err := r.reconcileDeployment(ctx, &agent)
	if err != nil {
		if apierrors.IsConflict(err) {
			logger.V(1).Info("Deployment reconciliation conflict, requeueing", "error", err)
			return ctrl.Result{RequeueAfter: conflictRequeueDelay}, nil
		}
		logger.Error(err, "Failed to reconcile Deployment")
		return ctrl.Result{}, err
	}

	svc := &corev1.Service{}
	svcName := agent.Name
	err = r.Get(ctx, client.ObjectKey{Namespace: agent.Namespace, Name: svcName}, svc)
	if err != nil {
		svc = buildAgentService(&agent)
		if err := r.Create(ctx, svc); err != nil {
			logger.Error(err, "failed to create service")
			return ctrl.Result{}, err
		}
		logger.Info("created service", "name", svcName)
	}

	card, fetchErr := fetchAgentCard(&agent, svc)
	if fetchErr != nil {
		logger.Info("failed to fetch agent card, will retry", "error", fetchErr.Error())
		if statusErr := r.patchStatusNotReady(ctx, &agent, fetchErr); statusErr != nil {
			logger.Error(statusErr, "unable to update agent status with fetch failure")
		}
		return ctrl.Result{RequeueAfter: agentCardRetryInterval}, nil
	}
	card.SkillsNames = card.Skills.SkillsNames()

	if statusErr := r.patchStatusReady(ctx, &agent, card); statusErr != nil {
		logger.Error(statusErr, "unable to update agent status.card")
		return ctrl.Result{}, statusErr
	}
	logger.Info("updated agent status.card", "version", card.Version)
	return ctrl.Result{RequeueAfter: agentCardRefreshInterval}, nil
}

// patchStatusReady writes the Agent status with the fetched card and a Ready=True condition.
// It uses Status().Update rather than a merge patch because a merge patch drops false-valued
// bool fields (e.g. capabilities.pushNotifications) from the stored status, which leaves
// printer columns sourced from them blank.
func (r *AgentReconciler) patchStatusReady(ctx context.Context, agent *corev1alpha1.Agent, card *corev1alpha1.Card) error {
	agent.Status.Card = *card
	agent.Status.Ready = true
	agent.Status.ObservedGeneration = agent.Generation
	meta.SetStatusCondition(&agent.Status.Conditions, metav1.Condition{
		Type:               readyConditionType,
		Status:             metav1.ConditionTrue,
		Reason:             "CardFetched",
		Message:            "agent card retrieved successfully",
		ObservedGeneration: agent.Generation,
	})
	return r.Status().Update(ctx, agent)
}

// patchStatusNotReady writes the Agent status with a Ready=False condition explaining
// why the card could not be fetched. The previously cached card (if any) is preserved.
func (r *AgentReconciler) patchStatusNotReady(ctx context.Context, agent *corev1alpha1.Agent, fetchErr error) error {
	agent.Status.Ready = false
	agent.Status.ObservedGeneration = agent.Generation
	meta.SetStatusCondition(&agent.Status.Conditions, metav1.Condition{
		Type:               readyConditionType,
		Status:             metav1.ConditionFalse,
		Reason:             "CardFetchFailed",
		Message:            fetchErr.Error(),
		ObservedGeneration: agent.Generation,
	})
	return r.Status().Update(ctx, agent)
}

// patchStatusInvalidSpec marks the Agent Ready=False with an InvalidSpec reason
// when the spec cannot produce a valid workload (e.g. a missing container image).
// It runs before any child resource is created, so a rejected Agent leaves no
// partial Deployment/Service behind.
func (r *AgentReconciler) patchStatusInvalidSpec(ctx context.Context, agent *corev1alpha1.Agent, msg string) error {
	agent.Status.Ready = false
	agent.Status.ObservedGeneration = agent.Generation
	meta.SetStatusCondition(&agent.Status.Conditions, metav1.Condition{
		Type:               readyConditionType,
		Status:             metav1.ConditionFalse,
		Reason:             "InvalidSpec",
		Message:            msg,
		ObservedGeneration: agent.Generation,
	})
	return r.Status().Update(ctx, agent)
}

// buildAgentService returns a Service for the given Agent resource.
func buildAgentService(agent *corev1alpha1.Agent) *corev1.Service {
	labels := map[string]string{
		"app": agent.Name,
	}
	port := agentPort(agent)
	return &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      agent.Name,
			Namespace: agent.Namespace,
			Labels:    labels,
		},
		Spec: corev1.ServiceSpec{
			Selector: labels,
			Ports: []corev1.ServicePort{{
				Name:       "http",
				Port:       port,
				TargetPort: intstr.FromInt32(port),
			}},
		},
	}
}

// agentCardPaths are the well-known paths probed in order to retrieve the agent card.
// The first entry is the current A2A protocol path. The second is the legacy fallback.
var agentCardPaths = []string{
	"/.well-known/agent-card.json",
	"/.well-known/agent.json",
}

// conflictRequeueDelay is how soon every reconciler retries after an update conflict.
// The agent card timings are the timeout of a single request, the retry delay after a failed
// fetch, and the re-validation interval of a fetched card. maxAgentCardBytes caps the card
// body so a hostile agent cannot exhaust operator memory. defaultAgentPort applies when
// spec.port is unset, and is the shared default container port of the operator's workloads.
// readyConditionType is the Ready condition type shared by every reconciler and the Sandbox API.
const (
	readyConditionType       = "Ready"
	conflictRequeueDelay     = time.Second
	agentCardFetchTimeout    = 5 * time.Second
	maxAgentCardBytes        = 1 << 20
	agentCardRetryInterval   = 5 * time.Second
	agentCardRefreshInterval = 30 * time.Second
	defaultAgentPort         = int32(8080)
)

// agentAdvertisedURL returns the URL the agent should report in its agent-card.
// spec.card.url wins when set, otherwise it's the in-cluster Service URL.
func agentAdvertisedURL(agent *corev1alpha1.Agent) string {
	if agent.Spec.Card.URL != "" {
		return agent.Spec.Card.URL
	}
	return agentServiceURL(agent)
}

// agentServiceURL returns the in-cluster URL of the Service buildAgentService creates for the agent.
func agentServiceURL(agent *corev1alpha1.Agent) string {
	return fmt.Sprintf("http://%s.%s.svc.cluster.local:%d", agent.Name, agent.Namespace, agentPort(agent))
}

// agentPort is the port the agent listens on, from spec.port or defaultAgentPort when unset.
func agentPort(agent *corev1alpha1.Agent) int32 {
	if agent.Spec.Port > 0 {
		return agent.Spec.Port
	}
	return defaultAgentPort
}

// agentCardPort returns the port to query for the agent's well-known card, preferring
// the agent spec but falling back to the service port, then the package default.
func agentCardPort(agent *corev1alpha1.Agent, svc *corev1.Service) int32 {
	if agent != nil && agent.Spec.Port > 0 {
		return agent.Spec.Port
	}
	if svc != nil {
		for _, p := range svc.Spec.Ports {
			if p.Port > 0 {
				return p.Port
			}
		}
	}
	return defaultAgentPort
}

// agentCardURLs returns the ordered list of URLs to probe for the agent card.
// Exposed as a separate function so unit tests can verify URL construction.
func agentCardURLs(agent *corev1alpha1.Agent, svc *corev1.Service) []string {
	if svc == nil {
		return nil
	}
	port := agentCardPort(agent, svc)
	base := fmt.Sprintf("http://%s.%s.svc.cluster.local:%d", svc.Name, svc.Namespace, port)
	urls := make([]string, 0, len(agentCardPaths))
	for _, path := range agentCardPaths {
		urls = append(urls, base+path)
	}
	return urls
}

// fetchAgentCard retrieves the agent card by probing the well-known paths on the
// agent's service. It tries the current A2A path first and falls back to the
// legacy path. A non-2xx response on a probe is treated as a miss for that path.
func fetchAgentCard(agent *corev1alpha1.Agent, svc *corev1.Service) (*corev1alpha1.Card, error) {
	if svc == nil {
		return nil, errors.New("service is nil")
	}
	httpClient := newWorkloadHTTPClient(agentCardFetchTimeout)

	var lastErr error
	for _, url := range agentCardURLs(agent, svc) {
		card, err := getAgentCard(httpClient, url)
		if err == nil {
			return card, nil
		}
		lastErr = fmt.Errorf("%s: %w", url, err)
	}
	return nil, lastErr
}

// newWorkloadHTTPClient returns a client for calls to user workload endpoints.
// It never follows redirects, so requests stay pinned to the host the operator
// chose and a 3xx surfaces as a non-2xx response.
func newWorkloadHTTPClient(timeout time.Duration) *http.Client {
	return &http.Client{
		Timeout: timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}

// getAgentCard performs a single HTTP GET and JSON-decodes the response into a Card.
func getAgentCard(httpClient *http.Client, url string) (*corev1alpha1.Card, error) {
	resp, err := httpClient.Get(url)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = resp.Body.Close()
	}()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, errors.New("unexpected status: " + resp.Status)
	}
	var card corev1alpha1.Card
	if err := json.NewDecoder(http.MaxBytesReader(nil, resp.Body, maxAgentCardBytes)).Decode(&card); err != nil {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			return nil, fmt.Errorf("agent card exceeds %d bytes", maxAgentCardBytes)
		}
		return nil, err
	}
	return &card, nil
}

// reconcileDeployment ensures the Deployment exists with the correct configuration
func (r *AgentReconciler) reconcileDeployment(ctx context.Context, agent *corev1alpha1.Agent) error {
	deployment := r.buildAgentDeployment(agent)

	if err := corev1alpha1.ValidatePodTemplateNames(&deployment.Spec.Template); err != nil {
		return err
	}

	if err := controllerutil.SetControllerReference(agent, deployment, r.Scheme); err != nil {
		return err
	}

	_, err := createOrUpdateDeployment(ctx, r.Client, deployment)
	return err
}

// buildAgentDeployment returns a Deployment for the given Agent resource with comprehensive configuration.
func (r *AgentReconciler) buildAgentDeployment(agent *corev1alpha1.Agent) *appsv1.Deployment {
	labels := map[string]string{
		"app": agent.Name,
	}

	env := r.buildAgentEnvironmentVars(agent)

	deployment := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      agent.Name,
			Namespace: agent.Namespace,
			Labels:    labels,
		},
		Spec: appsv1.DeploymentSpec{
			Replicas: ptr.To(int32(1)),
			Selector: &metav1.LabelSelector{MatchLabels: labels},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{Labels: labels},
				Spec: corev1.PodSpec{
					Containers: []corev1.Container{{
						Env:       env,
						Name:      "agent",
						Image:     agent.Spec.Image,
						Resources: agent.Spec.Resources,
						Ports: []corev1.ContainerPort{{
							ContainerPort: agentPort(agent),
						}},
					}},
				},
			},
		},
	}

	hardenPodTemplate(&deployment.Spec.Template)
	agent.Spec.Pod.ApplyTo(&deployment.Spec.Template)
	return deployment
}

// buildAgentEnvironmentVars creates environment variables from Agent spec.
// LLM-related vars use the A2A_AGENT_CLIENT_* prefix that agent images actually read.
func (r *AgentReconciler) buildAgentEnvironmentVars(agent *corev1alpha1.Agent) []corev1.EnvVar {
	envVars := userAgentEnvVars(agent)
	envVars = append(envVars, agentServerEnvVars(agent)...)
	envVars = append(envVars, agentLoggingEnvVars(agent)...)
	envVars = append(envVars, agentQueueEnvVars(agent)...)
	envVars = append(envVars, agentTLSEnvVars(agent)...)
	envVars = append(envVars, agentLoopEnvVars(agent)...)
	envVars = append(envVars, agentTelemetryEnvVars(agent.Spec.Telemetry)...)
	envVars = append(envVars, agentMCPEnvVars(agent.Spec.MCP)...)
	return append(envVars, agentLLMEnvVars(agent)...)
}

// userAgentEnvVars returns the user-supplied spec.env. They come first so operator-managed vars win on conflict.
func userAgentEnvVars(agent *corev1alpha1.Agent) []corev1.EnvVar {
	if agent.Spec.Env == nil {
		return []corev1.EnvVar{}
	}
	return append([]corev1.EnvVar{}, *agent.Spec.Env...)
}

// agentServerEnvVars returns the server settings. A2A_AGENT_URL is the URL the agent advertises
// in its agent card, which it cannot derive itself (see agentAdvertisedURL).
func agentServerEnvVars(agent *corev1alpha1.Agent) []corev1.EnvVar {
	return []corev1.EnvVar{
		{Name: "TIMEZONE", Value: agent.Spec.Timezone},
		{Name: "PORT", Value: strconv.Itoa(int(agent.Spec.Port))},
		{Name: "HOST", Value: agent.Spec.Host},
		{Name: "A2A_AGENT_URL", Value: agentAdvertisedURL(agent)},
		{Name: "READ_TIMEOUT", Value: agent.Spec.ReadTimeout},
		{Name: "WRITE_TIMEOUT", Value: agent.Spec.WriteTimeout},
		{Name: "IDLE_TIMEOUT", Value: agent.Spec.IdleTimeout},
	}
}

func agentLoggingEnvVars(agent *corev1alpha1.Agent) []corev1.EnvVar {
	return []corev1.EnvVar{
		{Name: "LOG_LEVEL", Value: agent.Spec.Logging.Level},
		{Name: "LOG_FORMAT", Value: agent.Spec.Logging.Format},
	}
}

func agentQueueEnvVars(agent *corev1alpha1.Agent) []corev1.EnvVar {
	return []corev1.EnvVar{
		{Name: "QUEUE_ENABLED", Value: strconv.FormatBool(agent.Spec.Queue.Enabled)},
		{Name: "QUEUE_MAX_SIZE", Value: strconv.Itoa(int(agent.Spec.Queue.MaxSize))},
		{Name: "QUEUE_CLEANUP_INTERVAL", Value: agent.Spec.Queue.CleanupInterval},
	}
}

func agentTLSEnvVars(agent *corev1alpha1.Agent) []corev1.EnvVar {
	return []corev1.EnvVar{
		{Name: "TLS_ENABLED", Value: strconv.FormatBool(agent.Spec.TLS.Enabled)},
		{Name: "TLS_SECRET_REF", Value: agent.Spec.TLS.SecretRef},
	}
}

func agentLoopEnvVars(agent *corev1alpha1.Agent) []corev1.EnvVar {
	return []corev1.EnvVar{
		{Name: "AGENT_ENABLED", Value: strconv.FormatBool(agent.Spec.Agent.Enabled)},
		{Name: "AGENT_MAX_CONVERSATION_HISTORY", Value: strconv.Itoa(int(agent.Spec.Agent.MaxConversationHistory))},
	}
}

// agentLLMEnvVars maps spec.agent.llm onto the A2A_AGENT_CLIENT_* vars the agent images read.
func agentLLMEnvVars(agent *corev1alpha1.Agent) []corev1.EnvVar {
	var envVars []corev1.EnvVar
	llm := agent.Spec.Agent.LLM

	if llm.Model != "" {
		parts := strings.SplitN(llm.Model, "/", 2)
		if len(parts) == 2 {
			envVars = append(envVars,
				corev1.EnvVar{Name: "A2A_AGENT_CLIENT_PROVIDER", Value: parts[0]},
				corev1.EnvVar{Name: "A2A_AGENT_CLIENT_MODEL", Value: parts[1]},
			)
		} else {
			envVars = append(envVars,
				corev1.EnvVar{Name: "A2A_AGENT_CLIENT_MODEL", Value: llm.Model},
			)
		}
	}

	if llm.BaseURL != "" {
		envVars = append(envVars, corev1.EnvVar{
			Name:  "A2A_AGENT_CLIENT_BASE_URL",
			Value: llm.BaseURL,
		})
	}

	if llm.APIKeySecretRef != nil {
		envVars = append(envVars, corev1.EnvVar{
			Name: "A2A_AGENT_CLIENT_API_KEY",
			ValueFrom: &corev1.EnvVarSource{
				SecretKeyRef: llm.APIKeySecretRef.DeepCopy(),
			},
		})
	}

	if llm.MaxTokens != nil {
		envVars = append(envVars, corev1.EnvVar{
			Name:  "A2A_AGENT_CLIENT_MAX_TOKENS",
			Value: strconv.Itoa(int(*llm.MaxTokens)),
		})
	}

	if llm.Temperature != nil {
		envVars = append(envVars, corev1.EnvVar{
			Name:  "A2A_AGENT_CLIENT_TEMPERATURE",
			Value: *llm.Temperature,
		})
	}

	envVars = append(envVars,
		corev1.EnvVar{
			Name:  "A2A_AGENT_CLIENT_MAX_CHAT_COMPLETION_ITERATIONS",
			Value: strconv.Itoa(int(agent.Spec.Agent.MaxChatCompletionIterations)),
		},
		corev1.EnvVar{
			Name:  "A2A_AGENT_CLIENT_MAX_RETRIES",
			Value: strconv.Itoa(int(agent.Spec.Agent.MaxRetries)),
		},
	)

	if llm.CustomHeaders != nil {
		for i, header := range *llm.CustomHeaders {
			envVars = append(envVars,
				corev1.EnvVar{
					Name:  fmt.Sprintf("A2A_AGENT_CLIENT_CUSTOM_HEADER_%d_NAME", i),
					Value: header.Name,
				},
				corev1.EnvVar{
					Name:  fmt.Sprintf("A2A_AGENT_CLIENT_CUSTOM_HEADER_%d_VALUE", i),
					Value: header.Value,
				},
			)
		}
	}

	return envVars
}

// agentTelemetryEnvVars maps spec.telemetry onto the Go ADK's A2A_OTEL_* env vars, mirroring
// adl-cli. A2A_TELEMETRY_ENABLED is always emitted, the exporter vars only when enabled.
// The ADK has one shared OTLP endpoint, so the traces endpoint wins over the metrics one.
func agentTelemetryEnvVars(tel corev1alpha1.TelemetrySpec) []corev1.EnvVar {
	envVars := []corev1.EnvVar{
		{Name: "A2A_TELEMETRY_ENABLED", Value: strconv.FormatBool(tel.Enabled)},
	}
	if !tel.Enabled {
		return envVars
	}

	var tracesOTLP *corev1alpha1.OTLPExporterSpec
	if tel.Traces != nil && tel.Traces.Exporter != nil {
		tracesOTLP = tel.Traces.Exporter.OTLP
	}

	var metricsOTLP *corev1alpha1.OTLPExporterSpec
	var metricsProm *corev1alpha1.PrometheusExporterSpec
	if tel.Metrics != nil && tel.Metrics.Exporter != nil {
		metricsOTLP = tel.Metrics.Exporter.OTLP
		metricsProm = tel.Metrics.Exporter.Prometheus
	}

	envVars = append(envVars, corev1.EnvVar{
		Name:  "A2A_OTEL_TRACES_EXPORTER",
		Value: telemetryExporterValue(tracesOTLP != nil, "otlp"),
	})

	switch {
	case metricsOTLP != nil:
		envVars = append(envVars, corev1.EnvVar{Name: "A2A_OTEL_METRICS_EXPORTER", Value: "otlp"})
	case metricsProm != nil:
		envVars = append(envVars, corev1.EnvVar{Name: "A2A_OTEL_METRICS_EXPORTER", Value: "prometheus"})
	default:
		envVars = append(envVars, corev1.EnvVar{Name: "A2A_OTEL_METRICS_EXPORTER", Value: "none"})
	}

	if otlp := cmp.Or(tracesOTLP, metricsOTLP); otlp != nil {
		if otlp.Endpoint != "" {
			envVars = append(envVars, corev1.EnvVar{Name: "A2A_OTEL_EXPORTER_OTLP_ENDPOINT", Value: otlp.Endpoint})
		}
		if otlp.Protocol != "" {
			envVars = append(envVars, corev1.EnvVar{Name: "A2A_OTEL_EXPORTER_OTLP_PROTOCOL", Value: otlp.Protocol})
		}
	}

	if metricsProm != nil {
		if metricsProm.Host != "" {
			envVars = append(envVars, corev1.EnvVar{Name: "A2A_OTEL_EXPORTER_PROMETHEUS_HOST", Value: metricsProm.Host})
		}
		if metricsProm.Port != 0 {
			envVars = append(envVars, corev1.EnvVar{Name: "A2A_OTEL_EXPORTER_PROMETHEUS_PORT", Value: strconv.Itoa(int(metricsProm.Port))})
		}
	}

	return envVars
}

// agentMCPEnvVars maps spec.mcp onto the Go ADK's A2A_MCP_* client env vars (adk#251).
// A2A_MCP_ENABLED is always emitted, the connection knobs only when the client is enabled.
// Empty servers and string knobs are skipped so a zero value never clobbers the ADK default.
func agentMCPEnvVars(mcp corev1alpha1.MCPClientSpec) []corev1.EnvVar {
	envVars := []corev1.EnvVar{
		{Name: "A2A_MCP_ENABLED", Value: strconv.FormatBool(mcp.Enabled)},
	}
	if !mcp.Enabled {
		return envVars
	}

	if len(mcp.Servers) > 0 {
		envVars = append(envVars, corev1.EnvVar{Name: "A2A_MCP_SERVERS", Value: strings.Join(mcp.Servers, ",")})
	}

	for _, kv := range []struct{ name, value string }{
		{"A2A_MCP_ENDPOINT", mcp.Endpoint},
		{"A2A_MCP_REFRESH_INTERVAL", mcp.RefreshInterval},
		{"A2A_MCP_DIAL_TIMEOUT", mcp.DialTimeout},
		{"A2A_MCP_CALL_TIMEOUT", mcp.CallTimeout},
		{"A2A_MCP_RETRY_INTERVAL", mcp.RetryInterval},
		{"A2A_MCP_RETRY_MAX_INTERVAL", mcp.RetryMaxInterval},
	} {
		if kv.value != "" {
			envVars = append(envVars, corev1.EnvVar{Name: kv.name, Value: kv.value})
		}
	}

	envVars = append(envVars, corev1.EnvVar{Name: "A2A_MCP_MAX_RETRIES", Value: strconv.Itoa(int(mcp.MaxRetries))})

	return envVars
}

// telemetryExporterValue returns the exporter key when the signal is configured,
// or "none" to disable it (OTEL_{TRACES,METRICS}_EXPORTER=none).
func telemetryExporterValue(configured bool, key string) string {
	if configured {
		return key
	}
	return "none"
}

// SetupWithManager sets up the controller with the Manager.
func (r *AgentReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&corev1alpha1.Agent{}).
		Owns(&appsv1.Deployment{}).
		Owns(&corev1.Service{}).
		Watches(
			&corev1.Namespace{},
			handler.EnqueueRequestsFromMapFunc(namespaceMapper(r.Client, func() client.ObjectList { return &corev1alpha1.AgentList{} })),
			namespaceBecameWatched,
		).
		Named("agent").
		Complete(r)
}
