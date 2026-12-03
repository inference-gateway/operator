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
	corev1 "k8s.io/api/core/v1"
	ptr "k8s.io/utils/ptr"
)

const (
	nonRootUID        = int64(65532)
	scratchVolumeName = "inference-gateway-tmp"
	scratchMountPath  = "/tmp"
)

// restrictedPodSecurityContext meets the restricted Pod Security Standard. A
// numeric UID lets the kubelet verify runAsNonRoot for images whose USER is a
// name rather than a number.
func restrictedPodSecurityContext(uid int64) *corev1.PodSecurityContext {
	return &corev1.PodSecurityContext{
		RunAsNonRoot:   ptr.To(true),
		RunAsUser:      ptr.To(uid),
		RunAsGroup:     ptr.To(uid),
		SeccompProfile: &corev1.SeccompProfile{Type: corev1.SeccompProfileTypeRuntimeDefault},
	}
}

// restrictedContainerSecurityContext drops every capability and privilege
// escalation, as the restricted Pod Security Standard requires.
func restrictedContainerSecurityContext() *corev1.SecurityContext {
	return &corev1.SecurityContext{
		AllowPrivilegeEscalation: ptr.To(false),
		Capabilities:             &corev1.Capabilities{Drop: []corev1.Capability{"ALL"}},
	}
}

// hardenPodTemplate applies the restricted defaults to a stateless HTTP
// workload. Its container runs on a read-only root filesystem with an emptyDir
// at /tmp for scratch space. spec.pod.securityContext still overrides the pod
// level when applied afterwards.
func hardenPodTemplate(template *corev1.PodTemplateSpec) {
	template.Spec.SecurityContext = restrictedPodSecurityContext(nonRootUID)
	template.Spec.Volumes = append(template.Spec.Volumes, corev1.Volume{
		Name:         scratchVolumeName,
		VolumeSource: corev1.VolumeSource{EmptyDir: &corev1.EmptyDirVolumeSource{}},
	})

	container := &template.Spec.Containers[0]
	container.SecurityContext = restrictedContainerSecurityContext()
	container.SecurityContext.ReadOnlyRootFilesystem = ptr.To(true)
	container.VolumeMounts = append(container.VolumeMounts,
		corev1.VolumeMount{Name: scratchVolumeName, MountPath: scratchMountPath})
}
