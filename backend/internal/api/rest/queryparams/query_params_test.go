package queryparams

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/amyasnikov/iacinator/internal/ports/repository"
)

func specFromOpts(t *testing.T, opts ...repository.QueryOption) repository.QuerySpec {
	t.Helper()
	return repository.NewQuerySpec(opts...)
}

func assertSearch(t *testing.T, got *repository.SearchQuery, fields []string, value string) {
	t.Helper()
	if got == nil {
		t.Fatal("expected search, got nil")
	}
	if !reflect.DeepEqual(got.Fields, fields) || got.Value != value {
		t.Fatalf("search\ngot  %#v\nwant fields=%#v value=%q", got, fields, value)
	}
}

func TestExtractOptions_paginationOnly(t *testing.T) {
	q := &TeamQuery{}
	q.Page = 3
	q.Size = 25

	got, err := ExtractOptions(q)
	if err != nil {
		t.Fatalf("ExtractOptions: %v", err)
	}
	spec := specFromOpts(t, got...)
	if spec.Page != 3 || spec.PageSize != 25 {
		t.Fatalf("page/size: got %+v", spec)
	}
	if len(spec.OrderBy) != 0 || len(spec.Filters) != 0 {
		t.Fatalf("expected no sort/filters, got order=%v filters=%v", spec.OrderBy, spec.Filters)
	}
}

func TestExtractOptions_sort(t *testing.T) {
	q := &TeamQuery{}
	q.Page = 1
	q.Size = 10
	q.Sort = "-short_name"

	got, err := ExtractOptions(q)
	if err != nil {
		t.Fatalf("ExtractOptions: %v", err)
	}
	spec := specFromOpts(t, got...)
	if len(spec.OrderBy) != 1 || spec.OrderBy[0] != "-short_name" {
		t.Fatalf("OrderBy: got %#v", spec.OrderBy)
	}
}

func TestExtractOptions_search(t *testing.T) {
	q := &UserQuery{}
	q.Page = 1
	q.Size = 10
	q.Search = "amy"

	got, err := ExtractOptions(q)
	if err != nil {
		t.Fatalf("ExtractOptions: %v", err)
	}
	spec := specFromOpts(t, got...)
	assertSearch(t, spec.Search, []string{"username", "email"}, "amy")
	if len(spec.Filters) != 0 {
		t.Fatalf("expected no filters, got %#v", spec.Filters)
	}
}

func TestExtractOptions_filtersEqAndFieldTag(t *testing.T) {
	q := &ProviderQuery{}
	q.Page = 1
	q.Size = 50
	q.ProviderType = 9
	q.Name = "acme"

	got, err := ExtractOptions(q)
	if err != nil {
		t.Fatalf("ExtractOptions: %v", err)
	}
	spec := specFromOpts(t, got...)

	wantFilters := []repository.Filter{
		{Field: "provider_type_id", Op: repository.OpEq, Value: int64(9)},
		{Field: "name", Op: repository.OpEq, Value: "acme"},
	}
	if !reflect.DeepEqual(spec.Filters, wantFilters) {
		t.Fatalf("Filters\ngot  %#v\nwant %#v", spec.Filters, wantFilters)
	}
}

func TestExtractOptions_skipsEmptyStringAndZeroInt(t *testing.T) {
	q := &InfraQuery{}
	q.Page = 2
	q.Size = 5
	q.Sort = ""
	q.Name = "   "
	q.Type = ""

	got, err := ExtractOptions(q)
	if err != nil {
		t.Fatalf("ExtractOptions: %v", err)
	}
	spec := specFromOpts(t, got...)
	if len(spec.Filters) != 0 {
		t.Fatalf("expected no filters, got %#v", spec.Filters)
	}
}

