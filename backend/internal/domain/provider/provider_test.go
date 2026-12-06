package provider

import (
	"encoding/json"
	"testing"

	"github.com/amyasnikov/ibf/internal/domain/meta"

	"github.com/stretchr/testify/assert"
)

func testProviderValues(raw string) map[string]any {
	var values map[string]any
	if err := json.Unmarshal([]byte(raw), &values); err != nil {
		panic(err)
	}
	return values
}

func providerValuesJSON(values map[string]any) string {
	encoded, err := json.Marshal(values)
	if err != nil {
		panic(err)
	}
	return string(encoded)
}

func validProviderType() ProviderType {
	return ProviderType{ID: 1, Name: "aws", Link: "hashicorp/aws"}
}

func TestProviderValidateHappyPath(t *testing.T) {
	t.Parallel()

	p := Provider{
		Name:   "my-provider",
		Values: testProviderValues(`{"region":"us-east-1"}`),
		Type:   validProviderType(),
	}
	assert.NoError(t, p.Validate())
}

func TestProviderValidateRejectsEmptyName(t *testing.T) {
	t.Parallel()

	p := Provider{Name: "", Values: testProviderValues(`{}`), Type: validProviderType()}
	err := p.Validate()
	meta.AssertValidationErrorContains(t, err, "field is required")
}

func TestProviderValidateRejectsUppercaseName(t *testing.T) {
	t.Parallel()

	p := Provider{Name: "MyProvider", Values: testProviderValues(`{}`), Type: validProviderType()}
	err := p.Validate()
	meta.AssertValidationErrorContains(t, err, "must start with a lowercase letter")
}

func TestProviderValidateRejectsNameStartingWithDigit(t *testing.T) {
	t.Parallel()

	p := Provider{Name: "1provider", Values: testProviderValues(`{}`), Type: validProviderType()}
	err := p.Validate()
	meta.AssertValidationErrorContains(t, err, "must start with a lowercase letter")
}

func TestProviderValidateRejectsNameStartingWithHyphen(t *testing.T) {
	t.Parallel()

	p := Provider{Name: "-provider", Values: testProviderValues(`{}`), Type: validProviderType()}
	err := p.Validate()
	meta.AssertValidationErrorContains(t, err, "must start with a lowercase letter")
}

func TestProviderValidateAcceptsHyphensAndDigits(t *testing.T) {
	t.Parallel()

	p := Provider{Name: "aws-prod-01", Values: testProviderValues(`{}`), Type: validProviderType()}
	assert.NoError(t, p.Validate())
}

func TestProviderValidateRejectsWithoutType(t *testing.T) {
	t.Parallel()

	p := Provider{Name: "aws", Values: testProviderValues(`{"anything":"goes"}`)}
	err := p.Validate()
	meta.AssertValidationErrorContains(t, err, "provider type is not set")
}

func TestProviderValidatePassesWithEmptySchema(t *testing.T) {
	t.Parallel()

	p := Provider{Name: "aws", Values: testProviderValues(`{"anything":"goes"}`), Type: validProviderType()}
	assert.NoError(t, p.Validate())
}

func TestProviderValidateValuesPassesWithValidData(t *testing.T) {
	t.Parallel()

	pt := validProviderType()
	pt.Schema = ProviderSchema{
		Provider: json.RawMessage(`{
			"type": "object",
			"properties": {
				"region": {"type": "string"}
			},
			"required": ["region"]
		}`),
	}
	p := Provider{Name: "aws", Values: testProviderValues(`{"region":"us-east-1"}`), Type: pt}
	assert.NoError(t, p.Validate())
}

func TestProviderValidateValuesRejectsInvalidData(t *testing.T) {
	t.Parallel()

	pt := validProviderType()
	pt.Schema = ProviderSchema{
		Provider: json.RawMessage(`{
			"type": "object",
			"properties": {
				"region": {"type": "string"}
			},
			"required": ["region"]
		}`),
	}
	p := Provider{Name: "aws", Values: testProviderValues(`{}`), Type: pt}
	err := p.Validate()
	meta.AssertValidationErrorContains(t, err, "invalid schema")
}

func TestProviderEffectiveValuesUsesShallowOverrides(t *testing.T) {
	t.Parallel()

	defaults := map[string]any{
		"inherited": "default",
		"null":      "default",
		"false":     true,
		"zero":      1,
		"object":    map[string]any{"default": true},
		"array":     []any{"default"},
	}
	local := map[string]any{
		"null":   nil,
		"false":  false,
		"zero":   0,
		"object": map[string]any{},
		"array":  []any{},
	}
	p := Provider{Values: local, Type: ProviderType{DefaultValues: defaults}}

	effective := p.EffectiveValues()
	assert.Equal(t, map[string]any{
		"inherited": "default",
		"null":      nil,
		"false":     false,
		"zero":      0,
		"object":    map[string]any{},
		"array":     []any{},
	}, effective)
	assert.Equal(t, map[string]any{"default": true}, defaults["object"])
	assert.Equal(t, "default", defaults["null"])
	effective["inherited"] = "changed"
	assert.Equal(t, "default", defaults["inherited"])
	assert.NotNil(t, (Provider{}).EffectiveValues())
}

func TestProviderValidateNormalizesValuesAndUsesDefaults(t *testing.T) {
	t.Parallel()

	p := Provider{Name: "aws", Type: validProviderType()}
	assert.NoError(t, p.Validate())
	assert.NotNil(t, p.Values)
	assert.NotNil(t, p.Type.DefaultValues)

	p.Type.Schema = ProviderSchema{Provider: json.RawMessage(`{
		"type":"object",
		"properties":{"region":{"type":"string"}},
		"required":["region"]
	}`)}
	p.Type.DefaultValues = map[string]any{"region": "eu-central-1"}
	assert.NoError(t, p.Validate())
	p.Values = map[string]any{"region": 42}
	assert.Error(t, p.Validate())
}
