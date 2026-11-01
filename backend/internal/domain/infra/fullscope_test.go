package infra

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/amyasnikov/infrabuf/internal/domain/provider"
)

func TestFullInfraScopeResolveProviderByName(t *testing.T) {
	t.Parallel()

	scope := NewFullInfraScope(InfraScope{}, nil, []provider.Provider{{ID: 4, Name: "prod"}})

	p, ok := scope.ResolveProviderByName("prod")
	assert.True(t, ok)
	assert.Equal(t, int64(4), p.ID)
	_, ok = scope.ResolveProviderByName("dev")
	assert.False(t, ok)
}
