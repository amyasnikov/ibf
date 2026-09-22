package queryparams

import (
	"fmt"
	"strings"

	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/internal/utils"
)

type Query interface {
	Clean() error
	GetPage() int
	GetSize() int
	GetSearchValue() string
	GetSearchFields() []string
	GetComplexFilters() []repository.QueryOption
	SetCaller(caller user.User)
	SetRawQuery(query map[string]any)
}

type baseQuery struct {
	Page   int    `form:"page,default=1" binding:"min=1"`
	Size   int    `form:"size,default=50" binding:"min=1"`
	Search string `form:"q"`
	caller user.User
}

func (q baseQuery) GetPage() int {
	return q.Page
}

func (q baseQuery) GetSize() int {
	return q.Size
}

func (q baseQuery) Clean() error {
	return nil
}

func (q baseQuery) GetSearchValue() string {
	return q.Search
}

func (q baseQuery) GetComplexFilters() []repository.QueryOption {
	return nil
}

func (q *baseQuery) SetCaller(caller user.User) {
	q.caller = caller
}

func (q baseQuery) SetRawQuery(query map[string]any) {}

// UserQuery binds GET /users list query params.
type UserQuery struct {
	baseQuery
	Sort           string `form:"sort" binding:"omitempty,oneof=username -username email -email created_at -created_at updated_at -updated_at id -id"`
	Username       string `form:"username"`
	Email          string `form:"email"`
	IsSuperuser    *bool  `form:"is_superuser"`
	IdentitySource string `form:"identity_source" binding:"omitempty,oneof=local ldap"`
}

func (q UserQuery) GetSearchFields() []string {
	return []string{"username", "email"}
}

// TeamQuery binds GET /teams list query params.
type TeamQuery struct {
	baseQuery
	Sort           string `form:"sort" binding:"omitempty,oneof=short_name -short_name full_name -full_name created_at -created_at updated_at -updated_at id -id"`
	ShortName      string `form:"short_name"`
	IdentitySource string `form:"identity_source" binding:"omitempty,oneof=local ldap"`
}

func (q TeamQuery) GetSearchFields() []string {
	return []string{"short_name", "full_name"}
}

// InfraQuery binds GET /infras list query params.
type InfraQuery struct {
	baseQuery
	Sort string `form:"sort" binding:"omitempty,oneof=name -name created_at -created_at updated_at -updated_at team_id -team_id type -type executable -executable id -id"`
	Name string `form:"name"`
	Type string `form:"type"`
	Mine bool   `form:"mine" field:"-"`
}

func (q InfraQuery) GetSearchFields() []string {
	return []string{"name"}
}

func (q InfraQuery) GetComplexFilters() []repository.QueryOption {
	if q.Mine {
		return []repository.QueryOption{repository.WithTeamAccess(q.caller.ID)}
	}
	return nil
}

// InfraScopeQuery binds GET /scopes list query params.
type InfraScopeQuery struct {
	baseQuery
	Sort    string `form:"sort" binding:"omitempty,oneof=name -name created_at -created_at updated_at -updated_at infra_id -infra_id id -id"`
	InfraID int64  `form:"infra" field:"infra_id"`
	Name    string `form:"name"`
	Mine    bool   `form:"mine" field:"-"`
}

func (q InfraScopeQuery) GetSearchFields() []string {
	return []string{"name"}
}

func (q InfraScopeQuery) GetComplexFilters() []repository.QueryOption {
	if q.Mine {
		return []repository.QueryOption{repository.WithTeamAccess(q.caller.ID)}
	}
	return nil
}

// JobQuery binds GET /jobs list query params.
type JobQuery struct {
	baseQuery
	Sort     string `form:"sort" binding:"omitempty,oneof=id -id workflow -workflow status -status started_at -started_at finished_at -finished_at created_at -created_at"`
	Workflow string `form:"workflow"`
	Status   string `form:"status"`
}

func (q JobQuery) GetSearchFields() []string {
	return []string{"workflow"}
}

