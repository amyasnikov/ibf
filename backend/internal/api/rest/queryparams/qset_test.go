package queryparams

import (
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/amyasnikov/ibf/internal/domain/meta"
	"github.com/amyasnikov/ibf/internal/domain/user"
	"github.com/amyasnikov/ibf/internal/ports/repository"
)

func querySpec(t *testing.T, qset repository.QueryOptionSet, values map[string]any) repository.QuerySpec {
	t.Helper()
	qset.Update(values)
	opts, err := qset.QueryOptions()
	if err != nil {
		t.Fatal(err)
	}
	return repository.NewQuerySpec(opts...)
}

func TestQSetContracts(t *testing.T) {
	tests := []struct {
		name   string
		qset   repository.QueryOptionSet
		values map[string]any
		search []string
		sort   string
		filter *repository.Filter
	}{
		{
			"users",
			&UserQSet{},
			map[string]any{"q": "amy", "sort": "-username", "email": "amy@example.com"},
			[]string{
				"username",
				"email",
			},
			"-username",
			&repository.Filter{Field: "email", Op: repository.OpEq, Value: "amy@example.com"},
		},
		{
			"teams",
			&TeamQSet{},
			map[string]any{"q": "ops", "sort": "-full_name", "short_name": "OPS"},
			[]string{
				"short_name",
				"full_name",
			},
			"-full_name",
			&repository.Filter{Field: "short_name", Op: repository.OpEq, Value: "OPS"},
		},
		{"infras", &InfraQSet{}, map[string]any{"q": "prod", "sort": "-type", "type": "terraform"},
			[]string{"name"}, "-type", &repository.Filter{Field: "type", Op: repository.OpEq, Value: "terraform"}},
		{"scopes", &InfraScopeQSet{}, map[string]any{"q": "prod", "sort": "-infra_id", "infra": 9},
			[]string{"name"}, "-infra_id", &repository.Filter{Field: "infra_id", Op: repository.OpEq, Value: int64(9)}},
		{
			"jobs",
			&JobQSet{},
			map[string]any{"q": "sync", "sort": "-created_at", "status": "pending"},
			[]string{
				"workflow",
			},
			"-created_at",
			&repository.Filter{Field: "status", Op: repository.OpEq, Value: "pending"},
		},
		{"data sources", &DataSourceQSet{}, map[string]any{"q": "git", "sort": "-type", "type": "git"},
			[]string{"name"}, "-type", &repository.Filter{Field: "type", Op: repository.OpEq, Value: "git"}},
		{"data files", &DataFileQSet{}, map[string]any{"q": "main", "sort": "-path", "path": "main.tf"},
			[]string{"path"}, "-path", &repository.Filter{Field: "path", Op: repository.OpEq, Value: "main.tf"}},
		{"provider types", &ProviderTypeQSet{}, map[string]any{"q": "aws", "sort": "-link", "name": "aws"},
			[]string{"name"}, "-link", &repository.Filter{Field: "name", Op: repository.OpEq, Value: "aws"}},
		{
			"providers",
			&ProviderQSet{},
			map[string]any{"q": "aws", "sort": "-provider_type", "provider_type": 9},
			[]string{
				"name",
			},
			"-provider_type_id",
			&repository.Filter{Field: "provider_type_id", Op: repository.OpEq, Value: int64(9)},
		},
		{"block templates", &BlockTemplateQSet{}, map[string]any{"q": "network", "sort": "-name", "name": "network"},
			[]string{"name"}, "-name", &repository.Filter{Field: "name", Op: repository.OpEq, Value: "network"}},
		{"saved filters", &SavedFilterQSet{}, map[string]any{"unknown": "ignored"}, nil, "", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spec := querySpec(t, tt.qset, tt.values)
			if spec.Page != 1 || spec.PageSize != 50 {
				t.Fatalf("pagination: got %d/%d, want 1/50", spec.Page, spec.PageSize)
			}
			if tt.filter == nil && len(spec.Filters) != 0 ||
				tt.filter != nil && !reflect.DeepEqual(spec.Filters, []repository.Filter{*tt.filter}) {
				t.Fatalf("filters: got %#v, want %#v", spec.Filters, tt.filter)
			}
			if tt.sort == "" && len(spec.OrderBy) != 0 ||
				tt.sort != "" && !slices.Equal(spec.OrderBy, []string{tt.sort}) {
				t.Fatalf("order: got %v, want %q", spec.OrderBy, tt.sort)
			}
			if len(tt.search) == 0 && spec.Search != nil ||
				len(tt.search) != 0 && (spec.Search == nil || !slices.Equal(spec.Search.Fields, tt.search)) {
				t.Fatalf("search: got %#v, want fields %v", spec.Search, tt.search)
			}
			if len(tt.search) != 0 && spec.Search.Value != tt.values["q"] {
				t.Fatalf("search value: got %q, want %q", spec.Search.Value, tt.values["q"])
			}
		})
	}
}

