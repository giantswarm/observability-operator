package logs

import (
	"context"
	"testing"

	"github.com/google/go-cmp/cmp"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	clusterv1 "sigs.k8s.io/cluster-api/api/core/v1beta2"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	observabilityv1alpha1 "github.com/giantswarm/observability-operator/api/v1alpha1"
	"github.com/giantswarm/observability-operator/pkg/config"
	"github.com/giantswarm/observability-operator/pkg/credential"
)

const (
	testNamespace        = "org-test"
	testBaseDomain       = "test.gigantic.io"
	testEventHubEndpoint = "test-cluster-audit.servicebus.windows.net:9093"
	testConnectionString = "Endpoint=sb://test-cluster-audit.servicebus.windows.net/;SharedAccessKeyName=audit;SharedAccessKey=c2VjcmV0"
)

func auditSecret(data map[string][]byte) *corev1.Secret {
	return &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: "test-cluster-audit-eventhub", Namespace: testNamespace},
		Data:       data,
	}
}

func TestReadAuditEventHub(t *testing.T) {
	cluster := &clusterv1.Cluster{ObjectMeta: metav1.ObjectMeta{Name: "test-cluster", Namespace: testNamespace}}

	tests := []struct {
		name     string
		provider string
		objects  []client.Object
		want     *AuditEventHub
		wantErr  bool
	}{
		{
			name:     "AKS with the secret",
			provider: config.AzureManagedClusterKindProvider,
			objects:  []client.Object{auditSecret(map[string][]byte{auditEventHubSecretKey: []byte(testConnectionString)})},
			want: &AuditEventHub{
				Namespace:        testEventHubEndpoint,
				Name:             auditEventHubName,
				ConnectionString: testConnectionString,
			},
		},
		{
			name:     "AKS with the connection string of a rule scoped to the event hub",
			provider: config.AzureManagedClusterKindProvider,
			objects:  []client.Object{auditSecret(map[string][]byte{auditEventHubSecretKey: []byte(testConnectionString + ";EntityPath=audit")})},
			want: &AuditEventHub{
				Namespace:        testEventHubEndpoint,
				Name:             auditEventHubName,
				ConnectionString: testConnectionString + ";EntityPath=audit",
			},
		},
		{
			name:     "AKS with audit logging off",
			provider: config.AzureManagedClusterKindProvider,
		},
		{
			name:     "AKS before ASO wrote the connection string",
			provider: config.AzureManagedClusterKindProvider,
			objects:  []client.Object{auditSecret(nil)},
		},
		{
			name:     "AKS with a connection string without endpoint",
			provider: config.AzureManagedClusterKindProvider,
			objects:  []client.Object{auditSecret(map[string][]byte{auditEventHubSecretKey: []byte("SharedAccessKeyName=audit;SharedAccessKey=c2VjcmV0")})},
			wantErr:  true,
		},
		{
			name:     "AKS with a connection string whose key would end up in the host",
			provider: config.AzureManagedClusterKindProvider,
			objects:  []client.Object{auditSecret(map[string][]byte{auditEventHubSecretKey: []byte("Endpoint=sb://ns.servicebus.windows.net,SharedAccessKeyName=audit,SharedAccessKey=c2VjcmV0")})},
			wantErr:  true,
		},
		{
			name:     "AKS with a connection string whose key would end up in the path",
			provider: config.AzureManagedClusterKindProvider,
			objects:  []client.Object{auditSecret(map[string][]byte{auditEventHubSecretKey: []byte("Endpoint=sb://ns.servicebus.windows.net/,SharedAccessKeyName=audit,SharedAccessKey=c2VjcmV0")})},
			wantErr:  true,
		},
		{
			name:     "other provider ignores the secret",
			provider: config.AzureClusterKindProvider,
			objects:  []client.Object{auditSecret(map[string][]byte{auditEventHubSecretKey: []byte(testConnectionString)})},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scheme := runtime.NewScheme()
			_ = corev1.AddToScheme(scheme)
			c := fake.NewClientBuilder().WithScheme(scheme).WithObjects(tt.objects...).Build()

			got, err := ReadAuditEventHub(context.Background(), c, cluster, tt.provider)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ReadAuditEventHub() error = %v, wantErr %v", err, tt.wantErr)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("ReadAuditEventHub() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestGenerateAlloyLogsSecretDataAuditEventHub(t *testing.T) {
	cluster := &clusterv1.Cluster{ObjectMeta: metav1.ObjectMeta{Name: "test-cluster", Namespace: testNamespace}}
	creds := credential.BackendCredentials{
		observabilityv1alpha1.CredentialBackendLogs: credential.BasicAuth{Username: "user", Password: "pass"},
	}
	service := &Service{Config: config.Config{Cluster: config.ClusterConfig{BaseDomain: testBaseDomain}}}
	hub := &AuditEventHub{Namespace: "ns:9093", Name: auditEventHubName, ConnectionString: testConnectionString}

	data, err := service.GenerateAlloyLogsSecretData(cluster, true, "", creds, hub)
	if err != nil {
		t.Fatalf("GenerateAlloyLogsSecretData() failed: %v", err)
	}
	if got := data[AuditEventHubConnectionStringKey]; got != testConnectionString {
		t.Errorf("secret %s = %q, want the connection string", AuditEventHubConnectionStringKey, got)
	}

	data, err = service.GenerateAlloyLogsSecretData(cluster, true, "", creds, nil)
	if err != nil {
		t.Fatalf("GenerateAlloyLogsSecretData() failed: %v", err)
	}
	if _, ok := data[AuditEventHubConnectionStringKey]; ok {
		t.Errorf("secret has %s without an audit event hub", AuditEventHubConnectionStringKey)
	}
}