// DataSourceQuery binds GET /teams/:id/datasources list query params.
type DataSourceQuery struct {
	baseQuery
	Sort string `form:"sort" binding:"omitempty,oneof=name -name created_at -created_at updated_at -updated_at type -type id -id"`
	Name string `form:"name"`
	Type string `form:"type"`
}

func (q DataSourceQuery) GetSearchFields() []string {
	return []string{"name"}
}

// DataFileQuery binds GET /datasources/:id/files list query params.
type DataFileQuery struct {
	baseQuery
	Sort string `form:"sort" binding:"omitempty,oneof=path -path created_at -created_at updated_at -updated_at id -id"`
	Path string `form:"path"`
}

func (q DataFileQuery) GetSearchFields() []string {
	return []string{"path"}
}

// ProviderTypeQuery binds GET /infras/:id/providertypes list query params.
type ProviderTypeQuery struct {
	baseQuery
	Sort string `form:"sort" binding:"omitempty,oneof=name -name created_at -created_at updated_at -updated_at id -id link -link"`
	Name string `form:"name"`
}

func (q ProviderTypeQuery) GetSearchFields() []string {
	return []string{"name"}
}

// ProviderQuery binds GET /infras/:id/providers list query params.
type ProviderQuery struct {
	baseQuery
	Sort         string `form:"sort" binding:"omitempty,oneof=name -name created_at -created_at updated_at -updated_at provider_type -provider_type id -id"`
	ProviderType int64  `form:"provider_type" field:"provider_type_id"`
	Name         string `form:"name"`
}

func (q ProviderQuery) GetSearchFields() []string {
	return []string{"name"}
}

func (q *ProviderQuery) Clean() error {
	if strings.HasSuffix(q.Sort, "provider_type") {
		q.Sort += "_id"
	}
	return nil
}

// BlockTemplateQuery binds GET /infras/:id/blocktemplates list query params.
type BlockTemplateQuery struct {
	baseQuery
	Sort string `form:"sort" binding:"omitempty,oneof=name -name created_at -created_at updated_at -updated_at id -id"`
	Name string `form:"name"`
}

func (q BlockTemplateQuery) GetSearchFields() []string {
	return []string{"name"}
}

// BlockQuery binds GET /scopes/:id/blocks and GET /blocktemplates/:id/blocks list query params.
type BlockQuery struct {
	baseQuery
	Sort               string  `form:"sort" binding:"omitempty,oneof=name -name created_at -created_at updated_at -updated_at id -id"`
	BlockTemplateID    int64   `form:"block_template" field:"block_template_id"`
	BlockTemplateIn    []int64 `form:"block_template__in" field:"block_template_id" op:"in"`
	Name               string  `form:"name"`
	NameRegex          string  `form:"name__regex" field:"name" op:"regex"`
	Status             string  `form:"status" binding:"omitempty,oneof=new applied changed"`
	RequiresValidation *bool   `form:"requires_validation"`
	values             map[string][]string
}

// CustomFilterQuery binds GET /scopes/:id/customfilters list query params.
type CustomFilterQuery struct {
	baseQuery
}

func (q CustomFilterQuery) GetSearchFields() []string {
	return nil
}

func (q BlockQuery) GetSearchFields() []string {
	return []string{"name"}
}

// fills values
func (q *BlockQuery) SetRawQuery(query map[string]any) {
	values := map[string][]string{}
	for key, value := range query {
		qkeys := strings.SplitN(key, "__", 2)
		if qkeys[0] != "values" || len(qkeys) != 2 {
			continue
		}
		valkey := qkeys[1]
		switch v := value.(type) {
		case []string:
			values[valkey] = v
		case []any:
			values[valkey] = utils.ConvertSlice(v, func(i any) (string, bool) {
				return fmt.Sprintf("%v", i), true
			})
		case any:
			values[valkey] = []string{fmt.Sprintf("%v", v)}
		}
	}
	if len(values) > 0 {
		q.values = values
	}
}

func (q BlockQuery) GetComplexFilters() []repository.QueryOption {
	if q.values == nil {
		return nil
	}
	return []repository.QueryOption{repository.WithBlockValues(q.values)}
}