func TestRelationQSetIDFilters(t *testing.T) {
	for _, tt := range []struct {
		name string
		qset repository.QueryOptionSet
	}{
		{"provider types", &ProviderTypeQSet{}},
		{"providers", &ProviderQSet{}},
		{"block templates", &BlockTemplateQSet{}},
		{"blocks", &BlockQSet{}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			spec := querySpec(t, tt.qset, map[string]any{"id": 42})
			want := []repository.Filter{{Field: "id", Op: repository.OpEq, Value: int64(42)}}
			if !reflect.DeepEqual(spec.Filters, want) {
				t.Fatalf("filters: got %#v, want %#v", spec.Filters, want)
			}
		})
	}
}

func TestQSetPaginationAndFalseFilter(t *testing.T) {
	spec := querySpec(t, &UserQSet{}, map[string]any{"page": "2", "size": float64(25), "is_superuser": false})
	if spec.Page != 2 || spec.PageSize != 25 || !reflect.DeepEqual(spec.Filters, []repository.Filter{
		{Field: "is_superuser", Op: repository.OpEq, Value: false},
	}) {
		t.Fatalf("query spec: %#v", spec)
	}
}

func TestAuditQSetDetail(t *testing.T) {
	factories := []func() repository.QueryOptionSet{
		func() repository.QueryOptionSet { return &AuditQSet{} },
		func() repository.QueryOptionSet { return &ScopeAuditQSet{} },
		func() repository.QueryOptionSet { return &TeamAuditQSet{} },
	}
	for _, newQSet := range factories {
		for _, tt := range []struct {
			values map[string]any
			want   bool
		}{
			{values: nil},
			{values: map[string]any{"detail": false}},
			{values: map[string]any{"detail": true}, want: true},
		} {
			qset := newQSet()
			spec := querySpec(t, qset, tt.values)
			if spec.AuditDetails != tt.want {
				t.Fatalf("%T detail: got %t, want %t", qset, spec.AuditDetails, tt.want)
			}
			if len(spec.Filters) != 0 {
				t.Fatalf("%T detail must not add filters: got %#v", qset, spec.Filters)
			}
		}
	}
}

func TestAuditQSetContextFilters(t *testing.T) {
	spec := querySpec(t, &AuditQSet{}, map[string]any{
		"context_scope": 5, "context_infra": 6, "context_team": 7, "context_datasource": 9, "context": 8,
		"context_type": "infra",
	})
	want := []repository.Filter{
		{Field: "context_scope", Op: repository.OpEq, Value: int64(5)},
		{Field: "context_infra", Op: repository.OpEq, Value: int64(6)},
		{Field: "context_team", Op: repository.OpEq, Value: int64(7)},
		{Field: "context_datasource", Op: repository.OpEq, Value: int64(9)},
	}
	if !reflect.DeepEqual(spec.Filters, want) {
		t.Fatalf("filters: got %#v, want %#v", spec.Filters, want)
	}
}

func TestAuditQSetCreatedAtFilters(t *testing.T) {
	after, _ := time.Parse(time.RFC3339, "2026-01-01T00:00:00Z")
	before, _ := time.Parse(time.RFC3339, "2026-02-01T00:00:00Z")
	spec := querySpec(t, &AuditQSet{}, map[string]any{
		"created_after": "2026-01-01T00:00:00Z", "created_before": "2026-02-01T00:00:00Z",
	})
	want := []repository.Filter{
		{Field: "created_at", Op: repository.OpGte, Value: after},
		{Field: "created_at", Op: repository.OpLte, Value: before},
	}
	if !reflect.DeepEqual(spec.Filters, want) {
		t.Fatalf("filters: got %#v, want %#v", spec.Filters, want)
	}
	if empty := querySpec(t, &AuditQSet{}, map[string]any{"created_after": ""}); len(empty.Filters) != 0 {
		t.Fatalf("empty timestamp must not filter: got %#v", empty.Filters)
	}
}

func TestAuditQSetMultiValueFilters(t *testing.T) {
	spec := querySpec(t, &AuditQSet{}, map[string]any{
		"id": []any{7, 8, 9}, "job": []any{10, 11}, "action": []any{"create", "delete"}, "object_type": "block",
	})
	want := []repository.Filter{
		{Field: "id", Op: repository.OpIn, Value: []int64{7, 8, 9}},
		{Field: "object_type", Op: repository.OpIn, Value: []string{"block"}},
		{Field: "action", Op: repository.OpIn, Value: []string{"create", "delete"}},
		{Field: "job_id", Op: repository.OpIn, Value: []int64{10, 11}},
	}
	if !reflect.DeepEqual(spec.Filters, want) {
		t.Fatalf("filters: got %#v, want %#v", spec.Filters, want)
	}
}

