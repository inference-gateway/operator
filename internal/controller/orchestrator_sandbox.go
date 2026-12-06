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
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"strconv"
	"strings"
	"time"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	meta "k8s.io/apimachinery/pkg/api/meta"
	resource "k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	unstructured "k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	runtime "k8s.io/apimachinery/pkg/runtime"
	schema "k8s.io/apimachinery/pkg/runtime/schema"
	ptr "k8s.io/utils/ptr"
	client "sigs.k8s.io/controller-runtime/pkg/client"
	controllerutil "sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	corev1alpha1 "github.com/inference-gateway/operator/api/v1alpha1"
)

// The agent-sandbox API the Sandbox runtime drives, and what it reads back.
const (
	sandboxPodNameAnnotation  = "agents.x-k8s.io/pod-name"
	sandboxConditionScheduled = "PodScheduled"
	sandboxConditionSuspended = "Suspended"
	sandboxConditionFinished  = "Finished"
	sandboxReasonPodSucceeded = "PodSucceeded"
	sandboxReasonExpired      = "SandboxExpired"
)

// What the operator records on a Sandbox: the pod template its pod runs, and
// when the daemon idled out and whether every agent was done by then.
const (
	podTemplateHashAnnotation = "inference-gateway.com/pod-template-hash"
	idleSinceAnnotation       = "inference-gateway.com/idle-since"
	agentsDoneAnnotation      = "inference-gateway.com/agents-done"
)

// The Sandbox's volumes and where the daemon finds them.
// sandboxClaimVolumePrefix names the pod volume of a spec.sandbox.volumes
// entry, so it never collides with a volume the operator owns.
const sandboxClaimVolumePrefix = "claim-"

const (
	sandboxWorkspaceVolume    = "workspace"
	sandboxWorkspaceMountPath = "/workspace"
	sandboxStateVolume        = "state"
	sandboxStateMountPath     = "/home/infer/.infer/projects"
	defaultSandboxStorage     = "5Gi"
	daemonUID                 = int64(1000)
)

// Where a computer finds its cloud-init user-data, as cloud-init's NoCloud
// datasource does, and the root the pod boots as to run it.
const (
	userDataVolumeName = "user-data"
	userDataSeedDir    = "/var/lib/cloud/seed/nocloud"
	userDataFileName   = "user-data"
	rootUID            = int64(0)
	rootReadOnlyMode   = int32(0o400)
)

// userDataCapabilities are what a user-data script needs to install packages
// and what the image needs to drop to the daemon's user afterwards.
var userDataCapabilities = []corev1.Capability{"CHOWN", "DAC_OVERRIDE", "FOWNER", "FSETID", "SETUID", "SETGID"}

const sandboxCRDMissingMessage = "runtime: Sandbox needs agent-sandbox (agents.x-k8s.io/v1beta1) in the cluster: " +
	"install it from https://github.com/kubernetes-sigs/agent-sandbox/releases and restart the operator"

var sandboxGVK = schema.GroupVersionKind{Group: "agents.x-k8s.io", Version: "v1beta1", Kind: "Sandbox"}

// errOrchestratorExpired reports that the Orchestrator was deleted because its
// Sandbox expired, so there is nothing left to reconcile.
var errOrchestratorExpired = errors.New("the orchestrator's sandbox expired")

// +kubebuilder:rbac:groups=agents.x-k8s.io,resources=sandboxes,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=core,resources=pods,verbs=get

// sandboxKind is an empty agent-sandbox Sandbox, the type the controller watches.
func sandboxKind() *unstructured.Unstructured {
	sandbox := &unstructured.Unstructured{}
	sandbox.SetGroupVersionKind(sandboxGVK)
	return sandbox
}

// sandboxOf is the Sandbox the Orchestrator's daemon runs in, named after it.
func sandboxOf(orch *corev1alpha1.Orchestrator) *unstructured.Unstructured {
	sandbox := sandboxKind()
	sandbox.SetName(orch.Name)
	sandbox.SetNamespace(orch.Namespace)
	return sandbox
}

