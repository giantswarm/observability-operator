package config

import (
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	clusterv1 "sigs.k8s.io/cluster-api/api/core/v1beta2"

	"github.com/giantswarm/observability-operator/pkg/monitoring/sharding"
)

const MonitoringLabel = "observability.giantswarm.io/monitoring"
const NetworkMonitoringLabel = "observability.giantswarm.io/network-monitoring"
const KEDAAuthenticationLabel = "observability.giantswarm.io/keda-authentication"
const KEDANamespaceAnnotation = "observability.giantswarm.io/keda-namespace"

// QueueConfig represents the configuration for the remote write queue.
type QueueConfig struct {
	BatchSendDeadline *string
	Capacity          *int
	MaxBackoff        *string
	MaxSamplesPerSend *int
	MaxShards         *int
	MinBackoff        *string
	MinShards         *int
	RetryOnHttp429    *bool
	SampleAgeLimit    *string
}

// metricNameLabel is the label holding the metric name, which a rule's Regex matches.
const metricNameLabel = "__name__"

// labelNamePattern is the Prometheus label name syntax.
var labelNamePattern = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)

// MetricsDropRule drops matching series in Alloy before they are remote-written to Mimir.
// All regexes are fully anchored, like any Prometheus relabel regex.
type MetricsDropRule struct {
	// Enabled set to false turns the rule off, so a configuration layer can disable a
	// rule it inherits without restating the others. Unset means enabled.
	Enabled *bool `json:"enabled,omitempty"`
	// Labels restricts the rule to series whose label values match these regexes, for example
	// {"job": "kubelet", "metrics_path": "/metrics"}. External labels such as cluster_id are
	// already set when the rule runs. A regex that matches "" also matches series without the label.
	Labels map[string]string `json:"labels,omitempty"`
	// Regex is matched against the metric name.
	Regex string `json:"regex"`
	// Tenants the rule applies to. Empty means the default tenant only.
	Tenants []string `json:"tenants,omitempty"`
}

// IsEnabled reports whether the rule applies. A nil rule is how a configuration layer
// removes an inherited rule, so it counts as disabled.
func (r *MetricsDropRule) IsEnabled() bool {
	return r != nil && (r.Enabled == nil || *r.Enabled)
}

// AppliesTo reports whether the rule applies to the remote write of the given tenant.
func (r *MetricsDropRule) AppliesTo(tenant, defaultTenant string) bool {
	if len(r.Tenants) == 0 {
		return tenant == defaultTenant
	}
	return slices.Contains(r.Tenants, tenant)
}

