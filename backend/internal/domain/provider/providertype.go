package provider

import (
	"regexp"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
)

var (
	providerTypeNamePattern    = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)
	providerTypeVersionPattern = regexp.MustCompile(`^\d+\.\d+\.\d+(?:[-+][0-9A-Za-z.-]+)*$`)
	providerLinkPattern        = regexp.MustCompile(`^[A-Za-z0-9._~:/?#\[\]@!$&'()*+,;=%-]+$`)
)

type ProviderType struct {
	ID              int64
	Name            string
	Link            string
	Version         string
	Schema          map[string]any
	SchemaIsSyncing bool
}

func (p ProviderType) GetID() int64             { return p.ID }
func (p ProviderType) GetType() meta.EntityType { return meta.EntityTypeProviderType }

func (p *ProviderType) Validate() error {
	errs := meta.NewEntityValidationError("Provider Type")
	errs.AddError(meta.ValidateFieldLength("name", p.Name, 1, 255))
	if p.Name != "" && !providerTypeNamePattern.MatchString(p.Name) {
		errs.AddError(meta.NewFieldError(
			"name",
			"must start with a lowercase letter and contain only lowercase letters, digits, or hyphens",
		))
	}

	errs.AddError(validateProviderSource(p.Link))

	errs.AddError(meta.ValidateFieldLength("version", p.Version, 5, 128))
	if p.Version != "" && !providerTypeVersionPattern.MatchString(p.Version) {
		errs.AddError(meta.NewFieldError("version", "must be a valid semver version"))
	}

	if p.Schema == nil {
		p.Schema = map[string]any{}
	}
	return errs.Err()
}

func validateProviderSource(source string) error {
	if err := meta.ValidateFieldLength("link", source, 1, 255); err != nil {
		return err
	}
	if !providerLinkPattern.MatchString(source) {
		return meta.NewFieldError(
			"link",
			"must contain only URL-safe characters and no spaces",
		)
	}
	return nil
}
