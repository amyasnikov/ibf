package provider

import (
	"encoding/json"
	"regexp"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
)

var (
	providerTypeNamePattern = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)
	// ASCII, 1–128 chars; may contain letters, digits, _, ., -; must not start with . or -
	providerTypeVersionPattern = regexp.MustCompile(`^[a-zA-Z0-9_][a-zA-Z0-9_.-]{0,127}$`)
	providerLinkPattern        = regexp.MustCompile(`^[A-Za-z0-9._~:/?#\[\]@!$&'()*+,;=%-]+$`)
)

type ProviderType struct {
	ID              int64
	Name            string
	Link            string
	Version         string
	Schema          json.RawMessage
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

	errs.AddError(meta.ValidateFieldLength("version", p.Version, 1, 128))
	if p.Version != "" && !providerTypeVersionPattern.MatchString(p.Version) {
		errs.AddError(
			meta.NewFieldError("version", "must contain only letters, digits, _, ., - and not start with . or -"),
		)
	}

	if len(p.Schema) == 0 {
		p.Schema = json.RawMessage{}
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
