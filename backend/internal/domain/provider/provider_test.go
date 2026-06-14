package provider

import (
	"encoding/json"
	"testing"

	"github.com/amyasnikov/iacinator/internal/domain/meta"

	"github.com/stretchr/testify/assert"
)

func validProviderType() ProviderType {
	return ProviderType{ID: 1, Name: "aws", Link: "hashicorp/aws"}
}

func TestProviderValidateHappyPath(t *testing.T) {
	t.Parallel()

	p := Provider{
		Name:   "my-provider",
		Values: json.RawMessage(`{"region":"us-east-1"}`),
		Type:   validProviderType(),
	}
	assert.NoError(t, p.Validate())
}

func TestProviderValidateRejectsEmptyName(t *testing.T) {
	t.Parallel()

	p := Provider{Name: "", Values: json.RawMessage(`{}`), Type: validProviderType()}
	err := p.Validate()
	meta.AssertValidationErrorContains(t, err, "field is required")
}

func TestProviderValidateRejectsUppercaseName(t *testing.T) {
	t.Parallel()

	p := Provider{Name: "MyProvider", Values: json.RawMessage(`{}`), Type: validProviderType()}
	err := p.Validate()
	meta.AssertValidationErrorContains(t, err, "must start with a lowercase letter")
}

func TestProviderValidateRejectsNameStartingWithDigit(t *testing.T) {
	t.Parallel()

	p := Provider{Name: "1provider", Values: json.RawMessage(`{}`), Type: validProviderType()}
	err := p.Validate()
	meta.AssertValidationErrorContains(t, err, "must start with a lowercase letter")
}

func TestProviderValidateRejectsNameStartingWithHyphen(t *testing.T) {
	t.Parallel()

	p := Provider{Name: "-provider", Values: json.RawMessage(`{}`), Type: validProviderType()}
	err := p.Validate()
	meta.AssertValidationErrorContains(t, err, "must start with a lowercase letter")
}

func TestProviderValidateAcceptsHyphensAndDigits(t *testing.T) {
	t.Parallel()

	p := Provider{Name: "aws-prod-01", Values: json.RawMessage(`{}`), Type: validProviderType()}
	assert.NoError(t, p.Validate())
}

func TestProviderValidateRejectsWithoutType(t *testing.T) {
	t.Parallel()

	p := Provider{Name: "aws", Values: json.RawMessage(`{"anything":"goes"}`)}
	err := p.Validate()
	meta.AssertValidationErrorContains(t, err, "provider type is not set")
}

func TestProviderValidatePassesWithEmptySchema(t *testing.T) {
	t.Parallel()

	p := Provider{Name: "aws", Values: json.RawMessage(`{"anything":"goes"}`), Type: validProviderType()}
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
	p := Provider{Name: "aws", Values: json.RawMessage(`{"region":"us-east-1"}`), Type: pt}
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
	p := Provider{Name: "aws", Values: json.RawMessage(`{}`), Type: pt}
	err := p.Validate()
	meta.AssertValidationErrorContains(t, err, "invalid schema")
}
