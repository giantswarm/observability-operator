package config

import (
	"net/url"
	"strings"
	"testing"
)

func TestGrafanaConfigValidate(t *testing.T) {
	valid := GrafanaConfig{ //nolint:gosec // G101: object names, not credentials.
		URL:                          &url.URL{Scheme: "http", Host: "grafana.monitoring.svc.cluster.local"},
		JWTOrgMappingSecretEnabled:   true,
		JWTOrgMappingSecretNamespace: "monitoring",
		JWTOrgMappingSecretName:      "grafana-mcp-org-mapping",
		JWTOrgMappingDeploymentName:  "grafana-mcp",
	}

	tests := []struct {
		name string
		// mutate turns the valid config into the one under test. wantErr is the fragment
		// the message must contain; empty means the config is accepted.
		mutate  func(*GrafanaConfig)
		wantErr string
	}{
		{
			name:   "defaults",
			mutate: func(*GrafanaConfig) {},
		},
		{
			name:    "no URL",
			mutate:  func(c *GrafanaConfig) { c.URL = nil },
			wantErr: "grafana URL is required",
		},
		{
			name:    "no JWT org mapping secret namespace",
			mutate:  func(c *GrafanaConfig) { c.JWTOrgMappingSecretNamespace = "" },
			wantErr: "JWT org mapping secret namespace must be set",
		},
		{
			name:    "no JWT org mapping secret name",
			mutate:  func(c *GrafanaConfig) { c.JWTOrgMappingSecretName = "" },
			wantErr: "JWT org mapping secret name must be set",
		},
		{
			name:    "no JWT org mapping deployment name",
			mutate:  func(c *GrafanaConfig) { c.JWTOrgMappingDeploymentName = "" },
			wantErr: "JWT org mapping deployment name must be set",
		},
		{
			name: "JWT org mapping secret disabled without namespace, name and deployment name",
			mutate: func(c *GrafanaConfig) {
				c.JWTOrgMappingSecretEnabled = false
				c.JWTOrgMappingSecretNamespace = ""
				c.JWTOrgMappingSecretName = ""
				c.JWTOrgMappingDeploymentName = ""
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := valid
			tt.mutate(&c)

			err := c.Validate()
			switch {
			case tt.wantErr == "" && err != nil:
				t.Errorf("Validate() failed: %v", err)
			case tt.wantErr != "" && err == nil:
				t.Errorf("Validate() succeeded, expected an error about %q", tt.wantErr)
			case tt.wantErr != "" && !strings.Contains(err.Error(), tt.wantErr):
				t.Errorf("Validate() error does not mention %q: %v", tt.wantErr, err)
			}
		})
	}
}
