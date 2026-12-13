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
	"os"
	"path/filepath"
	"strings"
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	yaml "sigs.k8s.io/yaml"

	corev1alpha1 "github.com/inference-gateway/operator/api/v1alpha1"
)

// TestExampleOrchestratorsHaveDaemonWork fails when an Orchestrator under
// examples/ would be rejected as InvalidSpec because the daemon has nothing to run.
func TestExampleOrchestratorsHaveDaemonWork(t *testing.T) {
	manifests, err := filepath.Glob("../../examples/*/*.yaml")
	if err != nil {
		t.Fatalf("glob examples: %v", err)
	}
	if len(manifests) == 0 {
		t.Fatal("no example manifests found")
	}

	for _, path := range manifests {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}
		for i, doc := range strings.Split(string(data), "\n---") {
			var meta metav1.TypeMeta
			if err := yaml.Unmarshal([]byte(doc), &meta); err != nil {
				t.Fatalf("%s doc %d: %v", path, i, err)
			}
			if meta.Kind != "Orchestrator" || !strings.HasPrefix(meta.APIVersion, corev1alpha1.GroupVersion.Group+"/") {
				continue
			}
			var orch corev1alpha1.Orchestrator
			if err := yaml.Unmarshal([]byte(doc), &orch); err != nil {
				t.Fatalf("%s doc %d: %v", path, i, err)
			}
			if !daemonHasWork(&orch.Spec) {
				t.Errorf("%s: Orchestrator %q would be rejected as InvalidSpec: %s", path, orch.Name, nothingToRunMessage)
			}
		}
	}
}