// sandboxCRDInstalled reports whether the cluster serves the agent-sandbox
// Sandbox kind. Any error but a missing kind fails, so a discovery hiccup at
// startup restarts the operator instead of turning the runtime off.
func sandboxCRDInstalled(mapper meta.RESTMapper) (bool, error) {
	_, err := mapper.RESTMapping(sandboxGVK.GroupKind(), sandboxGVK.Version)
	if meta.IsNoMatchError(err) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("looking up the agent-sandbox Sandbox kind: %w", err)
	}
	return true, nil
}

func runsInSandbox(spec *corev1alpha1.OrchestratorSpec) bool {
	return spec.Runtime == corev1alpha1.RuntimeSandbox
}

func wantsSuspended(spec *corev1alpha1.OrchestratorSpec) bool {
	return spec.Sandbox != nil && spec.Sandbox.OperatingMode == corev1alpha1.SandboxSuspended
}

// sandboxExpiry is when spec.sandbox.shutdownTime deletes the Orchestrator,
// zero when it never does.
func sandboxExpiry(spec *corev1alpha1.OrchestratorSpec) time.Time {
	if !runsInSandbox(spec) || spec.Sandbox == nil || spec.Sandbox.ShutdownTime == nil {
		return time.Time{}
	}
	return spec.Sandbox.ShutdownTime.Time
}

// reconcileSandboxWorkload runs the daemon in the Orchestrator's Sandbox. It
// parks the Orchestrator when its daemon idled out, rolls the pod onto a changed
// template, and deletes the Orchestrator once the Sandbox expired.
func (r *OrchestratorReconciler) reconcileSandboxWorkload(ctx context.Context, orch *corev1alpha1.Orchestrator, template corev1.PodTemplateSpec, now time.Time) (workloadState, error) {
	podTemplate, templateHash, err := sandboxPodTemplateObject(sandboxPodTemplate(orch, template))
	if err != nil {
		return workloadState{}, err
	}
	found := sandboxOf(orch)
	err = r.Get(ctx, client.ObjectKeyFromObject(found), found)
	if apierrors.IsNotFound(err) {
		created, err := r.createSandbox(ctx, orch, podTemplate, templateHash)
		if err != nil {
			return workloadState{}, err
		}
		return sandboxState(created), nil
	}
	if err != nil {
		return workloadState{}, fmt.Errorf("reading Sandbox %s: %w", found.GetName(), err)
	}

	if sandboxReadyReason(found) == sandboxReasonExpired {
		if err := client.IgnoreNotFound(r.Delete(ctx, orch)); err != nil {
			return workloadState{}, fmt.Errorf("deleting the expired Orchestrator %s: %w", orch.Name, err)
		}
		return workloadState{}, errOrchestratorExpired
	}

	desired := found.DeepCopy()
	if !wantsSuspended(&orch.Spec) && daemonIdledOut(found) {
		if err := r.parkIdleDaemon(ctx, orch, desired, now); err != nil {
			return workloadState{}, err
		}
	}
	if err := applySandboxSpec(desired, orch, podTemplate, templateHash); err != nil {
		return workloadState{}, err
	}
	if err := r.Patch(ctx, desired, client.MergeFrom(found)); err != nil {
		return workloadState{}, fmt.Errorf("updating Sandbox %s: %w", desired.GetName(), err)
	}
	return sandboxState(desired), nil
}

func (r *OrchestratorReconciler) createSandbox(ctx context.Context, orch *corev1alpha1.Orchestrator, podTemplate map[string]any, templateHash string) (*unstructured.Unstructured, error) {
	storage := resource.MustParse(defaultSandboxStorage)
	if orch.Spec.Sandbox != nil && orch.Spec.Sandbox.Storage != nil {
		storage = *orch.Spec.Sandbox.Storage
	}
	claim := func(volume string) any {
		return map[string]any{
			"metadata": map[string]any{"name": volume},
			"spec": map[string]any{
				"accessModes": []any{string(corev1.ReadWriteOnce)},
				"resources":   map[string]any{"requests": map[string]any{"storage": storage.String()}},
			},
		}
	}
	sandbox := sandboxOf(orch)
	sandbox.SetLabels(orch.Labels)
	sandbox.Object["spec"] = map[string]any{
		"volumeClaimTemplates": []any{claim(sandboxWorkspaceVolume), claim(sandboxStateVolume)},
		"failedPodPolicy":      "Recreate",
	}
	if err := applySandboxSpec(sandbox, orch, podTemplate, templateHash); err != nil {
		return nil, err
	}
	if err := controllerutil.SetControllerReference(orch, sandbox, r.Scheme); err != nil {
		return nil, err
	}
	if err := r.Create(ctx, sandbox); err != nil {
		return nil, fmt.Errorf("creating Sandbox %s: %w", sandbox.GetName(), err)
	}
	return sandbox, nil
}

