package user

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestToken(t *testing.T) {
	generated := GenerateToken()
	parsed, err := ParseToken(generated.RawToken())
	require.NoError(t, err)
	assert.Equal(t, generated, parsed)
	token := ApiToken{TokenHash: generated.Hash()}
	assert.True(t, token.SecretMatches(parsed))
	assert.False(t, token.SecretMatches(GenerateToken()))
	assert.False(t, token.IsExpired())
	expired := time.Now().Add(-time.Hour)
	token.ExpiresAt = &expired
	assert.True(t, token.IsExpired())
	for _, raw := range []string{
		"", "1.secret", TokenPrefix + "1", TokenPrefix + "0." + strings.Repeat("A", 22),
		TokenPrefix + "-1." + strings.Repeat("A", 22), TokenPrefix + "abc.secret",
		TokenPrefix + "1.!", TokenPrefix + "1.", TokenPrefix + "1.AA",
	} {
		_, err := ParseToken(raw)
		assert.Error(t, err, raw)
	}
}

func TestTokenGrants(t *testing.T) {
	for _, tc := range []struct {
		name   string
		grants TokenGrants
		allows []Grant
		full   bool
	}{
		{name: "none", grants: TokenGrants{}},
		{name: "write", grants: TokenGrants{Write: true}, allows: []Grant{GrantWrite}},
		{name: "workflows", grants: TokenGrants{Workflows: true}, allows: []Grant{GrantWorkflows}},
		{name: "apply", grants: TokenGrants{Apply: true}, allows: []Grant{GrantApply}},
		{
			name:   "full",
			grants: TokenGrants{Write: true, Workflows: true, Apply: true},
			allows: []Grant{GrantWrite, GrantWorkflows, GrantApply},
			full:   true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, grant := range []Grant{GrantWrite, GrantWorkflows, GrantApply} {
				assert.Equal(t, slices.Contains(tc.allows, grant), tc.grants.Allows(grant), grant)
			}
			assert.False(t, tc.grants.Allows("unknown"))
			assert.Equal(t, tc.full, tc.grants.IsFull())
		})
	}
}