func TestExtractOptions_unknownFilterOp(t *testing.T) {
	q := &badOpQuery{}
	q.Page = 1
	q.Size = 10
	q.Val = "x"

	_, err := ExtractOptions(q)
	if err == nil {
		t.Fatal("expected error for unknown op")
	}
	if !strings.Contains(err.Error(), "unknown filter op") {
		t.Fatalf("unexpected err: %v", err)
	}
}

func TestExtractOptions_cleanError(t *testing.T) {
	q := &cleanFailQuery{}

	_, err := ExtractOptions(q)
	if err == nil {
		t.Fatal("expected Clean error")
	}
	if !errors.Is(err, errCleanFail) {
		t.Fatalf("got %v want %v", err, errCleanFail)
	}
}

func TestExtractOptions_providerCleanRewritesSort(t *testing.T) {
	q := &ProviderQuery{}
	q.Page = 1
	q.Size = 10
	q.Sort = "-provider_type"

	got, err := ExtractOptions(q)
	if err != nil {
		t.Fatalf("ExtractOptions: %v", err)
	}
	spec := specFromOpts(t, got...)
	if len(spec.OrderBy) != 1 || spec.OrderBy[0] != "-provider_type_id" {
		t.Fatalf("OrderBy: got %#v", spec.OrderBy)
	}
}

func TestExtractOptions_blockQuerySortAndSearch(t *testing.T) {
	q := &BlockQuery{}
	q.Page = 1
	q.Size = 10
	q.Sort = "-updated_at"
	q.Search = "network"
	q.BlockTemplateID = 42

	got, err := ExtractOptions(q)
	if err != nil {
		t.Fatalf("ExtractOptions: %v", err)
	}
	spec := specFromOpts(t, got...)
	if len(spec.OrderBy) != 1 || spec.OrderBy[0] != "-updated_at" {
		t.Fatalf("OrderBy: got %#v", spec.OrderBy)
	}
	assertSearch(t, spec.Search, []string{"name"}, "network")
	wantFilters := []repository.Filter{
		{Field: "block_template_id", Op: repository.OpEq, Value: int64(42)},
	}
	if !reflect.DeepEqual(spec.Filters, wantFilters) {
		t.Fatalf("Filters\ngot  %#v\nwant %#v", spec.Filters, wantFilters)
	}
}

func TestExtractOptions_blockFilters(t *testing.T) {
	requiresValidation := false
	q := &BlockQuery{
		BlockTemplateIn:    []int64{7, 8},
		NameRegex:          `^network_[0-9]+$`,
		Status:             "applied",
		RequiresValidation: &requiresValidation,
	}
	q.Page = 1
	q.Size = 10

	got, err := ExtractOptions(q)
	if err != nil {
		t.Fatalf("ExtractOptions: %v", err)
	}
	spec := specFromOpts(t, got...)
	wantFilters := []repository.Filter{
		{Field: "block_template_id", Op: repository.OpIn, Value: []int64{7, 8}},
		{Field: "name", Op: repository.OpRegex, Value: `^network_[0-9]+$`},
		{Field: "status", Op: repository.OpEq, Value: "applied"},
		{Field: "requires_validation", Op: repository.OpEq, Value: false},
	}
	if !reflect.DeepEqual(spec.Filters, wantFilters) {
		t.Fatalf("Filters\ngot  %#v\nwant %#v", spec.Filters, wantFilters)
	}
}

func TestExtractOptions_boolField(t *testing.T) {
	q := &UserQuery{}
	q.Page = 1
	q.Size = 10
	v := false
	q.IsSuperuser = &v

	got, err := ExtractOptions(q)
	if err != nil {
		t.Fatalf("ExtractOptions: %v", err)
	}
	spec := specFromOpts(t, got...)
	if len(spec.Filters) != 1 {
		t.Fatalf("expected one bool filter, got %#v", spec.Filters)
	}
	f := spec.Filters[0]
	if f.Field != "is_superuser" || f.Op != repository.OpEq || f.Value != false {
		t.Fatalf("filter: got %#v", f)
	}
}

