package user

import (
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
