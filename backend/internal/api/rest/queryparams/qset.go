package queryparams

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/amyasnikov/ibf/internal/domain/meta"
	"github.com/amyasnikov/ibf/internal/domain/user"
	"github.com/amyasnikov/ibf/internal/ports/repository"
)

type baseQSet struct {
	Page         int    `form:"page,default=1" binding:"min=1"`
	Size         int    `form:"size,default=50" binding:"min=1"`
	Search       string `form:"q"`
	searchFields []string
	rawValues    map[string][]string
	caller       user.User
	parsed       bool
}

func (s *baseQSet) Update(values map[string]any) {
	qvalues := formValues(values)
	s.UpdateRaw(qvalues)
}

func (s *baseQSet) UpdateRaw(values map[string][]string) {
	if s.rawValues == nil {
		s.rawValues = make(map[string][]string, len(values))
	}
	for key, value := range values {
		s.rawValues[key] = append(s.rawValues[key], value...)
	}
}

func (s *baseQSet) SetCaller(caller user.User) {
	s.caller = caller
}

func (s *baseQSet) baseQueryOptions() []repository.QueryOption {
	if !s.parsed {
		panic("baseQueryOptions must be called when query option set is already parsed")
	}
	opts := []repository.QueryOption{
		repository.WithPage(s.Page),
		repository.WithPageSize(s.Size),
	}
	if s.Search != "" {
		opts = append(opts, repository.WithSearch(s.searchFields, s.Search))
	}
	return opts
}

func (s *baseQSet) setParsed() {
	s.parsed = true
}

func (s *baseQSet) getRawValues() map[string][]string {
	return s.rawValues
}

func (s *baseQSet) SavedFilterID() int64 {
	raw, ok := s.rawValues["saved_filter"]
	if !ok || len(raw) == 0 {
		return 0
	}
	res, err := strconv.ParseInt(raw[0], 10, 64)
	if err != nil || res < 0 {
		return 0
	}
	return res
}

type ApiTokenQSet struct {
	baseQSet
	AllowWrite     *bool  `form:"allow_write"`
	AllowWorkflows *bool  `form:"allow_workflows"`
	AllowApply     *bool  `form:"allow_apply"`
	Sort           string `form:"sort" binding:"omitempty,oneof=id -id name -name created_at -created_at expires_at -expires_at"`
	Name           string `form:"name"`
	UserID         int64  `form:"user" field:"user_id"`
	Mine           bool   `form:"mine" field:"-"`
}

type auditCommonQSet struct {
	baseQSet
	Sort          string    `form:"sort" binding:"omitempty,oneof=id -id created_at -created_at action -action"`
	ID            []int64   `form:"id" op:"in" binding:"omitempty,dive,min=1"`
	ObjectType    []string  `form:"object_type" op:"in" binding:"omitempty,dive,oneof=data_source data_file infra provider_type provider block_template infra_scope block"`
	Object        []string  `form:"object" field:"-"`
	Action        []string  `form:"action" op:"in" binding:"omitempty,dive,oneof=create update delete execute"`
	Workflow      []string  `form:"workflow" field:"job_name" op:"in"`
	JobID         []int64   `form:"job" field:"job_id" op:"in" binding:"omitempty,dive,min=1"`
	CreatedAfter  time.Time `form:"created_after" field:"created_at" op:"gte"`
	CreatedBefore time.Time `form:"created_before" field:"created_at" op:"lte"`
	Detail        bool      `form:"detail" field:"-"`
	objects       []repository.AuditObject
}

type auditActorQSet struct {
	auditCommonQSet
	ActorID []int64 `form:"actor" field:"actor_id" op:"in" binding:"omitempty,dive,min=1"`
}

var auditObjectTypes = []meta.EntityType{
	meta.EntityTypeDataSource, meta.EntityTypeDataFile, meta.EntityTypeInfra, meta.EntityTypeProviderType,
	meta.EntityTypeProvider, meta.EntityTypeBlockTemplate, meta.EntityTypeInfraScope, meta.EntityTypeBlock,
}

// queryOptions parses audit filters of qset, which must embed s.
func (s *auditCommonQSet) queryOptions(qset qSet, searchFields []string) ([]repository.QueryOption, error) {
	s.searchFields = searchFields
	opts, err := parseAndExtract(qset, s.parseObjects)
	if err != nil {
		return nil, err
	}
	if len(s.objects) > 0 {
		opts = append(opts, repository.WithAuditObjects(s.objects))
	}
	if s.Detail {
		opts = append(opts, repository.WithAuditDetails())
	}
	return opts, nil
}

// parseObjects parses object values formatted as "<entity_type>:<id>".
func (s *auditCommonQSet) parseObjects() error {
	s.objects = make([]repository.AuditObject, 0, len(s.Object))
	for _, value := range s.Object {
		entityType, rawID, _ := strings.Cut(value, ":")
		id, err := strconv.ParseInt(rawID, 10, 64)
		if err != nil || id < 1 || !slices.Contains(auditObjectTypes, meta.EntityType(entityType)) {
			validationErr := meta.NewEntityValidationError("Request")
			validationErr.AddError(meta.NewFieldError("object", fmt.Sprintf(
				"%q must be <type>:<id> with a positive id and type one of: %s", value, auditObjectTypes,
			)))
			return validationErr
		}
		s.objects = append(s.objects, repository.AuditObject{EntityType: meta.EntityType(entityType), ID: id})
	}
	return nil
}