func TestExtractOptions_omittedBoolFieldNoFilter(t *testing.T) {
	q := &UserQuery{}
	q.Page = 1
	q.Size = 10

	got, err := ExtractOptions(q)
	if err != nil {
		t.Fatalf("ExtractOptions: %v", err)
	}
	spec := specFromOpts(t, got...)
	if len(spec.Filters) != 0 {
		t.Fatalf("expected no filters when is_superuser omitted, got %#v", spec.Filters)
	}
}

func TestExtractOptions_explicitOps(t *testing.T) {
	q := &opVariantsQuery{}
	q.Page = 1
	q.Size = 10
	q.GT = 100
	q.LT = 200

	got, err := ExtractOptions(q)
	if err != nil {
		t.Fatalf("ExtractOptions: %v", err)
	}
	spec := specFromOpts(t, got...)

	if len(spec.Filters) != 2 {
		t.Fatalf("want 2 filters, got %#v", spec.Filters)
	}
	byField := map[string]repository.Filter{}
	for _, f := range spec.Filters {
		byField[f.Field] = f
	}
	if g := byField["n_gt"]; g.Op != repository.OpGt || g.Value != int64(100) {
		t.Fatalf("gt: %#v", g)
	}
	if g := byField["n_lt"]; g.Op != repository.OpLt || g.Value != int64(200) {
		t.Fatalf("lt: %#v", g)
	}
}

func TestExtractOptions_sliceInOp(t *testing.T) {
	q := &inListQuery{}
	q.Page = 1
	q.Size = 10
	q.IDs = []int64{7, 8, 9}

	got, err := ExtractOptions(q)
	if err != nil {
		t.Fatalf("ExtractOptions: %v", err)
	}
	spec := specFromOpts(t, got...)
	if len(spec.Filters) != 1 {
		t.Fatalf("filters: %#v", spec.Filters)
	}
	f := spec.Filters[0]
	if f.Field != "ids" || f.Op != repository.OpIn {
		t.Fatalf("filter: %#v", f)
	}
	sl, ok := f.Value.([]int64)
	if !ok || !reflect.DeepEqual(sl, []int64{7, 8, 9}) {
		t.Fatalf("value: %#v", f.Value)
	}
}

func TestOptionsFromMap_defaultsAndFilters(t *testing.T) {
	got, err := OptionsFromMap(&InfraQuery{}, map[string]any{
		"name": "prod",
		"type": "opentofu",
	})
	if err != nil {
		t.Fatalf("OptionsFromMap: %v", err)
	}
	spec := specFromOpts(t, got...)
	if spec.Page != 1 || spec.PageSize != 50 {
		t.Fatalf("page/size: got %+v", spec)
	}
	wantFilters := []repository.Filter{
		{Field: "name", Op: repository.OpEq, Value: "prod"},
		{Field: "type", Op: repository.OpEq, Value: "opentofu"},
	}
	if !reflect.DeepEqual(spec.Filters, wantFilters) {
		t.Fatalf("Filters\ngot  %#v\nwant %#v", spec.Filters, wantFilters)
	}
}

func TestOptionsFromMap_search(t *testing.T) {
	got, err := OptionsFromMap(&InfraQuery{}, map[string]any{
		"q":    "prod",
		"type": "opentofu",
	})
	if err != nil {
		t.Fatalf("OptionsFromMap: %v", err)
	}
	spec := specFromOpts(t, got...)
	assertSearch(t, spec.Search, []string{"name"}, "prod")
	wantFilters := []repository.Filter{
		{Field: "type", Op: repository.OpEq, Value: "opentofu"},
	}
	if !reflect.DeepEqual(spec.Filters, wantFilters) {
		t.Fatalf("Filters\ngot  %#v\nwant %#v", spec.Filters, wantFilters)
	}
}

