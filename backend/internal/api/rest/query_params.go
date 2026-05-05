package rest

import (
	"strings"
)

type pageQuery struct {
	Page int `form:"page,default=1"  binding:"min=1"`
	Size int `form:"size,default=50" binding:"min=1"`
}

func (q pageQuery) GetPage() int {
	return q.Page
}

func (q pageQuery) GetSize() int {
	return q.Size
}

func (q pageQuery) Clean() error {
	return nil
}

// userQuery binds GET /users list query params
type userQuery struct {
	pageQuery
	Sort        string `form:"sort"         binding:"omitempty,oneof=username -username email -email created_at -created_at updated_at -updated_at id -id"`
	Username    string `form:"username"                                                                                                                    op:"like"`
	Email       string `form:"email"                                                                                                                       op:"like"`
	IsSuperuser *bool  `form:"is_superuser"`
}

// teamQuery binds GET /teams list query params
type teamQuery struct {
	pageQuery
	Sort      string `form:"sort"       binding:"omitempty,oneof=short_name -short_name full_name -full_name created_at -created_at updated_at -updated_at id -id"`
	ShortName string `form:"short_name"                                                                                                                            op:"like"`
}

// infraQuery binds GET /infras list query params
type infraQuery struct {
	pageQuery
	Sort string `form:"sort" binding:"omitempty,oneof=name -name created_at -created_at updated_at -updated_at team_id -team_id type -type executable -executable id -id"`
	Name string `form:"name"                                                                                                                                              op:"like"`
	Type string `form:"type"`
}

// infraTenantQuery binds GET /tenants list query params
type infraTenantQuery struct {
	pageQuery
	Sort    string `form:"sort"     binding:"omitempty,oneof=name -name created_at -created_at updated_at -updated_at infra_id -infra_id id -id"`
	InfraID int64  `form:"infra_id"                                                                                                              field:"infra_id"`
	Name    string `form:"name"                                                                                                                                   op:"like"`
}

// jobQuery binds GET /jobs list query params
type jobQuery struct {
	pageQuery
	Sort     string `form:"sort"     binding:"omitempty,oneof=id -id workflow -workflow status -status started_at -started_at finished_at -finished_at created_at -created_at"`
	Workflow string `form:"workflow"`
	Status   string `form:"status"`
}

// dataSourceQuery binds GET /teams/:id/datasources list query params
type dataSourceQuery struct {
	pageQuery
	Sort string `form:"sort" binding:"omitempty,oneof=name -name created_at -created_at updated_at -updated_at type -type id -id"`
	Name string `form:"name"                                                                                                      op:"like"`
	Type string `form:"type"`
}

// dataFileQuery binds GET /datasources/:id/files list query params
type dataFileQuery struct {
	pageQuery
	Sort string `form:"sort" binding:"omitempty,oneof=path -path created_at -created_at updated_at -updated_at id -id"`
	Path string `form:"path"                                                                                           op:"like"`
}

// providerTypeQuery binds GET /infras/:id/providertypes list query params
type providerTypeQuery struct {
	pageQuery
	Sort string `form:"sort" binding:"omitempty,oneof=name -name created_at -created_at updated_at -updated_at id -id link -link"`
	Name string `form:"name"                                                                                                      op:"like"`
}

// providerQuery binds GET /infras/:id/providers list query params
type providerQuery struct {
	pageQuery
	Sort         string `form:"sort"          binding:"omitempty,oneof=name -name created_at -created_at updated_at -updated_at provider_type -provider_type id -id"`
	ProviderType int64  `form:"provider_type"                                                                                                                        field:"provider_type_id"`
	Name         string `form:"name"                                                                                                                                                          op:"like"`
}

func (q *providerQuery) Clean() error {
	if strings.HasSuffix(q.Sort, "provider_type") {
		q.Sort += "_id"
	}
	return nil
}
