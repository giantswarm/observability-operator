package config

import (
	"regexp"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// Test values; the default tenant is deliberately not "giantswarm", it only has to differ.
const (
	testJobLabel      = "job"
	testDefaultTenant = "default-tenant"
	testOtherTenant   = "other-tenant"
)

func boolPtr(b bool) *bool { return &b }

func TestMetricsDropRuleRelabel(t *testing.T) {
	tests := []struct {
		name       string
		rule       MetricsDropRule
		wantLabels []string
		wantRegex  string
		drops      []string
		keeps      []string
	}{
		{
			name:       "name only",
			rule:       MetricsDropRule{Regex: "container_pressure_.+"},
			wantLabels: []string{metricNameLabel},
			wantRegex:  "(?:container_pressure_.+)",
			drops:      []string{"container_pressure_cpu_stalled_seconds_total"},
			keeps:      []string{"container_cpu_usage_seconds_total"},
		},
		{
			name:       "labels are sorted by name",
			rule:       MetricsDropRule{Labels: map[string]string{"metrics_path": "/metrics", testJobLabel: "kubelet"}, Regex: "go_(gc|memstats)_.+|go_info"},
			wantLabels: []string{testJobLabel, "metrics_path", metricNameLabel},
			wantRegex:  "(?:kubelet);(?:/metrics);(?:go_(gc|memstats)_.+|go_info)",
			drops:      []string{"kubelet;/metrics;go_info", "kubelet;/metrics;go_gc_duration_seconds"},
			keeps: []string{
				"kubelet;/metrics;go_goroutines",
				"kubelet;/metrics/cadvisor;go_info",
				"mimir/ingester;/metrics;go_info",
			},
		},
		{
			name:       "label values are regexes",
			rule:       MetricsDropRule{Labels: map[string]string{testJobLabel: "node-exporter", "device": "lxc.*|veth.*"}, Regex: "node_network_.+"},
			wantLabels: []string{"device", testJobLabel, metricNameLabel},
			wantRegex:  "(?:lxc.*|veth.*);(?:node-exporter);(?:node_network_.+)",
			drops:      []string{"lxc1a2b;node-exporter;node_network_up", "veth9;node-exporter;node_network_mtu_bytes"},
			keeps:      []string{"eth0;node-exporter;node_network_up", "lxc1a2b;kubelet;node_network_up"},
		},
		{
			name:       "a series without the label is kept unless the regex matches empty",
			rule:       MetricsDropRule{Labels: map[string]string{"cluster_type": "workload_cluster"}, Regex: "kube_secret_owner"},
			wantLabels: []string{"cluster_type", metricNameLabel},
			wantRegex:  "(?:workload_cluster);(?:kube_secret_owner)",
			drops:      []string{"workload_cluster;kube_secret_owner"},
			keeps:      []string{";kube_secret_owner", "management_cluster;kube_secret_owner"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if diff := cmp.Diff(tt.wantLabels, tt.rule.SourceLabels()); diff != "" {
				t.Errorf("SourceLabels() mismatch (-want +got):\n%s", diff)
			}
			if got := tt.rule.RelabelRegex(); got != tt.wantRegex {
				t.Errorf("RelabelRegex() = %q, want %q", got, tt.wantRegex)
			}
			// Prometheus and Alloy anchor relabel regexes.
			re := regexp.MustCompile("^(?:" + tt.rule.RelabelRegex() + ")$")
			for _, v := range tt.drops {
				if !re.MatchString(v) {
					t.Errorf("%q should be dropped", v)
				}
			}
			for _, v := range tt.keeps {
				if re.MatchString(v) {
					t.Errorf("%q should be kept", v)
				}
			}
		})
	}
}

func TestMetricsDropRuleAppliesTo(t *testing.T) {
	tests := []struct {
		name    string
		tenants []string
		applies map[string]bool
	}{
		{name: "no tenants means the default tenant only", applies: map[string]bool{testDefaultTenant: true, testOtherTenant: false}},
		{name: "listed tenants only", tenants: []string{testOtherTenant}, applies: map[string]bool{testDefaultTenant: false, testOtherTenant: true}},
		{name: "default tenant listed with others", tenants: []string{testDefaultTenant, testOtherTenant}, applies: map[string]bool{testDefaultTenant: true, testOtherTenant: true, "third-tenant": false}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rule := MetricsDropRule{Regex: "x", Tenants: tt.tenants}
			for tenant, want := range tt.applies {
				if got := rule.AppliesTo(tenant, testDefaultTenant); got != want {
					t.Errorf("AppliesTo(%q) = %v, want %v", tenant, got, want)
				}
			}
		})
	}
}