type AuditQSet struct {
	auditActorQSet
	ContextScope      int64 `form:"context_scope" binding:"min=0"`
	ContextInfra      int64 `form:"context_infra" binding:"min=0"`
	ContextTeam       int64 `form:"context_team" binding:"min=0"`
	ContextDataSource int64 `form:"context_datasource" binding:"min=0"`
}

func (s *AuditQSet) QueryOptions() ([]repository.QueryOption, error) {
	return s.queryOptions(s, []string{"object_name", "context_name", "actor_name", "job_name"})
}

// ScopeAuditQSet omits context filters because the scope route fixes the context to one scope.
type ScopeAuditQSet struct {
	auditActorQSet
}

func (s *ScopeAuditQSet) QueryOptions() ([]repository.QueryOption, error) {
	return s.queryOptions(s, []string{"object_name", "actor_name", "job_name"})
}

// TeamAuditQSet omits the team context filter because the team route fixes the context team.
type TeamAuditQSet struct {
	auditActorQSet
	ContextScope      int64 `form:"context_scope" binding:"min=0"`
	ContextInfra      int64 `form:"context_infra" binding:"min=0"`
	ContextDataSource int64 `form:"context_datasource" binding:"min=0"`
}

func (s *TeamAuditQSet) QueryOptions() ([]repository.QueryOption, error) {
	return s.queryOptions(s, []string{"object_name", "context_name", "actor_name", "job_name"})
}

// UserAuditQSet omits the actor filter because the user route fixes the actor.
type UserAuditQSet struct {
	auditCommonQSet
	ContextScope      int64 `form:"context_scope" binding:"min=0"`
	ContextInfra      int64 `form:"context_infra" binding:"min=0"`
	ContextTeam       int64 `form:"context_team" binding:"min=0"`
	ContextDataSource int64 `form:"context_datasource" binding:"min=0"`
}

func (s *UserAuditQSet) QueryOptions() ([]repository.QueryOption, error) {
	return s.queryOptions(s, []string{"object_name", "context_name", "actor_name", "job_name"})
}

func (s *ApiTokenQSet) QueryOptions() ([]repository.QueryOption, error) {
	s.searchFields = []string{"name"}
	opts, err := parseAndExtract(s, nil)
	if err != nil {
		return nil, err
	}
	if s.Mine {
		opts = append(opts, repository.WithEqFilter("user_id", s.caller.ID))
	}
	return opts, nil
}

type UserQSet struct {
	baseQSet
	Sort           string `form:"sort" binding:"omitempty,oneof=username -username email -email created_at -created_at updated_at -updated_at id -id"`
	Username       string `form:"username"`
	Email          string `form:"email"`
	IsSuperuser    *bool  `form:"is_superuser"`
	IdentitySource string `form:"identity_source" binding:"omitempty,oneof=local ldap"`
}

func (s *UserQSet) QueryOptions() ([]repository.QueryOption, error) {
	s.searchFields = []string{"username", "email"}
	return parseAndExtract(s, nil)
}

type TeamQSet struct {
	baseQSet
	Sort           string `form:"sort" binding:"omitempty,oneof=short_name -short_name full_name -full_name created_at -created_at updated_at -updated_at id -id"`
	ShortName      string `form:"short_name"`
	IdentitySource string `form:"identity_source" binding:"omitempty,oneof=local ldap"`
}

func (s *TeamQSet) QueryOptions() ([]repository.QueryOption, error) {
	s.searchFields = []string{"short_name", "full_name"}
	return parseAndExtract(s, nil)
}

type InfraQSet struct {
	baseQSet
	Sort string `form:"sort" binding:"omitempty,oneof=name -name created_at -created_at updated_at -updated_at team_id -team_id type -type executable -executable id -id"`
	Name string `form:"name"`
	Type string `form:"type"`
	Mine bool   `form:"mine" field:"-"`
}

func (s *InfraQSet) QueryOptions() ([]repository.QueryOption, error) {
	s.searchFields = []string{"name"}
	opts, err := parseAndExtract(s, nil)
	if err != nil {
		return nil, err
	}
	if s.Mine {
		opts = append(opts, repository.WithTeamAccess(s.caller.ID))
	}
	return opts, nil
}

type InfraScopeQSet struct {
	baseQSet
	Sort    string `form:"sort" binding:"omitempty,oneof=name -name created_at -created_at updated_at -updated_at infra_id -infra_id id -id"`
	InfraID int64  `form:"infra" field:"infra_id"`
	Name    string `form:"name"`
	Mine    bool   `form:"mine" field:"-"`
}

func (s *InfraScopeQSet) QueryOptions() ([]repository.QueryOption, error) {
	s.searchFields = []string{"name"}
	opts, err := parseAndExtract(s, nil)
	if err != nil {
		return nil, err
	}
	if s.Mine {
		opts = append(opts, repository.WithTeamAccess(s.caller.ID))
	}
	return opts, nil
}

