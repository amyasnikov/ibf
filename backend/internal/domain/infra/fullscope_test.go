package infra

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/amyasnikov/infrabuf/internal/domain/block"
	"github.com/amyasnikov/infrabuf/internal/domain/provider"
)

func TestFullInfraScopeConfigProviderIDs(t *testing.T) {
	t.Parallel()

	template := block.BlockTemplate{FormFields: []block.Field{
		block.ProviderField{BaseField: block.BaseField{Name: "primary"}},
		block.ProviderField{BaseField: block.BaseField{Name: "secondary"}},
		block.StringField{Name: "region"},
	}}
	blocks := []block.Block{
		{ID: 1, Template: template, Values: map[string]any{"primary": int64(5), "secondary": nil, "region": "x"}},
		{ID: 2, Template: template, Values: map[string]any{"primary": float64(3), "secondary": int64(5)}},
	}
	scope := NewFullInfraScope(InfraScope{DefaultProvider: &provider.Provider{ID: 9}}, blocks, nil)

	assert.ElementsMatch(t, []int64{3, 5, 9}, scope.ConfigProviderIDs().ToSlice())
	assert.True(t, NewFullInfraScope(InfraScope{}, nil, nil).ConfigProviderIDs().IsEmpty())
}

func TestFullInfraScopeResolveProviderByName(t *testing.T) {
	t.Parallel()

	scope := NewFullInfraScope(InfraScope{}, nil, []provider.Provider{{ID: 4, Name: "prod"}})

	p, ok := scope.ResolveProviderByName("prod")
	assert.True(t, ok)
	assert.Equal(t, int64(4), p.ID)
	_, ok = scope.ResolveProviderByName("dev")
	assert.False(t, ok)
}