// applySandboxSpec sets what the operator drives on the Sandbox: the pod
// template, the operating mode a rollout needs, and the expiry.
func applySandboxSpec(sandbox *unstructured.Unstructured, orch *corev1alpha1.Orchestrator, podTemplate map[string]any, templateHash string) error {
	mode, recordedHash := sandboxRollout(wantsSuspended(&orch.Spec), sandbox, templateHash)
	annotations := sandbox.GetAnnotations()
	if annotations == nil {
		annotations = map[string]string{}
	}
	annotations[podTemplateHashAnnotation] = recordedHash
	if mode == string(corev1alpha1.SandboxRunning) {
		delete(annotations, idleSinceAnnotation)
		delete(annotations, agentsDoneAnnotation)
	}
	sandbox.SetAnnotations(annotations)

	fields := map[string]any{"podTemplate": podTemplate, "operatingMode": mode}
	if shutdown := sandboxShutdownTime(orch.Spec.Sandbox, annotations); shutdown != nil {
		fields["shutdownTime"] = shutdown.UTC().Format(time.RFC3339)
		fields["shutdownPolicy"] = "Retain"
	} else {
		unstructured.RemoveNestedField(sandbox.Object, "spec", "shutdownTime")
		unstructured.RemoveNestedField(sandbox.Object, "spec", "shutdownPolicy")
	}
	for field, value := range fields {
		if err := unstructured.SetNestedField(sandbox.Object, value, "spec", field); err != nil {
			return fmt.Errorf("setting spec.%s on Sandbox %s: %w", field, sandbox.GetName(), err)
		}
	}
	return nil
}

// sandboxRollout is the operating mode the Sandbox should be in, and the pod
// template hash its pod runs. A suspension completes before a resume, and a
// running pod whose template changed is cycled through Suspended, because
// agent-sandbox applies a new template only to the pod it creates next.
func sandboxRollout(suspend bool, sandbox *unstructured.Unstructured, templateHash string) (string, string) {
	running, suspended := string(corev1alpha1.SandboxRunning), string(corev1alpha1.SandboxSuspended)
	recorded := sandbox.GetAnnotations()[podTemplateHashAnnotation]
	current, _, _ := unstructured.NestedString(sandbox.Object, "spec", "operatingMode")
	switch {
	case current == "":
		if suspend {
			return suspended, templateHash
		}
		return running, templateHash
	case suspend:
		return suspended, templateHash
	case current == suspended && !sandboxConditionTrue(sandbox, sandboxConditionSuspended):
		return suspended, recorded
	case current == suspended:
		return running, templateHash
	case recorded != templateHash:
		return suspended, recorded
	default:
		return running, recorded
	}
}

// daemonIdledOut reports that the running daemon's pod exited 0, which the
// daemon only does when it idles out. agent-sandbox keeps Finished=True while
// suspended and until it reconciles a resume, so only a running, unsuspended
// Sandbox counts, or a resume would park it again straight away.
func daemonIdledOut(sandbox *unstructured.Unstructured) bool {
	mode, _, _ := unstructured.NestedString(sandbox.Object, "spec", "operatingMode")
	status, reason, _ := sandboxCondition(sandbox, sandboxConditionFinished)
	return mode == string(corev1alpha1.SandboxRunning) &&
		!sandboxConditionTrue(sandbox, sandboxConditionSuspended) &&
		status == string(metav1.ConditionTrue) && reason == sandboxReasonPodSucceeded
}

