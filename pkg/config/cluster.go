package config

import (
	"fmt"

	clusterv1 "sigs.k8s.io/cluster-api/api/core/v1beta2"
)

const (
	AWSClusterKind         = "AWSCluster"
	AWSClusterKindProvider = "capa"

	AWSManagedClusterKind         = "AWSManagedCluster"
	AWSManagedClusterKindProvider = "eks"

	AzureClusterKind         = "AzureCluster"
	AzureClusterKindProvider = "capz"

	AzureManagedClusterKind         = "AzureManagedCluster"
	AzureManagedClusterKindProvider = "aks"

	AzureASOManagedClusterKind         = "AzureASOManagedCluster"
	AzureASOManagedClusterKindProvider = "aks"

	VCDClusterKind         = "VCDCluster"
	VCDClusterKindProvider = "cloud-director"

	VSphereClusterKind         = "VSphereCluster"
	VSphereClusterKindProvider = "vsphere"

	GCPClusterKind         = "GCPCluster"
	GCPClusterKindProvider = "gcp"

	GCPManagedClusterKind         = "GCPManagedCluster"
	GCPManagedClusterKindProvider = "gke"

	ProxmoxClusterKind         = "ProxmoxCluster"
	ProxmoxClusterKindProvider = "proxmox"
)

// ClusterConfig represents the configuration for the management cluster.
type ClusterConfig struct {
	// BaseDomain is the base domain of the management cluster.
	BaseDomain string
	// Customer is the customer name of the management cluster.
	Customer string
	// CASecretNamespace is the namespace of the cert-manager CA Secret.
	CASecretNamespace string
	// CASecretName is the name of the cert-manager CA Secret (key: tls.crt).
	// Empty means public CA — Alloy uses the system trust store.
	CASecretName string
	// Name is the name of the management cluster.
	Name string
	// Pipeline is the pipeline name of the management cluster.
	Pipeline string
	// Region is the region of the management cluster.
	Region string
}

// Validate validates the cluster configuration.
func (c ClusterConfig) Validate() error {
	if c.Name == "" {
		return fmt.Errorf("cluster name is required")
	}
	// Add other validation rules as needed
	return nil
}

// IsWorkloadCluster determines if the given cluster is a workload cluster (not the management cluster).
func (c ClusterConfig) IsWorkloadCluster(cluster *clusterv1.Cluster) bool {
	return cluster.Name != c.Name
}

// GetClusterType returns the type of the cluster (management_cluster or workload_cluster).
func (c ClusterConfig) GetClusterType(cluster *clusterv1.Cluster) string {
	if c.IsWorkloadCluster(cluster) {
		return "workload_cluster"
	}
	return "management_cluster"
}

// GetClusterProvider returns the provider for the given cluster.
func (c ClusterConfig) GetClusterProvider(cluster *clusterv1.Cluster) (string, error) {
	switch cluster.Spec.InfrastructureRef.Kind {
	case AWSClusterKind:
		return AWSClusterKindProvider, nil
	case AWSManagedClusterKind:
		return AWSManagedClusterKindProvider, nil
	case AzureClusterKind:
		return AzureClusterKindProvider, nil
	case AzureManagedClusterKind:
		return AzureManagedClusterKindProvider, nil
	case AzureASOManagedClusterKind:
		return AzureASOManagedClusterKindProvider, nil
	case VCDClusterKind:
		return VCDClusterKindProvider, nil
	case VSphereClusterKind:
		return VSphereClusterKindProvider, nil
	case GCPClusterKind:
		return GCPClusterKindProvider, nil
	case GCPManagedClusterKind:
		return GCPManagedClusterKindProvider, nil
	case ProxmoxClusterKind:
		return ProxmoxClusterKindProvider, nil
	}

	return "", fmt.Errorf("unknown cluster provider for %s", cluster.Spec.InfrastructureRef.Kind)
}

// IsManagedControlPlaneProvider reports whether the provider runs the Kubernetes API server
// on its own infrastructure (EKS, AKS, GKE). No node of such a cluster holds the API server's
// files, such as its audit log.
func IsManagedControlPlaneProvider(provider string) bool {
	switch provider {
	case AWSManagedClusterKindProvider, AzureManagedClusterKindProvider, GCPManagedClusterKindProvider:
		return true
	}
	return false
}

// IsVCenterProvider returns true if the given cluster is a vCenter provider (vSphere or VCD).
func (c ClusterConfig) IsVCenterProvider(cluster *clusterv1.Cluster) bool {
	provider, err := c.GetClusterProvider(cluster)
	if err != nil {
		return false
	}

	return provider == VSphereClusterKindProvider || provider == VCDClusterKindProvider
}
