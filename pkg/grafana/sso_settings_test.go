package grafana

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/giantswarm/observability-operator/pkg/domain/organization"
)

const (
	ssoTestSharedOrg = "Shared Org"
	ssoTestTeamGroup = "team"
)

func TestGenerateGrafanaOrgsMapping(t *testing.T) {
	tests := []struct {
		name          string
		organizations []*organization.Organization
		expected      string
	}{
		{
			name: "one mapping per role",
			organizations: []*organization.Organization{
				organization.New(1, ssoTestSharedOrg, nil, []string{jwtTestAdminsGroup}, []string{"editor-group"}, []string{"viewer-group"}),
			},
			expected: `"admins:Shared Org:Admin" "editor-group:Shared Org:Editor" "viewer-group:Shared Org:Viewer"`,
		},
		{
			name: "wildcard listed as editor and viewer keeps the editor role",
			organizations: []*organization.Organization{
				organization.New(1, ssoTestSharedOrg, nil, []string{jwtTestAdminsGroup}, []string{"*"}, []string{"*"}),
			},
			expected: `"admins:Shared Org:Admin" "*:Shared Org:Editor"`,
		},
		{
			name: "group listed as admin and viewer keeps the admin role",
			organizations: []*organization.Organization{
				organization.New(1, ssoTestSharedOrg, nil, []string{ssoTestTeamGroup}, nil, []string{"*", ssoTestTeamGroup}),
			},
			expected: `"team:Shared Org:Admin" "*:Shared Org:Viewer"`,
		},
		{
			name: "group listed twice in one role is mapped once",
			organizations: []*organization.Organization{
				organization.New(1, ssoTestSharedOrg, nil, []string{jwtTestAdminsGroup}, []string{ssoTestTeamGroup, ssoTestTeamGroup}, nil),
			},
			expected: `"admins:Shared Org:Admin" "team:Shared Org:Editor"`,
		},
		{
			name: "same group in two organizations keeps both mappings",
			organizations: []*organization.Organization{
				organization.New(1, ssoTestSharedOrg, nil, []string{jwtTestAdminsGroup}, nil, []string{ssoTestTeamGroup}),
				organization.New(2, "Team Org", nil, []string{ssoTestTeamGroup}, nil, nil),
			},
			expected: `"admins:Shared Org:Admin" "team:Shared Org:Viewer" "team:Team Org:Admin"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual, err := generateGrafanaOrgsMapping(tt.organizations)
			require.NoError(t, err)
			assert.Equal(t, tt.expected, actual)
		})
	}
}