// labelNames returns the names in Labels, sorted so the rendered configuration is stable.
func (r *MetricsDropRule) labelNames() []string {
	names := make([]string, 0, len(r.Labels))
	for name := range r.Labels {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

// SourceLabels returns the relabel source labels, in the order RelabelRegex expects.
func (r *MetricsDropRule) SourceLabels() []string {
	return append(r.labelNames(), metricNameLabel)
}

// RelabelRegex returns the regex matched against SourceLabels joined with ";".
func (r *MetricsDropRule) RelabelRegex() string {
	parts := []string{}
	for _, name := range r.labelNames() {
		parts = append(parts, "(?:"+r.Labels[name]+")")
	}
	return strings.Join(append(parts, "(?:"+r.Regex+")"), ";")
}

func (r *MetricsDropRule) validate() error {
	if r.Regex == "" {
		return fmt.Errorf("regex is empty")
	}
	if _, err := regexp.Compile(r.Regex); err != nil {
		return fmt.Errorf("invalid regex: %w", err)
	}
	for _, name := range r.labelNames() {
		if name == metricNameLabel || !labelNamePattern.MatchString(name) {
			return fmt.Errorf("invalid label name %q", name)
		}
		if r.Labels[name] == "" {
			return fmt.Errorf("label %q: regex is empty", name)
		}
		if _, err := regexp.Compile(r.Labels[name]); err != nil {
			return fmt.Errorf("label %q: invalid regex: %w", name, err)
		}
	}
	if slices.Contains(r.Tenants, "") {
		return fmt.Errorf("empty tenant")
	}
	return nil
}

// EnabledMetricsDropRuleNames returns the names of the enabled rules, sorted so the rendered
// Alloy configuration is stable.
func (c MonitoringConfig) EnabledMetricsDropRuleNames() []string {
	names := []string{}
	for name, rule := range c.MetricsDrop {
		if rule.IsEnabled() {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return names
}

// MonitoringConfig represents the configuration used by the monitoring package.
type MonitoringConfig struct {
	// Enabled controls monitoring at the installation level
	Enabled bool

	// NetworkEnabled controls network monitoring at the installation level
	NetworkEnabled bool

	AlertmanagerURL string

	DefaultShardingStrategy sharding.Strategy
	// WALTruncateFrequency is the frequency at which the WAL segments should be truncated.
	WALTruncateFrequency time.Duration
	MetricsQueryURL      string
	// RulerURL is the URL to the Mimir ruler API used to clean up rules on cluster deletion.
	// Leave empty to disable ruler cleanup.
	RulerURL    string
	QueueConfig QueueConfig
	// ExemplarsEnabled controls whether exemplars are forwarded in the remote write pipeline.
	// Uses opt-out model: enabled by default.
	ExemplarsEnabled bool

	// VCenterEnabled controls whether vCenter resource metrics are collected on vSphere and
	// Cloud Director installations. Uses opt-in model: disabled by default.
	VCenterEnabled bool

	// Gateway holds the namespace and secret names for the Mimir gateway authentication secrets.
	Gateway GatewayConfig

	// MimirRemoteWriteTimeout is the remote_timeout for the Mimir remote write endpoint in Alloy
	// agent ConfigMaps (e.g. "60s").
	MimirRemoteWriteTimeout string

	// MetricsDrop holds named rules for series Alloy drops before remote write. Rules are keyed
	// by name so each configuration layer can add, replace or disable one of them.
	MetricsDrop map[string]*MetricsDropRule

	// ManagementClusterRemoteWriteURL is the Mimir remote write endpoint for the Alloy agent of
	// the management cluster itself. Mimir runs on the management cluster, so this agent can
	// reach the Mimir gateway Service directly instead of leaving the cluster to come back in
	// through the public gateway. The agent keeps sending its basic auth credentials, which the
	// in-cluster gateway ignores, so any endpoint that accepts them works here.
	// Defaults to the in-cluster Mimir gateway. Empty sends the management cluster's metrics to
	// the public gateway, like the workload clusters.
	ManagementClusterRemoteWriteURL string
}

// Validate validates the monitoring configuration
func (c MonitoringConfig) Validate() error {
	for _, name := range c.EnabledMetricsDropRuleNames() {
		if err := c.MetricsDrop[name].validate(); err != nil {
			return fmt.Errorf("metrics drop rule %q: %w", name, err)
		}
	}
	if c.ManagementClusterRemoteWriteURL != "" {
		u, err := url.Parse(c.ManagementClusterRemoteWriteURL)
		if err != nil {
			return fmt.Errorf("invalid management cluster remote write URL %q: %w", c.ManagementClusterRemoteWriteURL, err)
		}
		if (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
			return fmt.Errorf("invalid management cluster remote write URL %q: must be an http or https URL with a host", c.ManagementClusterRemoteWriteURL)
		}
	}
	return nil
}

// IsMonitoringEnabled checks if monitoring is enabled for a cluster.
// Uses opt-out model: enabled by default unless explicitly disabled.
func (c MonitoringConfig) IsMonitoringEnabled(cluster *clusterv1.Cluster) bool {
	return isClusterFeatureEnabled(c.Enabled, cluster, MonitoringLabel, true)
}

// IsNetworkMonitoringEnabled checks if network monitoring is enabled for a cluster.
// Uses opt-in model: disabled by default, must be explicitly enabled.
// TODO revisit this logic in the future when network monitoring is more widely adopted.
func (c MonitoringConfig) IsNetworkMonitoringEnabled(cluster *clusterv1.Cluster) bool {
	return isClusterFeatureEnabled(c.NetworkEnabled, cluster, NetworkMonitoringLabel, false)
}

const KEDADefaultNamespace = "keda"

// GetKEDANamespace returns the KEDA operator namespace configured for a cluster via annotation.
// Defaults to "keda" if the annotation is not set.
func GetKEDANamespace(cluster *clusterv1.Cluster) string {
	annotations := cluster.GetAnnotations()
	if annotations != nil {
		if ns, ok := annotations[KEDANamespaceAnnotation]; ok && ns != "" {
			return ns
		}
	}
	return KEDADefaultNamespace
}

// IsKEDAAuthenticationEnabled checks if KEDA authentication is enabled for a cluster.
// Uses opt-in model: disabled by default, must be explicitly enabled.
// When enabled, creates a ClusterTriggerAuthentication resource for KEDA ScaledObjects
// to authenticate with Mimir for querying metrics.
func (c MonitoringConfig) IsKEDAAuthenticationEnabled(cluster *clusterv1.Cluster) bool {
	return isClusterFeatureEnabled(c.Enabled, cluster, KEDAAuthenticationLabel, false)
}
