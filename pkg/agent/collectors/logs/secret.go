package logs

import (
	"fmt"

	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	clusterv1 "sigs.k8s.io/cluster-api/api/core/v1beta2"

	observabilityv1alpha1 "github.com/giantswarm/observability-operator/api/v1alpha1"
	"github.com/giantswarm/observability-operator/pkg/agent/common"
	"github.com/giantswarm/observability-operator/pkg/common/labels"
	"github.com/giantswarm/observability-operator/pkg/credential"
)

func Secret(cluster *clusterv1.Cluster) *v1.Secret {
	return &v1.Secret{
		ObjectMeta: metav1.ObjectMeta{
			Name:      fmt.Sprintf("%s-%s", cluster.Name, SecretName),
			Namespace: cluster.Namespace,
			Labels:    labels.Common,
		},
	}
}

func (s *Service) GenerateAlloyLogsSecretData(cluster *clusterv1.Cluster, loggingEnabled bool, caBundle string, creds credential.BackendCredentials, auditEventHub *AuditEventHub) (map[string]string, error) {
	secrets := map[string]string{}

	if loggingEnabled {
		auth, ok := creds.Get(observabilityv1alpha1.CredentialBackendLogs)
		if !ok {
			return nil, fmt.Errorf("logs credentials missing for cluster %s", cluster.Name)
		}

		secrets[common.LokiURLKey] = fmt.Sprintf(common.LokiPushURLFormat, s.Config.Cluster.BaseDomain)
		secrets[common.LokiTenantIDKey] = s.Config.DefaultTenant
		secrets[common.LokiUsernameKey] = auth.Username
		secrets[common.LokiPasswordKey] = auth.Password
		secrets[common.LokiRulerAPIURLKey] = fmt.Sprintf(common.LokiBaseURLFormat, s.Config.Cluster.BaseDomain)

		if auditEventHub != nil {
			secrets[AuditEventHubConnectionStringKey] = auditEventHub.ConnectionString
		}
	}

	if caBundle != "" {
		secrets[common.CABundleKey] = caBundle
	}

	return secrets, nil
}
