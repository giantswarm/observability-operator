package logs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/prometheus/common/model"
	"github.com/prometheus/prometheus/model/labels"
	"github.com/prometheus/prometheus/model/relabel"
	corev1 "k8s.io/api/core/v1"
	"sigs.k8s.io/yaml"
)

const (
	jobKind        = "Job"
	replicaSetKind = "ReplicaSet"
)

type podLogsRelabeling struct {
	Action       string   `json:"action"`
	SourceLabels []string `json:"sourceLabels"`
	Regex        string   `json:"regex"`
	TargetLabel  string   `json:"targetLabel"`
	Replacement  string   `json:"replacement"`
}

type podLogsValues struct {
	PodLogs []struct {
		Name string `json:"name"`
		Spec struct {
			Relabelings []podLogsRelabeling `json:"relabelings"`
		} `json:"spec"`
	} `json:"podLogs"`
}

// toRelabelConfigs converts PodLogs relabelings the way Alloy's
// loki.source.podlogs does: an empty field keeps the Prometheus default.
func toRelabelConfigs(t *testing.T, in []podLogsRelabeling) []*relabel.Config {
	t.Helper()
	out := make([]*relabel.Config, 0, len(in))
	for _, r := range in {
		cfg := relabel.DefaultRelabelConfig
		if len(r.SourceLabels) > 0 {
			cfg.SourceLabels = make(model.LabelNames, 0, len(r.SourceLabels))
			for _, l := range r.SourceLabels {
				cfg.SourceLabels = append(cfg.SourceLabels, model.LabelName(l))
			}
		}
		if r.Regex != "" {
			regex, err := relabel.NewRegexp(r.Regex)
			if err != nil {
				t.Fatalf("invalid regex %q: %v", r.Regex, err)
			}
			cfg.Regex = regex
		}
		if r.TargetLabel != "" {
			cfg.TargetLabel = r.TargetLabel
		}
		if r.Replacement != "" {
			cfg.Replacement = r.Replacement
		}
		if r.Action != "" {
			cfg.Action = relabel.Action(strings.ToLower(r.Action))
		}
		cfg.NameValidationScheme = model.LegacyValidation
		out = append(out, &cfg)
	}
	return out
}

func TestPodLogsDropTerminatedPods(t *testing.T) {
	goldenFiles := []string{
		"logging-config.alloy.170.MC.basic.yaml",
		"logging-config.alloy.170.WC.basic.yaml",
	}

	pods := []struct {
		name           string
		phase          corev1.PodPhase
		controllerKind string
		wantKept       bool
	}{
		{name: "running ReplicaSet pod", phase: corev1.PodRunning, controllerKind: replicaSetKind, wantKept: true},
		{name: "pending ReplicaSet pod", phase: corev1.PodPending, controllerKind: replicaSetKind, wantKept: true},
		{name: "succeeded ReplicaSet pod", phase: corev1.PodSucceeded, controllerKind: replicaSetKind, wantKept: false},
		{name: "failed ReplicaSet pod", phase: corev1.PodFailed, controllerKind: replicaSetKind, wantKept: false},
		{name: "succeeded DaemonSet pod", phase: corev1.PodSucceeded, controllerKind: "DaemonSet", wantKept: false},
		{name: "failed StatefulSet pod", phase: corev1.PodFailed, controllerKind: "StatefulSet", wantKept: false},
		{name: "succeeded pod without controller", phase: corev1.PodSucceeded, wantKept: false},
		{name: "running Job pod", phase: corev1.PodRunning, controllerKind: jobKind, wantKept: true},
		{name: "succeeded Job pod", phase: corev1.PodSucceeded, controllerKind: jobKind, wantKept: true},
		{name: "failed Job pod", phase: corev1.PodFailed, controllerKind: jobKind, wantKept: true},
	}

	for _, goldenFile := range goldenFiles {
		content, err := os.ReadFile(filepath.Join("testdata", goldenFile)) //nolint:gosec // reads the package's own golden files
		if err != nil {
			t.Fatalf("failed to read golden file %s: %v", goldenFile, err)
		}
		var values podLogsValues
		if err := yaml.Unmarshal(content, &values); err != nil {
			t.Fatalf("failed to parse golden file %s: %v", goldenFile, err)
		}
		if len(values.PodLogs) == 0 {
			t.Fatalf("golden file %s has no podLogs", goldenFile)
		}

		for _, podLogs := range values.PodLogs {
			cfgs := toRelabelConfigs(t, podLogs.Spec.Relabelings)
			for _, pod := range pods {
				t.Run(goldenFile+"/"+podLogs.Name+"/"+pod.name, func(t *testing.T) {
					lb := labels.NewBuilder(labels.FromStrings(
						"__meta_kubernetes_pod_phase", string(pod.phase),
						"__meta_kubernetes_pod_controller_kind", pod.controllerKind,
						"__meta_kubernetes_pod_label_observability_giantswarm_io_tenant", giantswarm,
					))
					if kept := relabel.ProcessBuilder(lb, cfgs...); kept != pod.wantKept {
						t.Errorf("target kept = %t, want %t", kept, pod.wantKept)
					}
				})
			}
		}
	}
}