func TestEnabledMetricsDropRuleNames(t *testing.T) {
	c := MonitoringConfig{MetricsDrop: map[string]*MetricsDropRule{
		"zeta":     {Regex: "z"},
		"alpha":    {Regex: "a", Enabled: boolPtr(true)},
		"disabled": {Regex: "d", Enabled: boolPtr(false)},
		"removed":  nil,
	}}
	if diff := cmp.Diff([]string{"alpha", "zeta"}, c.EnabledMetricsDropRuleNames()); diff != "" {
		t.Errorf("EnabledMetricsDropRuleNames() mismatch (-want +got):\n%s", diff)
	}
}

func TestMonitoringConfigValidateMetricsDrop(t *testing.T) {
	tests := []struct {
		name    string
		drop    map[string]*MetricsDropRule
		wantErr string
	}{
		{name: "no rules"},
		{name: "valid rule", drop: map[string]*MetricsDropRule{"ok": {Labels: map[string]string{testJobLabel: "apiserver"}, Regex: "etcd_requests_total", Tenants: []string{testDefaultTenant}}}},
		{name: "disabled rule without regex is ignored", drop: map[string]*MetricsDropRule{"gone-upstream": {Enabled: boolPtr(false)}}},
		{name: "disabled invalid rule is ignored", drop: map[string]*MetricsDropRule{"off": {Regex: "(", Enabled: boolPtr(false)}}},
		{name: "empty regex", drop: map[string]*MetricsDropRule{"empty": {Labels: map[string]string{testJobLabel: "kubelet"}}}, wantErr: `metrics drop rule "empty": regex is empty`},
		{name: "invalid regex", drop: map[string]*MetricsDropRule{"broken": {Regex: "go_(gc"}}, wantErr: `metrics drop rule "broken": invalid regex`},
		{name: "invalid label regex", drop: map[string]*MetricsDropRule{"r": {Regex: "x", Labels: map[string]string{testJobLabel: "kube(let"}}}, wantErr: `metrics drop rule "r": label "job": invalid regex`},
		{name: "empty label regex", drop: map[string]*MetricsDropRule{"r": {Regex: "x", Labels: map[string]string{testJobLabel: ""}}}, wantErr: `metrics drop rule "r": label "job": regex is empty`},
		{name: "invalid label name", drop: map[string]*MetricsDropRule{"r": {Regex: "x", Labels: map[string]string{"metrics-path": "/metrics"}}}, wantErr: `metrics drop rule "r": invalid label name "metrics-path"`},
		{name: "metric name as a label", drop: map[string]*MetricsDropRule{"r": {Regex: "x", Labels: map[string]string{metricNameLabel: "y"}}}, wantErr: `invalid label name "__name__"`},
		{name: "empty tenant", drop: map[string]*MetricsDropRule{"r": {Regex: "x", Tenants: []string{""}}}, wantErr: `metrics drop rule "r": empty tenant`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := MonitoringConfig{MetricsDrop: tt.drop}.Validate()
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("Validate() unexpected error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("Validate() error = %v, want it to contain %q", err, tt.wantErr)
			}
		})
	}
}
