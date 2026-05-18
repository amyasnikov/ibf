package block

import (
	"bytes"
	"encoding/json"
	"time"

	domainblock "github.com/amyasnikov/iacinator/internal/domain/block"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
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
		return err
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
		return err
	}
	r.Validator = &validator
	return nil
}

func (r BlockTemplateUpdateRequest) ValidatorIsSet() bool {
	return r.validatorSet || r.Validator != nil
}

type BlockTemplate struct {
	ID         int64               `json:"id"`
	Name       string              `json:"name"`
	Infra      meta.Link           `json:"infra"`
	FormFields []domainblock.Field `json:"form_fields,omitempty"`
	Validator  *Validator          `json:"validator"`
	IaC        IaC                 `json:"iac"`
	CreatedAt  time.Time           `json:"created_at"`
	UpdatedAt  time.Time           `json:"updated_at"`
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
