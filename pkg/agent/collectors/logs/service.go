package logs

import (
	"context"
	"fmt"

	"github.com/blang/semver/v4"
	clusterv1 "sigs.k8s.io/cluster-api/api/core/v1beta2"
	"sigs.k8s.io/cluster-api/util/record"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"

	"github.com/giantswarm/observability-operator/pkg/agent"
	"github.com/giantswarm/observability-operator/pkg/common/labels"
	"github.com/giantswarm/observability-operator/pkg/common/organization"
	"github.com/giantswarm/observability-operator/pkg/common/tenancy"
	"github.com/giantswarm/observability-operator/pkg/config"
	"github.com/giantswarm/observability-operator/pkg/credential"
)

const (
	ConfigMapName = "logging-config"
	SecretName    = "logging-secret"

	// AuditEventHubErrorReason is the reason of the Event on a Cluster whose audit Event Hub
	// cannot be read.
	AuditEventHubErrorReason = "AuditEventHubError"
)

// Version constraints that control feature availability based on observability bundle version
const (
	// NetworkMonitoringMinVersion is the minimum observability bundle version required for network monitoring (Beyla)
	NetworkMonitoringMinVersion = "2.3.0"
	// AlloyNodeFilterFixedObservabilityBundleAppVersion is the bundle version with the node filtering fix
	AlloyNodeFilterFixedObservabilityBundleAppVersion = "2.4.0"
	// AlloyNodeFilterImageVersion is the Alloy version to use when node filtering is enabled but bundle version is below the fix
	AlloyNodeFilterImageVersion = "1.12.0"
)

var (
	// networkMonitoringMinVersion is the minimum observability bundle version required for network monitoring
	networkMonitoringMinVersion = semver.MustParse(NetworkMonitoringMinVersion)
)

type Service struct {
	// Client reads the management cluster objects the config depends on, such as the audit
	// Event Hub Secret of an AKS cluster.
	Client                  client.Reader
	Config                  config.Config
	ConfigurationRepository agent.ConfigurationRepository
	OrganizationRepository  organization.OrganizationRepository
	TenantRepository        tenancy.TenantRepository
}

func (s *Service) ReconcileCreate(ctx context.Context, cluster *clusterv1.Cluster, observabilityBundleVersion semver.Version, caBundle string, creds credential.BackendCredentials) error {
	logger := log.FromContext(ctx)
	logger.Info("alloy-logs-service - ensuring alloy logs is configured")

	loggingEnabled := s.Config.Logging.IsLoggingEnabled(cluster)
	networkMonitoringEnabled := observabilityBundleVersion.GE(networkMonitoringMinVersion) && s.Config.Monitoring.IsNetworkMonitoringEnabled(cluster)

	// Audit logs of AKS clusters come from an Azure Event Hub instead of a file on the nodes.
	var auditEventHub *AuditEventHub
	if loggingEnabled {
		provider, err := s.Config.Cluster.GetClusterProvider(cluster)
		if err != nil {
			return fmt.Errorf("failed to get cluster provider: %w", err)
		}
		auditEventHub, err = ReadAuditEventHub(ctx, s.Client, cluster, provider)
		if err != nil {
			// Audit logs must not hold back the rest of the logs config, such as a credential rotation.
			logger.Error(err, "alloy-logs-service - skipping audit logs from the event hub")
			record.Warnf(cluster, AuditEventHubErrorReason, "API server audit logs are not shipped to Loki: %v", err)
			auditEventHub = nil
		}
	}

	configMapData, err := s.GenerateAlloyLogsConfigMapData(ctx, cluster, observabilityBundleVersion, loggingEnabled, networkMonitoringEnabled, auditEventHub)
	if err != nil {
		return fmt.Errorf("failed to generate alloy logs configmap: %w", err)
	}

	secretData, err := s.GenerateAlloyLogsSecretData(cluster, loggingEnabled, caBundle, creds, auditEventHub)
	if err != nil {
		return fmt.Errorf("failed to generate alloy logs secret: %w", err)
	}

	err = s.ConfigurationRepository.Save(ctx, &agent.AgentConfiguration{
		ClusterName:      cluster.Name,
		ClusterNamespace: cluster.Namespace,
		ConfigMapName:    fmt.Sprintf("%s-%s", cluster.Name, ConfigMapName),
		SecretName:       fmt.Sprintf("%s-%s", cluster.Name, SecretName),
		ConfigMapData:    configMapData,
		SecretData:       secretData,
		Labels:           labels.Common,
	})
	if err != nil {
		return fmt.Errorf("failed to save alloy logs configuration: %w", err)
	}

	logger.Info("alloy-logs-service - ensured alloy logs is configured")

	return nil
}

func (s *Service) ReconcileDelete(ctx context.Context, cluster *clusterv1.Cluster) error {
	logger := log.FromContext(ctx)
	logger.Info("alloy-logs-service - ensuring alloy logs is removed")

	err := s.ConfigurationRepository.Delete(
		ctx,
		cluster.Name,
		cluster.Namespace,
		fmt.Sprintf("%s-%s", cluster.Name, ConfigMapName),
		fmt.Sprintf("%s-%s", cluster.Name, SecretName),
	)
	if err != nil {
		return fmt.Errorf("failed to delete alloy logs configuration: %w", err)
	}
	return nil
}
