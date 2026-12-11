package provider

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"time"

	"github.com/amyasnikov/ibf/internal/domain/job"
	"github.com/amyasnikov/ibf/internal/domain/meta"
	domainprovider "github.com/amyasnikov/ibf/internal/domain/provider"
)

type ProviderTypeSchemaSyncArgs struct {
	JobID          int64 `json:"job_id,omitempty"`
	ProviderTypeID int64 `json:"provider_type_id"`
}

func (a ProviderTypeSchemaSyncArgs) Kind() string {
	return string(job.WorkflowProviderTypeSchemaSync)
}

func (a *ProviderTypeSchemaSyncArgs) SetJobID(id int64) {
	a.JobID = id
}

type ProviderTypeCreateRequest struct {
	Name            string   `json:"name"             binding:"required"`
	Link            string   `json:"link"             binding:"required"`
	Version         string   `json:"version"          binding:"required"`
	SecretOverrides []string `json:"secret_overrides"`
}

type ProviderTypeCreateResponse struct {
	ID    int64     `json:"id"`
	Infra meta.Link `json:"infra"`
	Name  string    `json:"name"`
}

type ProviderTypeUpdateRequest struct {
	Version         *string         `json:"version"`
	DefaultValues   *map[string]any `json:"default_values" swaggertype:"object"`
	SecretOverrides *[]string       `json:"secret_overrides"`
}

func (r *ProviderTypeUpdateRequest) UnmarshalJSON(data []byte) error {
	payload := struct {
		Version         *string         `json:"version"`
		DefaultValues   json.RawMessage `json:"default_values"`
		SecretOverrides *[]string       `json:"secret_overrides"`
	}{}
	if err := json.Unmarshal(data, &payload); err != nil {
		return err
	}
	r.Version = payload.Version
	r.DefaultValues = nil
	r.SecretOverrides = payload.SecretOverrides
	if payload.DefaultValues != nil {
		values, err := decodeProviderValues(payload.DefaultValues, "default_values")
		if err != nil {
			return err
		}
		r.DefaultValues = &values
	}
	return nil
}

type ProviderCreateRequest struct {
	Name           string         `json:"name"          binding:"required"`
	ProviderTypeID int64          `json:"provider_type" binding:"required"`
	Values         map[string]any `json:"values"        binding:"required" swaggertype:"object"`
}

func (r *ProviderCreateRequest) UnmarshalJSON(data []byte) error {
	payload := struct {
		Name           string          `json:"name"`
		ProviderTypeID int64           `json:"provider_type"`
		Values         json.RawMessage `json:"values"`
	}{}
	if err := json.Unmarshal(data, &payload); err != nil {
		return err
	}
	r.Name = payload.Name
	r.ProviderTypeID = payload.ProviderTypeID
	r.Values = nil
	if payload.Values != nil {
		values, err := decodeProviderValues(payload.Values, "values")
		if err != nil {
			return err
		}
		r.Values = values
	}
	return nil
}

type ProviderCreateResponse struct {
	ID    int64     `json:"id"`
	Infra meta.Link `json:"infra"`
	Name  string    `json:"name"`
}

type ProviderUpdateRequest struct {
	Values        *map[string]any `json:"values" swaggertype:"object"`
	ManagedBySync *bool           `json:"managed_by_sync"`
}

func (r *ProviderUpdateRequest) UnmarshalJSON(data []byte) error {
	payload := struct {
		Values        json.RawMessage `json:"values"`
		ManagedBySync *bool           `json:"managed_by_sync"`
	}{}
	if err := json.Unmarshal(data, &payload); err != nil {
		return err
	}
	r.Values = nil
	r.ManagedBySync = payload.ManagedBySync
	if payload.Values != nil {
		values, err := decodeProviderValues(payload.Values, "values")
		if err != nil {
			return err
		}
		r.Values = &values
	}
	return nil
}

func decodeProviderValues(data []byte, field string) (map[string]any, error) {
	if len(bytes.TrimSpace(data)) == 0 || bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil, providerValuesError(field, "must be a JSON object")
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	var values map[string]any
	if err := decoder.Decode(&values); err != nil {
		if _, ok := errors.AsType[*json.UnmarshalTypeError](err); ok {
			return nil, providerValuesError(field, "must be a JSON object")
		}
		return nil, err
	}
	if values == nil {
		return nil, providerValuesError(field, "must be a JSON object")
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return nil, providerValuesError(field, "must contain one JSON object")
	}
	return values, nil
}

func providerValuesError(field, requirement string) error {
	typeErr := &json.UnmarshalTypeError{
		Value: "invalid provider values",
		Type:  reflect.TypeFor[map[string]any](),
		Field: field,
	}
	return fmt.Errorf("%s %s: %w", field, requirement, typeErr)
}

type ProviderBrief struct {
	ID            int64     `json:"id"`
	Infra         meta.Link `json:"infra"`
	ProviderType  meta.Link `json:"provider_type"`
	Name          string    `json:"name"`
	ManagedBySync bool      `json:"managed_by_sync"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type Provider struct {
	ProviderBrief
	EffectiveValues map[string]any                      `json:"effective_values" swaggertype:"object"`
	ValueMeta       map[string]domainprovider.ValueMeta `json:"value_meta"`
}

type ProviderTypeBrief struct {
	ID            int64     `json:"id"`
	Infra         meta.Link `json:"infra"`
	Name          string    `json:"name"`
	Link          string    `json:"link"`
	Version       string    `json:"version"`
	ProviderCount int       `json:"provider_count"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	LockedByJob   meta.Link `json:"locked_by_job"`
}

type ProviderType struct {
	ProviderTypeBrief
	Schema           domainprovider.ProviderSchema       `json:"schema" swaggertype:"object"`
	DefaultValues    map[string]any                      `json:"default_values" swaggertype:"object"`
	DefaultValueMeta map[string]domainprovider.ValueMeta `json:"default_value_meta"`
	SecretOverrides  []string                            `json:"secret_overrides"`
}
