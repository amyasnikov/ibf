package auth

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/amyasnikov/iacinator/internal/domain/settings"
	portsauth "github.com/amyasnikov/iacinator/internal/ports/auth"
)

func TestLDAPProviderDisabled(t *testing.T) {
	provider := NewLDAPProvider(settings.LDAPSettings{URL: "invalid"})
	for _, password := range []string{"", "password"} {
		identity, err := provider.AuthenticatePassword(context.Background(), "user", password)
		assert.ErrorIs(t, err, portsauth.ErrUserNotFound)
		assert.Equal(t, portsauth.Identity{}, identity)
	}
}
