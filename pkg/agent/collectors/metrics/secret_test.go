package metrics

import (
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	clusterv1 "sigs.k8s.io/cluster-api/api/core/v1beta2"

	observabilityv1alpha1 "github.com/giantswarm/observability-operator/api/v1alpha1"
	"github.com/giantswarm/observability-operator/pkg/agent/common"
	"github.com/giantswarm/observability-operator/pkg/credential"
)

func TestGenerateAlloyMonitoringSecretDataRemoteWriteURL(t *testing.T) {
	const (
		publicURL    = "https://mimir.test.gigantic.io/api/v1/push"
		inClusterURL = "http://mimir-gateway.mimir.svc/api/v1/push"
	)

	tests := []struct {
		name               string
		clusterName        string
		mcRemoteWriteURL   string
		wantRemoteWriteURL string
	}{
		{
			name:               "management cluster writes in-cluster",
			clusterName:        managementClusterName,
			mcRemoteWriteURL:   inClusterURL,
			wantRemoteWriteURL: inClusterURL,
		},
		{
			name:               "management cluster uses the public gateway when no in-cluster URL is set",
			clusterName:        managementClusterName,
			mcRemoteWriteURL:   "",
			wantRemoteWriteURL: publicURL,
		},
		{
			name:               "workload cluster always uses the public gateway",
			clusterName:        testCluster,
			mcRemoteWriteURL:   inClusterURL,
			wantRemoteWriteURL: publicURL,
		},
	}

	creds := credential.BackendCredentials{
		observabilityv1alpha1.CredentialBackendMetrics: {Username: "user", Password: "pass"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := newTestService(true, true, false)
			service.Config.Monitoring.ManagementClusterRemoteWriteURL = tt.mcRemoteWriteURL

			cluster := &clusterv1.Cluster{
				ObjectMeta: metav1.ObjectMeta{Name: tt.clusterName, Namespace: defaultNamespace},
			}

			data, err := service.GenerateAlloyMonitoringSecretData(cluster, "", creds)
			if err != nil {
				t.Fatalf("GenerateAlloyMonitoringSecretData() failed: %v", err)
			}

			if got := data[common.MimirRemoteWriteAPIURLKey]; got != tt.wantRemoteWriteURL {
				t.Errorf("remote write URL = %q, want %q", got, tt.wantRemoteWriteURL)
			}

			// The rules sync and the KEDA query keep using the public gateway and its credentials.
			if got, want := data[common.MimirRulerAPIURLKey], "https://mimir.test.gigantic.io"; got != want {
				t.Errorf("ruler URL = %q, want %q", got, want)
			}
			if got, want := data[common.MimirQueryAPIURLKey], "https://mimir.test.gigantic.io/prometheus"; got != want {
				t.Errorf("query URL = %q, want %q", got, want)
			}
			if data[common.MimirUsernameKey] != "user" || data[common.MimirPasswordKey] != "pass" {
				t.Errorf("credentials missing from the secret data")
			}
		})
	}
}