func TestOptionsFromMap_blockValues(t *testing.T) {
	got, err := OptionsFromMap(&BlockQuery{}, map[string]any{
		"values__region": []any{"eu-central-1", "us-east-1"},
		"values__tier":   "backend",
	})
	if err != nil {
		t.Fatalf("OptionsFromMap: %v", err)
	}
	spec := specFromOpts(t, got...)
	want := map[string][]string{
		"region": {"eu-central-1", "us-east-1"},
		"tier":   {"backend"},
	}
	if !reflect.DeepEqual(spec.ComplexFilters.BlockValues.Values, want) {
		t.Fatalf("block values\ngot  %#v\nwant %#v", spec.ComplexFilters.BlockValues.Values, want)
	}
}

func TestOptionsFromMap_numericAndBoolValues(t *testing.T) {
	got, err := OptionsFromMap(&UserQuery{}, map[string]any{
		"page":         "2",
		"size":         float64(25),
		"is_superuser": false,
	})
	if err != nil {
		t.Fatalf("OptionsFromMap: %v", err)
	}
	spec := specFromOpts(t, got...)
	if spec.Page != 2 || spec.PageSize != 25 {
		t.Fatalf("page/size: got %+v", spec)
	}
	if len(spec.Filters) != 1 || spec.Filters[0].Value != false {
		t.Fatalf("filters: %#v", spec.Filters)
	}
}

func TestOptionsFromMap_validatesBindingTags(t *testing.T) {
	_, err := OptionsFromMap(&InfraQuery{}, map[string]any{
		"sort": "drop table",
	})
	if err == nil {
		t.Fatal("expected validation error")
	}
}

func TestOptionsFromMap_validatesPageMinimum(t *testing.T) {
	_, err := OptionsFromMap(&InfraQuery{}, map[string]any{
		"page": 0,
	})
	if err == nil {
		t.Fatal("expected validation error")
	}
}

func TestOptionsFromMap_providerSortRewritesAfterValidation(t *testing.T) {
	got, err := OptionsFromMap(&ProviderQuery{}, map[string]any{
		"sort": "-provider_type",
	})
	if err != nil {
		t.Fatalf("OptionsFromMap: %v", err)
	}
	spec := specFromOpts(t, got...)
	if len(spec.OrderBy) != 1 || spec.OrderBy[0] != "-provider_type_id" {
		t.Fatalf("OrderBy: got %#v", spec.OrderBy)
	}
}

func TestOptionsFromMap_ignoresUnknownParams(t *testing.T) {
	got, err := OptionsFromMap(&TeamQuery{}, map[string]any{
		"not_a_filter": "ignored",
	})
	if err != nil {
		t.Fatalf("OptionsFromMap: %v", err)
	}
	spec := specFromOpts(t, got...)
	if len(spec.Filters) != 0 {
		t.Fatalf("expected no filters, got %#v", spec.Filters)
	}
}

// --- test-only query types ---

var errCleanFail = errors.New("clean failed")

type cleanFailQuery struct {
	baseQuery
}

func (q *cleanFailQuery) Clean() error {
	return errCleanFail
}

func (q *cleanFailQuery) GetSearchFields() []string {
	return nil
}

type badOpQuery struct {
	baseQuery
	Val string `form:"val" op:"not-a-real-op"`
}

func (q *badOpQuery) Clean() error {
	return nil
}

func (q *badOpQuery) GetSearchFields() []string {
	return nil
}

type opVariantsQuery struct {
	baseQuery
	GT int64 `form:"n_gt" op:"gt"`
	LT int64 `form:"n_lt" op:"lt"`
}

func (q *opVariantsQuery) Clean() error {
	return nil
}

func (q *opVariantsQuery) GetSearchFields() []string {
	return nil
}

type inListQuery struct {
	baseQuery
	IDs []int64 `form:"ids" op:"in"`
}

func (q *inListQuery) Clean() error {
	return nil
}

func (q *inListQuery) GetSearchFields() []string {
	return nil
}
