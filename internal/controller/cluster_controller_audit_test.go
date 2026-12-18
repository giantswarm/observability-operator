package controller

import (
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
)

func TestMapAuditEventHubSecretToCluster(t *testing.T) {
	tests := []struct {
		name       string
		objectName string
		want       []reconcile.Request
	}{
		{
			name:       "audit event hub secret",
			objectName: "eitco-test-audit-eventhub",
			want:       []reconcile.Request{{NamespacedName: types.NamespacedName{Namespace: "org-eitco", Name: "eitco-test"}}},
		},
		{name: "other secret", objectName: "eitco-test-aso-credentials"},
		{name: "suffix only", objectName: "-audit-eventhub"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			secret := &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: tt.objectName, Namespace: "org-eitco"}}
			got := mapAuditEventHubSecretToCluster(secret)
			if len(got) != len(tt.want) || (len(got) == 1 && got[0] != tt.want[0]) {
				t.Errorf("mapAuditEventHubSecretToCluster(%q) = %v, want %v", tt.objectName, got, tt.want)
			}
		})
	}
}
