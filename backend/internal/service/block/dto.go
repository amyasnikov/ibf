package block

import (
	"bytes"
	"encoding/json"
	"errors"
	"time"

	domainblock "github.com/amyasnikov/ibf/internal/domain/block"
	"github.com/amyasnikov/ibf/internal/domain/meta"
)

type BlockTemplateCreateRequest struct {
	Name       string                  `json:"name"        binding:"required"`
	FormFields []domainblock.Field     `json:"form_fields" binding:"dive"`
	Validator  *ValidatorCreateRequest `json:"validator"`
	IaC        IaCCreateRequest        `json:"iac"         binding:"required"`
}

func (r *BlockTemplateCreateRequest) UnmarshalJSON(data []byte) error {
	payload := struct {
		Name       string                  `json:"name"`
		FormFields json.RawMessage         `json:"form_fields"`
		Validator  *ValidatorCreateRequest `json:"validator"`
		IaC        IaCCreateRequest        `json:"iac"`
	}{}
	if err := json.Unmarshal(data, &payload); err != nil {
		return validatorContextError(err)
	}
	r.Name = payload.Name
	r.Validator = payload.Validator
	r.IaC = payload.IaC
	r.FormFields = []domainblock.Field{}
	if payload.FormFields != nil {
		fields, err := UnmarshalFields(payload.FormFields)
		if err != nil {
			return err
		}
		r.FormFields = fields
	}
	return nil
}

type BlockTemplateCreateResponse struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type BlockTemplateUpdateRequest struct {
	Name         *string                 `json:"name"`
	FormFields   *[]domainblock.Field    `json:"form_fields" binding:"omitempty,dive"`
	Validator    *ValidatorUpdateRequest `json:"validator"`
	IaC          *IaCUpdateRequest       `json:"iac"`
	validatorSet bool
}

func (r *BlockTemplateUpdateRequest) UnmarshalJSON(data []byte) error {
	payload := struct {
		Name       *string           `json:"name"`
		FormFields json.RawMessage   `json:"form_fields"`
		Validator  json.RawMessage   `json:"validator"`
		IaC        *IaCUpdateRequest `json:"iac"`
	}{}
	r.Name = nil
	r.FormFields = nil
	r.IaC = nil
	r.validatorSet = false
	r.Validator = nil
	if err := json.Unmarshal(data, &payload); err != nil {
		return err
	}
	r.Name = payload.Name
	r.IaC = payload.IaC
	if payload.FormFields != nil {
		fields, err := UnmarshalFields(payload.FormFields)
		if err != nil {
			return err
		}
		r.FormFields = &fields
	}
	if payload.Validator == nil {
		return nil
	}
	r.validatorSet = true
	if bytes.Equal(bytes.TrimSpace(payload.Validator), []byte("null")) {
		return nil
	}
	var validator ValidatorUpdateRequest
	if err := json.Unmarshal(payload.Validator, &validator); err != nil {
		return validatorContextError(err)
	}
	r.Validator = &validator
	return nil
}

func validatorContextError(err error) error {
	if typeErr, ok := errors.AsType[*json.UnmarshalTypeError](err); ok &&
		(typeErr.Field == "validator.user_context" || typeErr.Field == "user_context") {
		return meta.NewEntityValErrorField("BlockTemplate", "validator.user_context", "must be a JSON object")
	}
	return err
}

func (r BlockTemplateUpdateRequest) ValidatorIsSet() bool {
	return r.validatorSet || r.Validator != nil
}

type ValidatorBrief struct {
	Type       string    `json:"type"`
	DataSource meta.Link `json:"data_source"`
	Path       string    `json:"path"`
}

