package logs

import (
	"context"
	"strings"
	"testing"

	"github.com/blang/semver/v4"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	clientrecord "k8s.io/client-go/tools/record"
	clusterv1 "sigs.k8s.io/cluster-api/api/core/v1beta2"
	"sigs.k8s.io/cluster-api/util/record"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	observabilityv1alpha1 "github.com/giantswarm/observability-operator/api/v1alpha1"
	"github.com/giantswarm/observability-operator/api/v1alpha2"
	"github.com/giantswarm/observability-operator/pkg/agent"
	"github.com/giantswarm/observability-operator/pkg/common/organization/mocks"
	"github.com/giantswarm/observability-operator/pkg/common/tenancy"
	"github.com/giantswarm/observability-operator/pkg/config"
	"github.com/giantswarm/observability-operator/pkg/credential"
)

// testRecorder is shared by the package because cluster-api's recorder can be set only once per
// process.
var testRecorder = clientrecord.NewFakeRecorder(100)

// A malformed audit Event Hub Secret must not hold back the rest of the logs config, such as a
// rotated Loki password, and must be visible on the Cluster without exposing the key.
func TestReconcileCreateMalformedAuditEventHubSecret(t *testing.T) {
	const key = "bXVzdC1ub3QtbGVhaw"

	record.InitFromRecorder(testRecorder)

	scheme := runtime.NewScheme()
	for _, add := range []func(*runtime.Scheme) error{corev1.AddToScheme, clusterv1.AddToScheme, v1alpha2.AddToScheme} {
		if err := add(scheme); err != nil {
			t.Fatalf("failed to build scheme: %v", err)
		}
	}
	// Commas instead of semicolons put the key into the endpoint, and the space makes it an
	// invalid URL, whose parse error would quote it.
	c := fake.NewClientBuilder().WithScheme(scheme).WithObjects(auditSecret(map[string][]byte{
		auditEventHubSecretKey: []byte("Endpoint=sb://bad host/,SharedAccessKey=" + key),
	})).Build()

	service := &Service{
		Client: c,
		Config: config.Config{
			Cluster:       config.ClusterConfig{BaseDomain: testBaseDomain, Name: managementClusterName},
			Logging:       config.LoggingConfig{Enabled: true, LokiMaxBackoffPeriod: "10m", LokiRemoteTimeout: "60s"},
			DefaultTenant: giantswarm,
		},
		ConfigurationRepository: agent.NewConfigurationRepository(c),
		OrganizationRepository:  mocks.NewMockOrganizationRepository("test-organization"),
		TenantRepository:        tenancy.NewTenantRepository(c),
	}
	cluster := &clusterv1.Cluster{
		ObjectMeta: metav1.ObjectMeta{Name: testCluster, Namespace: testNamespace},
		Spec: clusterv1.ClusterSpec{
			InfrastructureRef: clusterv1.ContractVersionedObjectReference{Kind: config.AzureASOManagedClusterKind},
		},
	}
	creds := credential.BackendCredentials{
		observabilityv1alpha1.CredentialBackendLogs: credential.BasicAuth{Username: "user", Password: "rotated-password"},
	}

	if err := service.ReconcileCreate(context.Background(), cluster, semver.MustParse("2.4.0"), "", creds); err != nil {
		t.Fatalf("ReconcileCreate() failed: %v", err)
	}

	secret := &corev1.Secret{}
	if err := c.Get(context.Background(), client.ObjectKeyFromObject(Secret(cluster)), secret); err != nil {
		t.Fatalf("logs secret was not saved: %v", err)
	}
	if !strings.Contains(string(secret.Data["values"]), "rotated-password") {
		t.Error("logs secret does not hold the current password")
	}
	configMap := &corev1.ConfigMap{}
	if err := c.Get(context.Background(), client.ObjectKeyFromObject(ConfigMap(cluster)), configMap); err != nil {
		t.Fatalf("logs configmap was not saved: %v", err)
	}
	if strings.Contains(configMap.Data["values"], "azure_event_hubs") {
		t.Error("logs configmap reads the event hub despite the malformed secret")
	}

	select {
	case event := <-testRecorder.Events:
		if !strings.HasPrefix(event, corev1.EventTypeWarning+" "+AuditEventHubErrorReason+" ") {
			t.Errorf("event = %q, want a %s warning", event, AuditEventHubErrorReason)
		}
		if strings.Contains(event, key) {
			t.Errorf("event exposes the key: %q", event)
		}
	default:
		t.Error("no event on the cluster")
	}
}
