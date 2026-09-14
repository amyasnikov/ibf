package queryparams

import "strings"

type Query interface {
	Clean() error
	GetPage() int
	GetSize() int
	GetSearchValue() string
	GetSearchFields() []string
}

type PageQuery struct {
	Page   int    `form:"page,default=1" binding:"min=1"`
	Size   int    `form:"size,default=50" binding:"min=1"`
	Search string `form:"q"`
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

func (q PageQuery) GetSearchValue() string {
	return q.Search
}

// UserQuery binds GET /users list query params.
type UserQuery struct {
	PageQuery
	Sort           string `form:"sort" binding:"omitempty,oneof=username -username email -email created_at -created_at updated_at -updated_at id -id"`
	Username       string `form:"username"`
	Email          string `form:"email"`
	IsSuperuser    *bool  `form:"is_superuser"`
	IdentitySource string `form:"identity_source" binding:"omitempty,oneof=local ldap"`
}

func (q UserQuery) GetSearchFields() []string { return []string{"username", "email"} }

// TeamQuery binds GET /teams list query params.
type TeamQuery struct {
	PageQuery
	Sort           string `form:"sort" binding:"omitempty,oneof=short_name -short_name full_name -full_name created_at -created_at updated_at -updated_at id -id"`
	ShortName      string `form:"short_name"`
	IdentitySource string `form:"identity_source" binding:"omitempty,oneof=local ldap"`
}

func (q TeamQuery) GetSearchFields() []string { return []string{"short_name", "full_name"} }

// InfraQuery binds GET /infras list query params.
type InfraQuery struct {
	PageQuery
	Sort string `form:"sort" binding:"omitempty,oneof=name -name created_at -created_at updated_at -updated_at team_id -team_id type -type executable -executable id -id"`
	Name string `form:"name"`
	Type string `form:"type"`
}

func (q InfraQuery) GetSearchFields() []string { return []string{"name"} }

// InfraScopeQuery binds GET /scopes list query params.
type InfraScopeQuery struct {
	PageQuery
	Sort    string `form:"sort" binding:"omitempty,oneof=name -name created_at -created_at updated_at -updated_at infra_id -infra_id id -id"`
	InfraID int64  `form:"infra_id" field:"infra_id"`
	Name    string `form:"name"`
}

func (q InfraScopeQuery) GetSearchFields() []string { return []string{"name"} }

// JobQuery binds GET /jobs list query params.
type JobQuery struct {
	PageQuery
	Sort     string `form:"sort" binding:"omitempty,oneof=id -id workflow -workflow status -status started_at -started_at finished_at -finished_at created_at -created_at"`
	Workflow string `form:"workflow"`
	Status   string `form:"status"`
}

func (q JobQuery) GetSearchFields() []string { return []string{"workflow"} }

// DataSourceQuery binds GET /teams/:id/datasources list query params.
type DataSourceQuery struct {
	PageQuery
	Sort string `form:"sort" binding:"omitempty,oneof=name -name created_at -created_at updated_at -updated_at type -type id -id"`
	Name string `form:"name"`
	Type string `form:"type"`
}

func (q DataSourceQuery) GetSearchFields() []string { return []string{"name"} }

// DataFileQuery binds GET /datasources/:id/files list query params.
type DataFileQuery struct {
	PageQuery
	Sort string `form:"sort" binding:"omitempty,oneof=path -path created_at -created_at updated_at -updated_at id -id"`
	Path string `form:"path"`
}

func (q DataFileQuery) GetSearchFields() []string { return []string{"path"} }

// ProviderTypeQuery binds GET /infras/:id/providertypes list query params.
type ProviderTypeQuery struct {
	PageQuery
	Sort string `form:"sort" binding:"omitempty,oneof=name -name created_at -created_at updated_at -updated_at id -id link -link"`
	Name string `form:"name"`
}

func (q ProviderTypeQuery) GetSearchFields() []string { return []string{"name"} }

// ProviderQuery binds GET /infras/:id/providers list query params.
type ProviderQuery struct {
	PageQuery
	Sort         string `form:"sort" binding:"omitempty,oneof=name -name created_at -created_at updated_at -updated_at provider_type -provider_type id -id"`
	ProviderType int64  `form:"provider_type" field:"provider_type_id"`
	Name         string `form:"name"`
}

func (q ProviderQuery) GetSearchFields() []string { return []string{"name"} }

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
	Name string `form:"name"`
}

func (q BlockTemplateQuery) GetSearchFields() []string { return []string{"name"} }

// BlockQuery binds GET /scopes/:id/blocks and GET /blocktemplates/:id/blocks list query params.
type BlockQuery struct {
	PageQuery
	Sort               string `form:"sort" binding:"omitempty,oneof=name -name created_at -created_at updated_at -updated_at id -id"`
	BlockTemplateID    int64  `form:"block_template" field:"block_template_id"`
	Name               string `form:"name"`
	Status             string `form:"status" binding:"omitempty,oneof=new applied changed"`
	RequiresValidation *bool  `form:"requires_validation"`
}

func (q BlockQuery) GetSearchFields() []string { return []string{"name"} }
