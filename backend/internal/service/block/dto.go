package block

import (
	"time"

	domainblock "github.com/amyasnikov/iacinator/internal/domain/block"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/service"
)

type BlockTemplateCreateRequest struct {
	Name       string                 `json:"name"        binding:"required"`
	FormFields []domainblock.Field    `json:"form_fields" binding:"dive"`
	Validator  ValidatorCreateRequest `json:"validator"`
	IaC        IaCCreateRequest       `json:"iac"         binding:"required"`
}

type BlockTemplateCreateResponse struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type BlockTemplateUpdateRequest struct {
	Name       *string                `json:"name"`
	FormFields []domainblock.Field    `json:"form_fields" binding:"dive"`
	Validator  ValidatorUpdateRequest `json:"validator"`
	IaC        IaCUpdateRequest       `json:"iac"`
}

type BlockTemplate struct {
	ID         int64               `json:"id"`
	Name       string              `json:"name"`
	Infra      meta.Link           `json:"infra"`
	FormFields []domainblock.Field `json:"form_fields"`
	Validator  Validator           `json:"validator"`
	IaC        IaC                 `json:"iac"`
	CreatedAt  time.Time           `json:"created_at"`
	UpdatedAt  time.Time           `json:"updated_at"`
}

type ValidatorCreateRequest struct {
	Type    string         `json:"type"`
	FileID  *int64         `json:"file" binding:"omitempty,gt=0"`
	Context map[string]any `json:"context"`
}

type ValidatorUpdateRequest struct {
	Type    *string               `json:"type"`
	FileID  service.OptionalInt64 `json:"file"`
	Context map[string]any        `json:"context"`
}

type Validator struct {
	Type    string         `json:"type"`
	File    meta.Link      `json:"file"`
	Context map[string]any `json:"context"`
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