type BlockTemplateBrief struct {
	ID             int64           `json:"id"`
	Name           string          `json:"name"`
	Infra          meta.Link       `json:"infra"`
	FormFieldCount int             `json:"form_field_count"`
	Validator      *ValidatorBrief `json:"validator"`
	IaC            IaC             `json:"iac"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
}

type BlockTemplate struct {
	ID             int64               `json:"id"`
	Name           string              `json:"name"`
	Infra          meta.Link           `json:"infra"`
	FormFields     []domainblock.Field `json:"form_fields"`
	FormFieldCount int                 `json:"form_field_count"`
	Validator      *Validator          `json:"validator"`
	IaC            IaC                 `json:"iac"`
	CreatedAt      time.Time           `json:"created_at"`
	UpdatedAt      time.Time           `json:"updated_at"`
}

type BlockCreateRequest struct {
	OwnerManaged    bool           `json:"owner_managed"`
	ScopeID         int64          `json:"scope"          binding:"required,gt=0"`
	Name            string         `json:"name"           binding:"required"`
	BlockTemplateID int64          `json:"block_template" binding:"required,gt=0"`
	Values          map[string]any `json:"values"         binding:"required"`
}

func (r *BlockCreateRequest) UnmarshalJSON(data []byte) error {
	payload := struct {
		OwnerManaged    bool            `json:"owner_managed"`
		ScopeID         int64           `json:"scope"`
		Name            string          `json:"name"`
		BlockTemplateID int64           `json:"block_template"`
		Values          json.RawMessage `json:"values"`
	}{}
	if err := json.Unmarshal(data, &payload); err != nil {
		return err
	}
	r.Name = payload.Name
	r.ScopeID = payload.ScopeID
	r.BlockTemplateID = payload.BlockTemplateID
	r.OwnerManaged = payload.OwnerManaged
	r.Values = nil
	if payload.Values != nil {
		values, err := unmarshalBlockValues(payload.Values)
		if err != nil {
			return err
		}
		r.Values = values
	}
	return nil
}

type BlockCreateResponse struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type BlockUpdateRequest struct {
	Name   *string         `json:"name"`
	Values *map[string]any `json:"values"`
}

func (r *BlockUpdateRequest) UnmarshalJSON(data []byte) error {
	payload := struct {
		Name   *string         `json:"name"`
		Values json.RawMessage `json:"values"`
	}{}
	r.Name = nil
	r.Values = nil
	if err := json.Unmarshal(data, &payload); err != nil {
		return err
	}
	r.Name = payload.Name
	if payload.Values != nil {
		values, err := unmarshalBlockValues(payload.Values)
		if err != nil {
			return err
		}
		r.Values = &values
	}
	return nil
}

type BlockBrief struct {
	OwnerManaged  bool                    `json:"owner_managed"`
	ID            int64                   `json:"id"`
	Name          string                  `json:"name"`
	Scope         meta.Link               `json:"scope"`
	Infra         meta.Link               `json:"infra"`
	BlockTemplate meta.Link               `json:"block_template"`
	Status        domainblock.BlockStatus `json:"status"`
	CreatedAt     time.Time               `json:"created_at"`
	UpdatedAt     time.Time               `json:"updated_at"`
}

type Block struct {
	BlockBrief
	Values         map[string]any `json:"values"`
	DefinedSecrets []string       `json:"defined_secrets"`
	Outputs        map[string]any `json:"outputs"`
}

func unmarshalBlockValues(data []byte) (map[string]any, error) {
	data = bytes.TrimSpace(data)
	if len(data) == 0 || bytes.Equal(data, []byte("null")) {
		return nil, blockValuesObjectError()
	}
	var values map[string]any
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err := decoder.Decode(&values); err != nil {
		if _, ok := errors.AsType[*json.UnmarshalTypeError](err); ok {
			return nil, blockValuesObjectError()
		}
		return nil, err
	}
	if values == nil {
		return nil, blockValuesObjectError()
	}
	return values, nil
}

func blockValuesObjectError() error {
	return meta.NewFieldSchemaError("values", []meta.SchemaError{
		meta.NewSchemaError("must be a JSON object"),
	}).AsValidationError("Block")
}

type ValidatorCreateRequest struct {
	Type         string         `json:"type"         binding:"required"`
	DataSourceID int64          `json:"data_source"  binding:"required,gt=0"`
	Path         string         `json:"path"         binding:"required"`
	UserContext  map[string]any `json:"user_context"`
}

type ValidatorUpdateRequest struct {
	Type         string         `json:"type"        binding:"required"`
	DataSourceID int64          `json:"data_source" binding:"required,gt=0"`
	Path         string         `json:"path"        binding:"required"`
	UserContext  map[string]any `json:"user_context"`
}

type Validator struct {
	Type        string         `json:"type"`
	DataSource  meta.Link      `json:"data_source"`
	Path        string         `json:"path"`
	UserContext map[string]any `json:"user_context,omitempty"`
	Error       string         `json:"error,omitempty"`
}

type IaCCreateRequest struct {
	DataSourceID int64  `json:"data_source" binding:"required,gt=0"`
	Path         string `json:"path"        binding:"required"`
}

type IaCUpdateRequest struct {
	DataSourceID *int64  `json:"data_source" binding:"omitempty,gt=0"`
	Path         *string `json:"path"`
}

type IaC struct {
	DataSource meta.Link `json:"data_source"`
	Path       string    `json:"path"`
}
