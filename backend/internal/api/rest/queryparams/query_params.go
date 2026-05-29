package queryparams

import "strings"

type Query interface {
	Clean() error
	GetPage() int
	GetSize() int
}

type PageQuery struct {
	Page int `form:"page,default=1" binding:"min=1"`
	Size int `form:"size,default=50" binding:"min=1"`
}

func (q PageQuery) GetPage() int {
	return q.Page
}

func (q PageQuery) GetSize() int {
	return q.Size
}

func (q PageQuery) Clean() error {
	return nil
}

// UserQuery binds GET /users list query params.
type UserQuery struct {
	PageQuery
	Sort        string `form:"sort" binding:"omitempty,oneof=username -username email -email created_at -created_at updated_at -updated_at id -id"`
	Username    string `form:"username" op:"like"`
	Email       string `form:"email" op:"like"`
	IsSuperuser *bool  `form:"is_superuser"`
}

// TeamQuery binds GET /teams list query params.
type TeamQuery struct {
	PageQuery
	Sort      string `form:"sort" binding:"omitempty,oneof=short_name -short_name full_name -full_name created_at -created_at updated_at -updated_at id -id"`
	ShortName string `form:"short_name" op:"like"`
}

// InfraQuery binds GET /infras list query params.
type InfraQuery struct {
	PageQuery
	Sort string `form:"sort" binding:"omitempty,oneof=name -name created_at -created_at updated_at -updated_at team_id -team_id type -type executable -executable id -id"`
	Name string `form:"name" op:"like"`
	Type string `form:"type"`
}

// InfraTenantQuery binds GET /tenants list query params.
type InfraTenantQuery struct {
	PageQuery
	Sort    string `form:"sort" binding:"omitempty,oneof=name -name created_at -created_at updated_at -updated_at infra_id -infra_id id -id"`
	InfraID int64  `form:"infra_id" field:"infra_id"`
	Name    string `form:"name" op:"like"`
}

// JobQuery binds GET /jobs list query params.
type JobQuery struct {
	PageQuery
	Sort     string `form:"sort" binding:"omitempty,oneof=id -id workflow -workflow status -status started_at -started_at finished_at -finished_at created_at -created_at"`
	Workflow string `form:"workflow"`
	Status   string `form:"status"`
}

// DataSourceQuery binds GET /teams/:id/datasources list query params.
type DataSourceQuery struct {
	PageQuery
	Sort string `form:"sort" binding:"omitempty,oneof=name -name created_at -created_at updated_at -updated_at type -type id -id"`
	Name string `form:"name" op:"like"`
	Type string `form:"type"`
}

// DataFileQuery binds GET /datasources/:id/files list query params.
type DataFileQuery struct {
	PageQuery
	Sort string `form:"sort" binding:"omitempty,oneof=path -path created_at -created_at updated_at -updated_at id -id"`
	Path string `form:"path" op:"like"`
}

// ProviderTypeQuery binds GET /infras/:id/providertypes list query params.
type ProviderTypeQuery struct {
	PageQuery
	Sort string `form:"sort" binding:"omitempty,oneof=name -name created_at -created_at updated_at -updated_at id -id link -link"`
	Name string `form:"name" op:"like"`
}

// ProviderQuery binds GET /infras/:id/providers list query params.
type ProviderQuery struct {
	PageQuery
	Sort         string `form:"sort" binding:"omitempty,oneof=name -name created_at -created_at updated_at -updated_at provider_type -provider_type id -id"`
	ProviderType int64  `form:"provider_type" field:"provider_type_id"`
	Name         string `form:"name" op:"like"`
}

func (q *ProviderQuery) Clean() error {
	if strings.HasSuffix(q.Sort, "provider_type") {
		q.Sort += "_id"
	}
	return nil
}

// BlockTemplateQuery binds GET /infras/:id/blocktemplates list query params.
type BlockTemplateQuery struct {
	PageQuery
	Sort string `form:"sort" binding:"omitempty,oneof=name -name created_at -created_at updated_at -updated_at id -id"`
	Name string `form:"name" op:"like"`
}

// BlockQuery binds GET /tenants/:id/blocks and GET /blocktemplates/:id/blocks list query params.
type BlockQuery struct {
	PageQuery
	Sort string `form:"sort" binding:"omitempty,oneof=name -name created_at -created_at updated_at -updated_at id -id"`
	Name string `form:"name" op:"like"`
}