func TestAuditQSetObjectFilter(t *testing.T) {
	for _, qset := range []repository.QueryOptionSet{&AuditQSet{}, &ScopeAuditQSet{}, &TeamAuditQSet{}} {
		spec := querySpec(t, qset, map[string]any{"object": []any{"data_source:10", "infra:20"}})
		want := []repository.AuditObject{
			{EntityType: meta.EntityTypeDataSource, ID: 10},
			{EntityType: meta.EntityTypeInfra, ID: 20},
		}
		if !reflect.DeepEqual(spec.ComplexFilters.AuditObjects, want) {
			t.Fatalf("objects: got %#v, want %#v", spec.ComplexFilters.AuditObjects, want)
		}
		if len(spec.Filters) != 0 {
			t.Fatalf("object must not add plain filters: got %#v", spec.Filters)
		}
	}
}

func TestUserAuditQSetOmitsActorFilter(t *testing.T) {
	spec := querySpec(t, &UserAuditQSet{}, map[string]any{
		"q": "prod", "sort": "-created_at", "context_scope": 5, "context_infra": 6, "context_team": 7,
		"context_datasource": 9, "actor": "invalid", "detail": true,
	})
	want := []repository.Filter{
		{Field: "context_scope", Op: repository.OpEq, Value: int64(5)},
		{Field: "context_infra", Op: repository.OpEq, Value: int64(6)},
		{Field: "context_team", Op: repository.OpEq, Value: int64(7)},
		{Field: "context_datasource", Op: repository.OpEq, Value: int64(9)},
	}
	if !reflect.DeepEqual(spec.Filters, want) {
		t.Fatalf("filters: got %#v, want %#v", spec.Filters, want)
	}
	if !slices.Equal(spec.OrderBy, []string{"-created_at"}) {
		t.Fatalf("order: got %v", spec.OrderBy)
	}
	wantSearch := []string{"object_name", "context_name", "actor_name", "job_name"}
	if spec.Search == nil || !slices.Equal(spec.Search.Fields, wantSearch) {
		t.Fatalf("search: %#v", spec.Search)
	}
	if !spec.AuditDetails {
		t.Fatal("audit details must be enabled")
	}
}

func TestScopeAuditQSetOmitsContextFilters(t *testing.T) {
	spec := querySpec(t, &ScopeAuditQSet{}, map[string]any{
		"q": "prod", "sort": "-created_at", "context_scope": 5, "context_infra": 6, "context_team": 7,
		"context_datasource": 9, "actor": 3,
	})
	want := []repository.Filter{{Field: "actor_id", Op: repository.OpIn, Value: []int64{3}}}
	if !reflect.DeepEqual(spec.Filters, want) {
		t.Fatalf("filters: got %#v, want %#v", spec.Filters, want)
	}
	if !slices.Equal(spec.OrderBy, []string{"-created_at"}) {
		t.Fatalf("order: got %v", spec.OrderBy)
	}
	if spec.Search == nil || !slices.Equal(spec.Search.Fields, []string{"object_name", "actor_name", "job_name"}) {
		t.Fatalf("search: %#v", spec.Search)
	}
}

func TestTeamAuditQSetOmitsTeamContextFilter(t *testing.T) {
	spec := querySpec(t, &TeamAuditQSet{}, map[string]any{
		"q": "prod", "sort": "-created_at", "context_scope": 5, "context_infra": 6, "context_team": 7,
		"context_datasource": 9, "actor": 3,
	})
	want := []repository.Filter{
		{Field: "actor_id", Op: repository.OpIn, Value: []int64{3}},
		{Field: "context_scope", Op: repository.OpEq, Value: int64(5)},
		{Field: "context_infra", Op: repository.OpEq, Value: int64(6)},
		{Field: "context_datasource", Op: repository.OpEq, Value: int64(9)},
	}
	if !reflect.DeepEqual(spec.Filters, want) {
		t.Fatalf("filters: got %#v, want %#v", spec.Filters, want)
	}
	if !slices.Equal(spec.OrderBy, []string{"-created_at"}) {
		t.Fatalf("order: got %v", spec.OrderBy)
	}
	wantSearch := []string{"object_name", "context_name", "actor_name", "job_name"}
	if spec.Search == nil || !slices.Equal(spec.Search.Fields, wantSearch) {
		t.Fatalf("search: %#v", spec.Search)
	}
}

