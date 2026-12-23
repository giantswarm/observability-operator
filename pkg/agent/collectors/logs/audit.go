package logs

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/util/validation"
	clusterv1 "sigs.k8s.io/cluster-api/api/core/v1beta2"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/giantswarm/observability-operator/pkg/config"
)

const (
	// AuditEventHubSecretSuffix is the suffix of the Secret that cluster-aks has ASO write the
	// audit Event Hub connection string to, next to the Cluster: <cluster>-audit-eventhub.
	AuditEventHubSecretSuffix = "-audit-eventhub" //nolint:gosec // G101: a Secret name, not a credential.
	// auditEventHubSecretKey is the key of the connection string in that Secret.
	auditEventHubSecretKey = "primaryConnectionString"
	// auditEventHubName is the Event Hub that cluster-aks streams the audit logs into.
	auditEventHubName = "audit"
	// auditEventHubKafkaPort is the port of the Event Hubs Kafka endpoint Alloy reads from.
	auditEventHubKafkaPort = "9093"

	// AuditEventHubConnectionStringKey is the key of the connection string in the Alloy logs Secret.
	AuditEventHubConnectionStringKey = "audit-eventhub-connection-string" //nolint:gosec // G101: a Secret key, not a credential.
)

// AuditEventHub is the Azure Event Hub an AKS cluster streams its API server audit logs into.
type AuditEventHub struct {
	// Namespace is the Event Hubs Kafka endpoint as HOST:PORT.
	Namespace string
	// Name is the Event Hub to consume.
	Name string
	// ConnectionString authenticates the consumer. It goes into the Secret, never the ConfigMap.
	ConnectionString string
}

// AuditEventHubSecretName returns the name of the Secret holding the audit Event Hub connection
// string of the given cluster.
func AuditEventHubSecretName(clusterName string) string {
	return clusterName + AuditEventHubSecretSuffix
}

// ReadAuditEventHub returns the audit Event Hub of an AKS cluster, or nil when the cluster has
// none: it is not on AKS, or its audit logging is off (global.controlPlane.logging.audit in
// cluster-aks), or ASO has not written the connection string yet.
func ReadAuditEventHub(ctx context.Context, c client.Reader, cluster *clusterv1.Cluster, provider string) (*AuditEventHub, error) {
	if provider != config.AzureManagedClusterKindProvider {
		return nil, nil
	}

	secret := &corev1.Secret{}
	key := client.ObjectKey{Namespace: cluster.Namespace, Name: AuditEventHubSecretName(cluster.Name)}
	if err := c.Get(ctx, key, secret); err != nil {
		if apierrors.IsNotFound(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to read audit event hub secret %s: %w", key, err)
	}

	connectionString := string(secret.Data[auditEventHubSecretKey])
	if connectionString == "" {
		return nil, nil
	}

	namespace, err := eventHubKafkaEndpoint(connectionString)
	if err != nil {
		return nil, fmt.Errorf("invalid audit event hub connection string in secret %s: %w", key, err)
	}

	return &AuditEventHub{
		Namespace:        namespace,
		Name:             auditEventHubName,
		ConnectionString: connectionString,
	}, nil
}

// eventHubKafkaEndpoint returns the Kafka endpoint (HOST:9093) of the Event Hubs namespace named
// in the Endpoint field of a connection string such as
// "Endpoint=sb://ns.servicebus.windows.net/;SharedAccessKeyName=audit;SharedAccessKey=...". The
// string of a rule scoped to one Event Hub also has an EntityPath field, which is not needed here.
// Errors never contain any part of the connection string.
func eventHubKafkaEndpoint(connectionString string) (string, error) {
	for field := range strings.SplitSeq(connectionString, ";") {
		name, value, ok := strings.Cut(strings.TrimSpace(field), "=")
		if !ok || !strings.EqualFold(name, "Endpoint") {
			continue
		}
		endpoint, err := url.Parse(value)
		if err != nil {
			// The parse error quotes its input, which can hold the key when the string is malformed.
			return "", errors.New("endpoint is not a valid URL")
		}
		// The host goes into the ConfigMap. Without this check, a string separated by anything but
		// semicolons would parse as one long host that includes the key.
		host := strings.ToLower(endpoint.Hostname())
		if len(validation.IsDNS1123Subdomain(host)) > 0 {
			return "", errors.New("endpoint host is not a valid DNS name")
		}
		// With a slash after the host, the wrongly separated fields end up in the path instead.
		if endpoint.Path != "" && endpoint.Path != "/" {
			return "", errors.New("endpoint has a path")
		}
		return host + ":" + auditEventHubKafkaPort, nil
	}
	return "", fmt.Errorf("no endpoint")
}
