package provider

import (
	"encoding/json"
	"regexp"

	"github.com/go-openapi/jsonpointer"

	"github.com/amyasnikov/ibf/internal/domain/meta"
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
	Schema          ProviderSchema
	effectiveSchema ProviderSchema
	DefaultValues   map[string]any
	SecretOverrides []string
	LockedByJob     meta.Link
}

func (p ProviderType) GetID() int64             { return p.ID }
func (p ProviderType) GetName() string          { return p.Name }
func (p ProviderType) GetType() meta.EntityType { return meta.EntityTypeProviderType }

func (p ProviderType) AsLink() meta.Link {
	if p.ID == 0 {
		return meta.EmptyLink
	}
	return meta.Link{ID: p.ID, Name: p.Name}
}

// Snapshot returns the audit representation of the provider type.
// The synced schema is omitted: it can be huge and is never edited manually.
func (p ProviderType) Snapshot() (any, error) {
	defaults, err := p.GetSafeDefaultValues()
	if err != nil {
		return nil, err
	}
	return struct {
		Name            string         `json:"name"`
		Link            string         `json:"link"`
		Version         string         `json:"version"`
		DefaultValues   map[string]any `json:"default_values"`
		SecretOverrides []string       `json:"secret_overrides"`
	}{
		Name:            p.Name,
		Link:            p.Link,
		Version:         p.Version,
		DefaultValues:   defaults,
		SecretOverrides: p.SecretOverrides,
	}, nil
}

func (p *ProviderType) Validate() error {
	if p.DefaultValues == nil {
		p.DefaultValues = map[string]any{}
	}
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

	if p.Schema.IsEmpty() {
		p.Schema = EmptyProviderSchema
		if len(p.DefaultValues) > 0 {
			errs.AddError(meta.NewFieldError("default_values", "provider schema is not synchronized"))
		}
	} else {
		defaults, err := json.Marshal(p.DefaultValues)
		if err != nil {
			return err
		}
		schemaErrors, err := p.Schema.ValidateProvider(defaults)
		if err != nil {
			return err
		}
		if len(schemaErrors) > 0 {
			errs.AddError(meta.NewFieldSchemaError("default_values", schemaErrors))
		}
	}
	errs.AddError(p.validateSecretOverrides())
	return errs.Err()
}

func (p *ProviderType) validateSecretOverrides() error {
	for _, override := range p.SecretOverrides {
		pointer, err := jsonpointer.New(override)
		if err != nil || pointer.IsEmpty() {
			return meta.NewFieldError(
				"secret_overrides",
				"must contain non-root JSON Pointers",
			)
		}
		if tokens := pointer.DecodedTokens(); tokens[len(tokens)-1] == "*" {
			return meta.NewFieldError(
				"secret_overrides",
				"JSON pointer cannot end with *",
			)
		}
	}
	return nil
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