func TestQSetMineUsesCaller(t *testing.T) {
	for _, tt := range []struct {
		name string
		qset interface {
			repository.QueryOptionSet
			SetCaller(user.User)
		}
	}{
		{"infras", &InfraQSet{}},
		{"scopes", &InfraScopeQSet{}},
		{"datasources", &DataSourceQSet{}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			tt.qset.SetCaller(user.User{ID: 42})
			spec := querySpec(t, tt.qset, map[string]any{"mine": true})
			if spec.ComplexFilters.TeamAccess == nil || spec.ComplexFilters.TeamAccess.UserID != 42 ||
				len(spec.Filters) != 0 {
				t.Fatalf("mine: %#v", spec)
			}
		})
	}
}

func TestDataSourceQSetTeamFilter(t *testing.T) {
	qset := &DataSourceQSet{}
	spec := querySpec(t, qset, map[string]any{"team": 15, "mine": false})
	if !reflect.DeepEqual(
		spec.Filters,
		[]repository.Filter{{Field: "team_id", Op: repository.OpEq, Value: int64(15)}},
	) {
		t.Fatalf("team filter: %#v", spec.Filters)
	}
	if spec.ComplexFilters.TeamAccess != nil {
		t.Fatalf("mine=false must not add TeamAccess: %#v", spec.ComplexFilters.TeamAccess)
	}
}

func TestBlockQSetComplexFilters(t *testing.T) {
	qset := &BlockQSet{}
	qset.UpdateRaw(map[string][]string{
		"q": {"network"}, "sort": {"-updated_at"}, "saved_filter": {"12"},
		"values__region": {"eu-central-1", "us-east-1"},
	})
	spec := querySpec(t, qset, map[string]any{
		"scope":              3,
		"scope__in":          []any{4, 5},
		"block_template__in": []any{7, 8},
		"name__regex":        `^network_[0-9]+$`,
		"status":             "applied",
		"values__tier":       "dev",
	})
	if qset.SavedFilterID() != 12 || !slices.Equal(spec.OrderBy, []string{"-updated_at"}) ||
		spec.Search == nil || spec.Search.Value != "network" {
		t.Fatalf("base query/filter ID: %#v, %d", spec, qset.SavedFilterID())
	}
	wantFilters := []repository.Filter{
		{Field: "scope_id", Op: repository.OpEq, Value: int64(3)},
		{Field: "scope_id", Op: repository.OpIn, Value: []int64{4, 5}},
		{Field: "block_template_id", Op: repository.OpIn, Value: []int64{7, 8}},
		{Field: "name", Op: repository.OpRegex, Value: `^network_[0-9]+$`},
		{Field: "status", Op: repository.OpEq, Value: "applied"},
	}
	if !reflect.DeepEqual(spec.Filters, wantFilters) {
		t.Fatalf("filters: got %#v, want %#v", spec.Filters, wantFilters)
	}
	wantValues := map[string][]string{"region": {"eu-central-1", "us-east-1"}, "tier": {"dev"}}
	if spec.ComplexFilters.BlockValues == nil ||
		!reflect.DeepEqual(spec.ComplexFilters.BlockValues.Values, wantValues) {
		t.Fatalf("block values: got %#v, want %#v", spec.ComplexFilters.BlockValues, wantValues)
	}
}

func TestQSetRejectsInvalidParams(t *testing.T) {
	for _, tt := range []struct {
		name   string
		qset   repository.QueryOptionSet
		values map[string]any
	}{
		{"page", &InfraQSet{}, map[string]any{"page": 0}},
		{"size", &TeamQSet{}, map[string]any{"size": 0}},
		{"sort", &ProviderQSet{}, map[string]any{"sort": "drop table"}},
		{"identity source", &UserQSet{}, map[string]any{"identity_source": "other"}},
		{"block status", &BlockQSet{}, map[string]any{"status": "invalid"}},
		{"number", &InfraScopeQSet{}, map[string]any{"infra": "bad"}},
		{"boolean", &UserQSet{}, map[string]any{"is_superuser": "bad"}},
		{"timestamp", &AuditQSet{}, map[string]any{"created_before": "yesterday"}},
		{"object without type", &AuditQSet{}, map[string]any{"object": "10"}},
		{"object type", &ScopeAuditQSet{}, map[string]any{"object": "team:10"}},
		{"object id", &TeamAuditQSet{}, map[string]any{"object": "infra:abc"}},
		{"object zero id", &AuditQSet{}, map[string]any{"object": "infra:0"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			tt.qset.Update(tt.values)
			if _, err := tt.qset.QueryOptions(); err == nil {
				t.Fatal("expected invalid query to fail")
			}
		})
	}
}

type badOpQSet struct {
	baseQSet
	Value string `form:"value" op:"not-a-real-op"`
}

func TestQSetPropagatesExtractionError(t *testing.T) {
	qset := &badOpQSet{}
	qset.Update(map[string]any{"value": "x"})
	_, err := parseAndExtract(qset, nil)
	if err == nil || !strings.Contains(err.Error(), "unknown filter op") {
		t.Fatalf("expected unknown filter op error, got %v", err)
	}
}
