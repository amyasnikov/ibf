package provider

import (
	"encoding/json"

	"github.com/amyasnikov/infrabuf/internal/domain/meta"
)

type Provider struct {
	ID     int64
	Name   string
	Values json.RawMessage
	Type   ProviderType
}

func (p Provider) GetID() int64             { return p.ID }
func (p Provider) GetName() string          { return p.Name }
func (p Provider) GetType() meta.EntityType { return meta.EntityTypeProvider }

func (p Provider) AsLink() meta.Link {
	if p.ID == 0 {
		return meta.EmptyLink
	}
	return meta.Link{ID: p.ID, Name: p.Name}
}

// Snapshot returns the audit representation of the provider without schema-marked secrets.
func (p Provider) Snapshot() (any, error) {
	values, err := p.GetSafeValues()
	if err != nil {
		return nil, err
	}
	return struct {
		Name         string          `json:"name"`
		ProviderType meta.Link       `json:"provider_type"`
		Values       json.RawMessage `json:"values"`
	}{
		Name:         p.Name,
		ProviderType: p.Type.AsLink(),
		Values:       values,
	}, nil
}

func (p *Provider) Validate() error {
	errs := meta.NewEntityValidationError("Provider")
	errs.AddError(meta.ValidateFieldLength("name", p.Name, 1, 255))
	if p.Name != "" && !providerTypeNamePattern.MatchString(p.Name) {
		errs.AddError(meta.NewFieldError(
			"name",
			"must start with a lowercase letter and contain only lowercase letters, digits, or hyphens",
		))
	}
	if p.Type.ID == 0 {
		errs.AddError(meta.NewFieldError("values", "provider type is not set"))
	} else if len(p.Type.Schema.Provider) > 0 {
		schemaErrors, err := p.Type.Schema.ValidateProvider(p.Values)
		if err != nil {
			return err
		}
		if len(schemaErrors) > 0 {
			errs.AddError(meta.NewFieldSchemaError("values", schemaErrors))
		}
	}
	return errs.Err()
}
