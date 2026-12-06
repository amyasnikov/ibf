package provider

import (
	"encoding/json"
	"maps"

	"github.com/amyasnikov/ibf/internal/domain/meta"
)

type Provider struct {
	ID     int64
	Name   string
	Values map[string]any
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

func (p Provider) EffectiveValues() map[string]any {
	result := maps.Clone(p.Type.DefaultValues)
	if result == nil {
		result = map[string]any{}
	}
	maps.Copy(result, p.Values)
	return result
}

// Snapshot returns the audit representation of the provider without schema-marked secrets.
func (p Provider) Snapshot() (any, error) {
	values, err := p.GetSafeValues()
	if err != nil {
		return nil, err
	}
	return struct {
		Name         string         `json:"name"`
		ProviderType meta.Link      `json:"provider_type"`
		Values       map[string]any `json:"values"`
	}{
		Name:         p.Name,
		ProviderType: p.Type.AsLink(),
		Values:       values,
	}, nil
}

func (p *Provider) Validate() error {
	if p.Values == nil {
		p.Values = map[string]any{}
	}
	if p.Type.DefaultValues == nil {
		p.Type.DefaultValues = map[string]any{}
	}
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
		values, err := json.Marshal(p.EffectiveValues())
		if err != nil {
			return err
		}
		schemaErrors, err := p.Type.Schema.ValidateProvider(values)
		if err != nil {
			return err
		}
		if len(schemaErrors) > 0 {
			errs.AddError(meta.NewFieldSchemaError("values", schemaErrors))
		}
	}
	return errs.Err()
}