// parkIdleDaemon suspends the Orchestrator whose daemon idled out, the way a
// client would, so a client resumes it by setting Running again. It records on
// the Sandbox when, and whether the daemon reported every agent done.
func (r *OrchestratorReconciler) parkIdleDaemon(ctx context.Context, orch *corev1alpha1.Orchestrator, sandbox *unstructured.Unstructured, now time.Time) error {
	agentsDone, err := r.daemonReportedAgentsDone(ctx, sandbox)
	if err != nil {
		return err
	}
	patch := client.MergeFrom(orch.DeepCopy())
	if orch.Spec.Sandbox == nil {
		orch.Spec.Sandbox = &corev1alpha1.OrchestratorSandboxSpec{}
	}
	orch.Spec.Sandbox.OperatingMode = corev1alpha1.SandboxSuspended
	if err := r.Patch(ctx, orch, patch); err != nil {
		return fmt.Errorf("suspending the idle Orchestrator %s: %w", orch.Name, err)
	}
	annotations := sandbox.GetAnnotations()
	if annotations == nil {
		annotations = map[string]string{}
	}
	annotations[idleSinceAnnotation] = now.UTC().Format(time.RFC3339)
	annotations[agentsDoneAnnotation] = strconv.FormatBool(agentsDone)
	sandbox.SetAnnotations(annotations)
	return nil
}

// daemonReportedAgentsDone reads the termination message the idle daemon left
// on its pod. A pod already gone counts as agents not done, which only keeps
// the Orchestrator longer.
func (r *OrchestratorReconciler) daemonReportedAgentsDone(ctx context.Context, sandbox *unstructured.Unstructured) (bool, error) {
	pod := &corev1.Pod{}
	key := client.ObjectKey{Namespace: sandbox.GetNamespace(), Name: sandboxPodName(sandbox)}
	if err := r.PodReader.Get(ctx, key, pod); err != nil {
		if apierrors.IsNotFound(err) {
			return false, nil
		}
		return false, fmt.Errorf("reading the idle daemon's pod %s: %w", key.Name, err)
	}
	for _, status := range pod.Status.ContainerStatuses {
		if status.Name == orchestratorContainerName && status.State.Terminated != nil {
			return strings.TrimSpace(status.State.Terminated.Message) == corev1alpha1.AgentsDoneMessage, nil
		}
	}
	return false, nil
}

// sandboxShutdownTime is when the Sandbox expires: spec.sandbox.shutdownTime,
// or sooner once the daemon idled out with every agent done and the retention
// ran out. Nil when it never does.
func sandboxShutdownTime(spec *corev1alpha1.OrchestratorSandboxSpec, annotations map[string]string) *time.Time {
	var shutdown *time.Time
	if spec != nil && spec.ShutdownTime != nil {
		shutdown = &spec.ShutdownTime.Time
	}
	idleSince, err := time.Parse(time.RFC3339, annotations[idleSinceAnnotation])
	if err != nil || annotations[agentsDoneAnnotation] != "true" || spec == nil || spec.Retention == nil {
		return shutdown
	}
	retained := idleSince.Add(spec.Retention.Duration)
	if shutdown == nil || retained.Before(*shutdown) {
		return &retained
	}
	return shutdown
}

// daemonPodSecurityContext runs the daemon as the CLI image's own user, whose
// home holds its config. The root filesystem stays writable because the daemon
// runs tools that write anywhere in its home and workspace.
func daemonPodSecurityContext() *corev1.PodSecurityContext {
	securityContext := restrictedPodSecurityContext(daemonUID)
	securityContext.FSGroup = ptr.To(daemonUID)
	return securityContext
}