type JobQSet struct {
	baseQSet
	Sort     string `form:"sort" binding:"omitempty,oneof=id -id workflow -workflow status -status started_at -started_at finished_at -finished_at created_at -created_at"`
	Workflow string `form:"workflow"`
	Status   string `form:"status"`
}

func (s *JobQSet) QueryOptions() ([]repository.QueryOption, error) {
	s.searchFields = []string{"workflow"}
	return parseAndExtract(s, nil)
}

type DataSourceQSet struct {
	baseQSet
	Sort   string `form:"sort" binding:"omitempty,oneof=name -name created_at -created_at updated_at -updated_at type -type id -id"`
	Name   string `form:"name"`
	Type   string `form:"type"`
	TeamID int64  `form:"team" field:"team_id"`
	Mine   bool   `form:"mine" field:"-"`
}

func (s *DataSourceQSet) QueryOptions() ([]repository.QueryOption, error) {
	s.searchFields = []string{"name"}
	opts, err := parseAndExtract(s, nil)
	if err != nil {
		return nil, err
	}
	if s.Mine {
		opts = append(opts, repository.WithTeamAccess(s.caller.ID))
	}
	return opts, nil
}

type DataFileQSet struct {
	baseQSet
	Sort string `form:"sort" binding:"omitempty,oneof=path -path created_at -created_at updated_at -updated_at id -id"`
	Path string `form:"path"`
}

func (s *DataFileQSet) QueryOptions() ([]repository.QueryOption, error) {
	s.searchFields = []string{"path"}
	return parseAndExtract(s, nil)
}

type ProviderTypeQSet struct {
	baseQSet
	ID   int64  `form:"id" binding:"omitempty,min=1"`
	Sort string `form:"sort" binding:"omitempty,oneof=name -name created_at -created_at updated_at -updated_at id -id link -link"`
	Name string `form:"name"`
}

func (s *ProviderTypeQSet) QueryOptions() ([]repository.QueryOption, error) {
	s.searchFields = []string{"name"}
	return parseAndExtract(s, nil)
}

type ProviderQSet struct {
	baseQSet
	ID           int64  `form:"id" binding:"omitempty,min=1"`
	Sort         string `form:"sort" binding:"omitempty,oneof=name -name created_at -created_at updated_at -updated_at provider_type -provider_type id -id"`
	ProviderType int64  `form:"provider_type" field:"provider_type_id"`
	Name         string `form:"name"`
}

func (s *ProviderQSet) QueryOptions() ([]repository.QueryOption, error) {
	s.searchFields = []string{"name"}
	return parseAndExtract(s, func() error {
		if strings.HasSuffix(s.Sort, "provider_type") {
			s.Sort += "_id"
		}
		return nil
	})
}

type BlockTemplateQSet struct {
	baseQSet
	ID   int64  `form:"id" binding:"omitempty,min=1"`
	Sort string `form:"sort" binding:"omitempty,oneof=name -name created_at -created_at updated_at -updated_at id -id"`
	Name string `form:"name"`
}

func (s *BlockTemplateQSet) QueryOptions() ([]repository.QueryOption, error) {
	s.searchFields = []string{"name"}
	return parseAndExtract(s, nil)
}

type BlockQSet struct {
	baseQSet
	ID              int64   `form:"id" binding:"omitempty,min=1"`
	Sort            string  `form:"sort" binding:"omitempty,oneof=name -name created_at -created_at updated_at -updated_at id -id"`
	ScopeID         int64   `form:"scope" field:"scope_id"`
	ScopeIn         []int64 `form:"scope__in" field:"scope_id" op:"in"`
	BlockTemplateID int64   `form:"block_template" field:"block_template_id"`
	BlockTemplateIn []int64 `form:"block_template__in" field:"block_template_id" op:"in"`
	Name            string  `form:"name"`
	NameRegex       string  `form:"name__regex" field:"name" op:"regex"`
	Status          string  `form:"status" binding:"omitempty,oneof=new applied changed"`
	OwnerManaged    *bool   `form:"owner_managed"`
	values          map[string][]string
}

func (s *BlockQSet) fillValues() {
	values := map[string][]string{}
	for k, v := range s.rawValues {
		if valkey, ok := strings.CutPrefix(k, "values__"); ok {
			values[valkey] = v
		}
	}
	if len(values) > 0 {
		s.values = values
	}
}

func (s *BlockQSet) QueryOptions() ([]repository.QueryOption, error) {
	s.searchFields = []string{"name"}
	opts, err := parseAndExtract(s, nil)
	if err != nil {
		return nil, err
	}
	s.fillValues()
	if len(s.values) > 0 {
		opts = append(opts, repository.WithBlockValues(s.values))
	}
	return opts, nil
}

type SavedFilterQSet struct {
	baseQSet
}

func (s *SavedFilterQSet) QueryOptions() ([]repository.QueryOption, error) {
	return parseAndExtract(s, nil)
}
