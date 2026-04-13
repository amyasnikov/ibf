package rest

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

func TestExtractQueryOptions_paginationOnly(t *testing.T) {
	q := &teamQuery{}
	q.Page = 3
	q.Size = 25

	got, err := extractQueryOptions(q)
	if err != nil {
		t.Fatalf("extractQueryOptions: %v", err)
	}
	spec := specFromOpts(t, got...)
	if spec.Page != 3 || spec.PageSize != 25 {
		t.Fatalf("page/size: got %+v", spec)
	}
	if len(spec.OrderBy) != 0 || len(spec.Filters) != 0 {
		t.Fatalf("expected no sort/filters, got order=%v filters=%v", spec.OrderBy, spec.Filters)
	}
}

func TestExtractQueryOptions_sort(t *testing.T) {
	q := &teamQuery{}
	q.Page = 1
	q.Size = 10
	q.Sort = "-short_name"

	got, err := extractQueryOptions(q)
	if err != nil {
		t.Fatalf("extractQueryOptions: %v", err)
	}
	spec := specFromOpts(t, got...)
	if len(spec.OrderBy) != 1 || spec.OrderBy[0] != "-short_name" {
		t.Fatalf("OrderBy: got %#v", spec.OrderBy)
	}
}

func TestExtractQueryOptions_filtersEqLikeAndFieldTag(t *testing.T) {
	q := &providerQuery{}
	q.Page = 1
	q.Size = 50
	q.ProviderType = 9
	q.Name = "acme"

	got, err := extractQueryOptions(q)
	if err != nil {
		t.Fatalf("extractQueryOptions: %v", err)
	}
	spec := specFromOpts(t, got...)

	wantFilters := []repository.Filter{
		{Field: "provider_type_id", Op: repository.OpEq, Value: int64(9)},
		{Field: "name", Op: repository.OpLike, Value: "acme"},
	}
	if !reflect.DeepEqual(spec.Filters, wantFilters) {
		t.Fatalf("Filters\ngot  %#v\nwant %#v", spec.Filters, wantFilters)
	}
}

func TestExtractQueryOptions_skipsEmptyStringAndZeroInt(t *testing.T) {
	q := &infraQuery{}
	q.Page = 2
	q.Size = 5
	q.Sort = ""
	q.Name = "   "
	q.Type = ""

	got, err := extractQueryOptions(q)
	if err != nil {
		t.Fatalf("extractQueryOptions: %v", err)
	}
	spec := specFromOpts(t, got...)
	if len(spec.Filters) != 0 {
		t.Fatalf("expected no filters, got %#v", spec.Filters)
	}
}

func TestExtractQueryOptions_unknownFilterOp(t *testing.T) {
	q := &badOpQuery{}
	q.Page = 1
	q.Size = 10
	q.Val = "x"

	_, err := extractQueryOptions(q)
	if err == nil {
		t.Fatal("expected error for unknown op")
	}
	if !strings.Contains(err.Error(), "unknown filter op") {
		t.Fatalf("unexpected err: %v", err)
	}
}

func TestExtractQueryOptions_cleanError(t *testing.T) {
	q := &cleanFailQuery{}

	_, err := extractQueryOptions(q)
	if err == nil {
		t.Fatal("expected Clean error")
	}
	if !errors.Is(err, errCleanFail) {
		t.Fatalf("got %v want %v", err, errCleanFail)
	}
}

func TestExtractQueryOptions_providerCleanRewritesSort(t *testing.T) {
	q := &providerQuery{}
	q.Page = 1
	q.Size = 10
	q.Sort = "-provider_type"

	got, err := extractQueryOptions(q)
	if err != nil {
		t.Fatalf("extractQueryOptions: %v", err)
	}
	spec := specFromOpts(t, got...)
	if len(spec.OrderBy) != 1 || spec.OrderBy[0] != "-provider_type_id" {
		t.Fatalf("OrderBy: got %#v", spec.OrderBy)
	}
}

func TestExtractQueryOptions_boolField(t *testing.T) {
	q := &userQuery{}
	q.Page = 1
	q.Size = 10
	v := false
	q.IsSuperuser = &v

	got, err := extractQueryOptions(q)
	if err != nil {
		t.Fatalf("extractQueryOptions: %v", err)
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

func TestExtractQueryOptions_omittedBoolFieldNoFilter(t *testing.T) {
	q := &userQuery{}
	q.Page = 1
	q.Size = 10

	got, err := extractQueryOptions(q)
	if err != nil {
		t.Fatalf("extractQueryOptions: %v", err)
	}
	spec := specFromOpts(t, got...)
	if len(spec.Filters) != 0 {
		t.Fatalf("expected no filters when is_superuser omitted, got %#v", spec.Filters)
	}
}

func TestExtractQueryOptions_explicitOps(t *testing.T) {
	q := &opVariantsQuery{}
	q.Page = 1
	q.Size = 10
	q.GT = 100
	q.LT = 200
	q.Like = "%x%"

	got, err := extractQueryOptions(q)
	if err != nil {
		t.Fatalf("extractQueryOptions: %v", err)
	}
	spec := specFromOpts(t, got...)

	if len(spec.Filters) != 3 {
		t.Fatalf("want 3 filters, got %#v", spec.Filters)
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
	if g := byField["s_like"]; g.Op != repository.OpLike || g.Value != "%x%" {
		t.Fatalf("like: %#v", g)
	}
}

func TestExtractQueryOptions_sliceInOp(t *testing.T) {
	q := &inListQuery{}
	q.Page = 1
	q.Size = 10
	q.IDs = []int64{7, 8, 9}

	got, err := extractQueryOptions(q)
	if err != nil {
		t.Fatalf("extractQueryOptions: %v", err)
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

// --- test-only query types ---

var errCleanFail = errors.New("clean failed")

type cleanFailQuery struct {
	pageQuery
}

func (q *cleanFailQuery) Clean() error {
	return errCleanFail
}

type badOpQuery struct {
	pageQuery
	Val string `form:"val" op:"not-a-real-op"`
}

func (q *badOpQuery) Clean() error {
	return nil
}

// opVariantsQuery covers op tags gt, lt, like.
type opVariantsQuery struct {
	pageQuery
	GT   int64  `form:"n_gt"   op:"gt"`
	LT   int64  `form:"n_lt"   op:"lt"`
	Like string `form:"s_like" op:"like"`
}

func (q *opVariantsQuery) Clean() error {
	return nil
}

type inListQuery struct {
	pageQuery
	IDs []int64 `form:"ids" op:"in"`
}

func (q *inListQuery) Clean() error {
	return nil
}