// sandboxPodTemplate adapts the daemon's pod to its Sandbox: the Orchestrator's
// labels, the workspace and state volumes, no Kubernetes API access, root in a
// user namespace when it boots with user-data, and a restart policy that lets
// an idle daemon finish.
func sandboxPodTemplate(orch *corev1alpha1.Orchestrator, template corev1.PodTemplateSpec) corev1.PodTemplateSpec {
	template = *template.DeepCopy()
	labels := maps.Clone(orch.Labels)
	if labels == nil {
		labels = map[string]string{}
	}
	maps.Copy(labels, template.Labels)
	template.Labels = labels

	spec := &template.Spec
	spec.RestartPolicy = corev1.RestartPolicyOnFailure
	spec.AutomountServiceAccountToken = ptr.To(false)
	if orch.Spec.Sandbox != nil {
		spec.RuntimeClassName = orch.Spec.Sandbox.RuntimeClassName
	}

	container := &spec.Containers[0]
	container.VolumeMounts = append(container.VolumeMounts,
		corev1.VolumeMount{Name: sandboxWorkspaceVolume, MountPath: sandboxWorkspaceMountPath},
		corev1.VolumeMount{Name: sandboxStateVolume, MountPath: sandboxStateMountPath},
	)
	if orch.Spec.Sandbox != nil {
		mountClaims(spec, orch.Spec.Sandbox.Volumes)
	}
	if orch.Spec.UserData != nil {
		bootWithUserData(spec, orch.Spec.UserData)
	}
	return template
}

// mountClaims mounts each existing claim into the daemon's container. A pod
// with one changes a volume's ownership only when its root mismatches, so a
// large shared volume is not walked on every boot.
func mountClaims(spec *corev1.PodSpec, volumes []corev1alpha1.SandboxVolume) {
	if len(volumes) == 0 {
		return
	}
	spec.SecurityContext.FSGroupChangePolicy = ptr.To(corev1.FSGroupChangeOnRootMismatch)
	container := &spec.Containers[0]
	for _, volume := range volumes {
		name := sandboxClaimVolumePrefix + volume.Name
		spec.Volumes = append(spec.Volumes, corev1.Volume{
			Name: name,
			VolumeSource: corev1.VolumeSource{PersistentVolumeClaim: &corev1.PersistentVolumeClaimVolumeSource{
				ClaimName: volume.ClaimName,
				ReadOnly:  volume.ReadOnly,
			}},
		})
		container.VolumeMounts = append(container.VolumeMounts,
			corev1.VolumeMount{Name: name, MountPath: volume.MountPath, ReadOnly: volume.ReadOnly})
	}
}

// bootWithUserData lets the pod boot as root in a user namespace of its own,
// the way a cloud VM runs cloud-init user-data before its workload. The image
// runs the script and then drops to the daemon's user. Root in the pod maps to
// an unprivileged user on the node, and only the capabilities apt needs remain.
func bootWithUserData(spec *corev1.PodSpec, userData *corev1alpha1.UserDataSpec) {
	spec.HostUsers = ptr.To(false)
	spec.SecurityContext.RunAsNonRoot = ptr.To(false)
	spec.SecurityContext.RunAsUser = ptr.To(rootUID)
	spec.SecurityContext.RunAsGroup = ptr.To(rootUID)
	spec.Volumes = append(spec.Volumes, userDataVolume(userData))

	container := &spec.Containers[0]
	container.SecurityContext.Capabilities.Add = userDataCapabilities
	container.VolumeMounts = append(container.VolumeMounts,
		corev1.VolumeMount{Name: userDataVolumeName, MountPath: userDataSeedDir, ReadOnly: true})
}

// userDataVolume projects the user-data Secret key into cloud-init's NoCloud
// seed directory, readable by root only, since user-data often holds secrets.
func userDataVolume(userData *corev1alpha1.UserDataSpec) corev1.Volume {
	return corev1.Volume{
		Name: userDataVolumeName,
		VolumeSource: corev1.VolumeSource{Secret: &corev1.SecretVolumeSource{
			SecretName:  userData.SecretRef.Name,
			Items:       []corev1.KeyToPath{{Key: userData.SecretRef.Key, Path: userDataFileName}},
			DefaultMode: ptr.To(rootReadOnlyMode),
		}},
	}
}

