package provider

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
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
