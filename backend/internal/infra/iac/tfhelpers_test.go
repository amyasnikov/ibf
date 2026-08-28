package iac

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domblock "github.com/amyasnikov/iacinator/internal/domain/block"
	"github.com/amyasnikov/iacinator/internal/domain/infra"
	"github.com/amyasnikov/iacinator/internal/domain/provider"
)

func TestRenderTerraformModuleResolvesDefaultsFromNullValues(t *testing.T) {
	t.Parallel()

	blk := domblock.Block{
		Name: "database",
		Template: domblock.BlockTemplate{FormFields: []domblock.Field{
			domblock.StringField{
				BaseField: domblock.BaseField{Name: "region", Mode: domblock.FieldModeOptional},
				Default:   new("eu-central-1"),
			},
			domblock.NumberField{
				BaseField: domblock.BaseField{Name: "replicas", Mode: domblock.FieldModeOptional},
				Default:   new(float64(2)),
			},
			domblock.BooleanField{
				BaseField: domblock.BaseField{Name: "enabled", Mode: domblock.FieldModeOptional},
				Default:   new(true),
			},
			domblock.StringField{
				BaseField: domblock.BaseField{Name: "description", Mode: domblock.FieldModeOptional},
			},
		}},
		Values: map[string]any{
			"region":      nil,
			"replicas":    nil,
			"enabled":     nil,
			"description": nil,
		},
	}
	scope := infra.NewFullInfraScope(infra.InfraScope{}, nil, nil)
	module, err := renderTerraformModule(
		&scope,
		blk,
		"./database",
		func(provider.Provider) (string, string, error) { return "", "", nil },
	)
	require.NoError(t, err)

	data, err := json.Marshal(module)
	require.NoError(t, err)
	assert.JSONEq(t, `{"source":"./database","region":"eu-central-1","replicas":2,"enabled":true}`, string(data))
}
