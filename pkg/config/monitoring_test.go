package config

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMonitoringConfigValidateManagementClusterRemoteWriteURL(t *testing.T) {
	tests := []struct {
		name    string
		url     string
		wantErr bool
	}{
		{name: "empty keeps the public gateway", url: ""},
		{name: "in-cluster http URL", url: "http://mimir-gateway.mimir.svc/api/v1/push"},
		{name: "https URL", url: "https://mimir.test.gigantic.io/api/v1/push"},
		{name: "missing scheme", url: "mimir-gateway.mimir.svc/api/v1/push", wantErr: true},
		{name: "unsupported scheme", url: "grpc://mimir-gateway.mimir.svc:9095", wantErr: true},
		{name: "missing host", url: "http:///api/v1/push", wantErr: true},
		{name: "port without host", url: "http://:80/api/v1/push", wantErr: true},
		{name: "missing push path", url: "http://mimir-gateway.mimir.svc", wantErr: true},
		{name: "root path only", url: "http://mimir-gateway.mimir.svc/", wantErr: true},
		{name: "not a URL", url: "http://mimir gateway/api/v1/push", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := MonitoringConfig{ManagementClusterRemoteWriteURL: tt.url}.Validate()
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
		})
	}
}