// sandboxPodTemplateObject renders the pod template the way the Sandbox CRD
// stores it, and hashes it so a change is noticed and rolled out.
func sandboxPodTemplateObject(template corev1.PodTemplateSpec) (map[string]any, string, error) {
	spec, err := runtime.DefaultUnstructuredConverter.ToUnstructured(&template.Spec)
	if err != nil {
		return nil, "", fmt.Errorf("rendering the daemon's pod template: %w", err)
	}
	podTemplate := map[string]any{
		"metadata": map[string]any{"labels": anyMap(template.Labels), "annotations": anyMap(template.Annotations)},
		"spec":     spec,
	}
	rendered, err := json.Marshal(podTemplate)
	if err != nil {
		return nil, "", fmt.Errorf("hashing the daemon's pod template: %w", err)
	}
	sum := sha256.Sum256(rendered)
	return podTemplate, hex.EncodeToString(sum[:]), nil
}

func anyMap(values map[string]string) map[string]any {
	out := make(map[string]any, len(values))
	for key, value := range values {
		out[key] = value
	}
	return out
}

// sandboxState reports the Sandbox's readiness, and the pod it runs once
// ready. A Sandbox that is not ready passes on why, such as an image pull error
// or a pod that cannot be scheduled because a claim it mounts is missing.
func sandboxState(sandbox *unstructured.Unstructured) workloadState {
	mode, _, _ := unstructured.NestedString(sandbox.Object, "spec", "operatingMode")
	status, reason, message := sandboxCondition(sandbox, readyConditionType)
	scheduled, unscheduledReason, unscheduledMessage := sandboxCondition(sandbox, sandboxConditionScheduled)
	switch {
	case status == string(metav1.ConditionTrue):
		return workloadState{ready: true, reason: corev1alpha1.ReasonSandboxReady, message: "the daemon's sandbox is ready", podName: sandboxPodName(sandbox)}
	case mode == string(corev1alpha1.SandboxSuspended):
		return workloadState{reason: corev1alpha1.ReasonSandboxSuspended, message: "the daemon's sandbox is suspended, set spec.sandbox.operatingMode to Running to resume it"}
	case scheduled == string(metav1.ConditionFalse):
		return workloadState{reason: corev1alpha1.ReasonSandboxNotReady, message: fmt.Sprintf("the daemon's sandbox pod is not scheduled: %s: %s", unscheduledReason, unscheduledMessage)}
	case reason != "":
		return workloadState{reason: corev1alpha1.ReasonSandboxNotReady, message: fmt.Sprintf("the daemon's sandbox is not ready: %s: %s", reason, message)}
	default:
		return workloadState{reason: corev1alpha1.ReasonSandboxNotReady, message: "the daemon's sandbox is not ready yet"}
	}
}

// sandboxPodName is the pod agent-sandbox names in its deprecated annotation,
// else the pod named after the Sandbox, which is what agent-sandbox creates.
func sandboxPodName(sandbox *unstructured.Unstructured) string {
	if name := sandbox.GetAnnotations()[sandboxPodNameAnnotation]; name != "" {
		return name
	}
	return sandbox.GetName()
}

func sandboxConditionTrue(sandbox *unstructured.Unstructured, conditionType string) bool {
	status, _, _ := sandboxCondition(sandbox, conditionType)
	return status == string(metav1.ConditionTrue)
}

func sandboxReadyReason(sandbox *unstructured.Unstructured) string {
	_, reason, _ := sandboxCondition(sandbox, readyConditionType)
	return reason
}

// sandboxCondition reads a condition agent-sandbox reported for the Sandbox's
// current generation. One about an older spec reads as unknown, since it says
// nothing about the change that was just made.
func sandboxCondition(sandbox *unstructured.Unstructured, conditionType string) (status, reason, message string) {
	conditions, _, _ := unstructured.NestedSlice(sandbox.Object, "status", "conditions")
	for _, raw := range conditions {
		condition, ok := raw.(map[string]any)
		if !ok || condition["type"] != conditionType {
			continue
		}
		if observed, found, _ := unstructured.NestedInt64(condition, "observedGeneration"); found && observed != sandbox.GetGeneration() {
			return "", "", ""
		}
		status, _ = condition["status"].(string)
		reason, _ = condition["reason"].(string)
		message, _ = condition["message"].(string)
		return status, reason, message
	}
	return "", "", ""
}
