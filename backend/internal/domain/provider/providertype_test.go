package provider

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/amyasnikov/ibf/internal/domain/meta"
)

func TestProviderTypeAsLink(t *testing.T) {
	t.Parallel()

	assert.Equal(t, meta.Link{ID: 1, Name: "aws"}, ProviderType{ID: 1, Name: "aws"}.AsLink())
	assert.Equal(t, meta.EmptyLink, ProviderType{Name: "aws"}.AsLink())
}

func TestProviderTypeValidate(t *testing.T) {
	t.Parallel()

	pt := ProviderType{
		Name:    "aws-main",
		Link:    "hashicorp/aws",
		Version: "1.2.3-beta.1",
	}
	err := pt.Validate()
	assert.NoError(t, err)
	assert.Equal(t, EmptyProviderSchema, pt.Schema)
	assert.Empty(t, pt.SecretOverrides)
}

func TestProviderTypeValidateAcceptsSecretOverrides(t *testing.T) {
	t.Parallel()

	pt := ProviderType{
		Name:            "aws",
		Link:            "hashicorp/aws",
		Version:         "1.2.3",
		SecretOverrides: []string{"/secret_key", "/roles/*/external_id"},
	}
	assert.NoError(t, pt.Validate())
}

func TestProviderTypeValidateRejectsInvalidSecretOverrides(t *testing.T) {
	t.Parallel()

	for _, override := range []string{"", "secret_key"} {
		pt := ProviderType{
			Name:            "aws",
			Link:            "hashicorp/aws",
			Version:         "1.2.3",
			SecretOverrides: []string{override},
		}
		err := pt.Validate()
		meta.AssertValidationErrorContains(t, err, "non-root JSON Pointers")
	}
}

func TestProviderTypeValidateRejectsSecretOverrideEndingWithWildcard(t *testing.T) {
	t.Parallel()

	pt := ProviderType{
		Name:            "aws",
		Link:            "hashicorp/aws",
		Version:         "1.2.3",
		SecretOverrides: []string{"/roles/*"},
	}
	err := pt.Validate()
	meta.AssertValidationErrorContains(t, err, "JSON pointer cannot end with *")
}

func TestProviderTypeValidateAcceptsHostnameSource(t *testing.T) {
	t.Parallel()

	pt := ProviderType{
		Name:    "azure",
		Link:    "registry.terraform.io/hashicorp/azurerm",
		Version: "3.4.5",
	}
	assert.NoError(t, pt.Validate())
}

func TestProviderTypeValidateAcceptsPulumiStyleLink(t *testing.T) {
	t.Parallel()

	pt := ProviderType{
		Name:    "pulumi-aws",
		Link:    "pulumi:providers:aws",
		Version: "3.4.5",
	}
	assert.NoError(t, pt.Validate())
}

func TestProviderTypeValidateRejectsBadName(t *testing.T) {
	t.Parallel()

	pt := ProviderType{
		Name:    "Aws",
		Link:    "hashicorp/aws",
		Version: "1.2.3",
	}
	err := pt.Validate()
	meta.AssertValidationErrorContains(t, err, "must start with a lowercase letter")
}

func TestProviderTypeValidateRejectsEmptyLink(t *testing.T) {
	t.Parallel()

	pt := ProviderType{
		Name:    "aws",
		Link:    "",
		Version: "1.2.3",
	}
	err := pt.Validate()
	meta.AssertValidationErrorContains(t, err, "field is required")
}

func TestProviderTypeValidateRejectsBadLink(t *testing.T) {
	t.Parallel()

	pt := ProviderType{
		Name:    "aws",
		Link:    "hashicorp/aws bad",
		Version: "1.2.3",
	}
	err := pt.Validate()
	meta.AssertValidationErrorContains(t, err, "URL-safe characters")
}

func TestProviderTypeValidateRejectsBadVersion(t *testing.T) {
	t.Parallel()

	pt := ProviderType{
		Name:    "aws",
		Link:    "hashicorp/aws",
		Version: ".1.2",
	}
	err := pt.Validate()
	meta.AssertValidationErrorContains(t, err, "must contain only")
}

func TestProviderTypeUpdateDefaultValuesValidatesPartialConfig(t *testing.T) {
	t.Parallel()

	pt := ProviderType{
		Name: "aws", Link: "hashicorp/aws", Version: "1.2.3",
		Schema: ProviderSchema{Provider: []byte(`{
			"type":"object",
			"properties":{
				"region":{"type":"string"},
				"account":{"type":"string"},
				"config":{"type":"object","required":["endpoint"]}
			},
			"required":["region","account"],
			"additionalProperties":false
		}`)},
	}
	assert.NoError(t, pt.UpdateDefaultValues(map[string]any{"region": "eu-central-1"}))
	assert.ErrorContains(t, pt.UpdateDefaultValues(map[string]any{"region": 42}), "$.region")
	assert.ErrorContains(t, pt.UpdateDefaultValues(map[string]any{"config": map[string]any{}}), "endpoint")
	assert.ErrorContains(t, pt.UpdateDefaultValues(map[string]any{"unknown": true}), "additionalProperties")
	assert.Equal(t, map[string]any{"region": "eu-central-1"}, pt.DefaultValues)
}

func TestProviderTypeUpdateDefaultsRequiresSyncedSchema(t *testing.T) {
	t.Parallel()

	pt := ProviderType{
		Name: "aws", Link: "hashicorp/aws", Version: "1.2.3",
	}
	err := pt.UpdateDefaultValues(map[string]any{"region": "eu-central-1"})
	meta.AssertValidationErrorContains(t, err, "provider schema is not synchronized")
}
