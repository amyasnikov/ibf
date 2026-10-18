package db

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/bob/dialect/psql"
	"github.com/stephenafamo/bob/dialect/psql/sm"

	"github.com/amyasnikov/infrabuf/internal/ports/repository"
)

func TestApplyFiltersAndSearchBuildsEscapedIContainsSearch(t *testing.T) {
	spec := repository.NewQuerySpec(
		repository.WithEqFilter("infra_id", int64(7)),
		repository.WithSearch([]string{"name", "pt.name"}, `100%_\done`),
	)
	q := psql.Select(
		sm.Columns(psql.Raw("*")),
		sm.From("providers AS p"),
	)

	applyFiltersAndSearch(q, spec, "p")

	sql, args, err := bob.Build(context.Background(), q)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	wantSQL := `("p"."infra_id" = $1) AND ("p"."name" ILIKE $2 ESCAPE '\' OR "pt"."name" ILIKE $3 ESCAPE '\')`
	if !strings.Contains(sql, wantSQL) {
		t.Fatalf("SQL\ngot  %s\nwant substring %s", sql, wantSQL)
	}

	wantArgs := []any{int64(7), `%100\%\_\\done%`, `%100\%\_\\done%`}
	if !reflect.DeepEqual(args, wantArgs) {
		t.Fatalf("args\ngot  %#v\nwant %#v", args, wantArgs)
	}
}

func TestApplyFiltersBuildsLiteralPrefix(t *testing.T) {
	prefix := `modules/%_\`
	spec := repository.NewQuerySpec(
		repository.WithDataSourceID(7),
		repository.WithFilePrefix(prefix),
	)
	q := psql.Select(
		sm.Columns(psql.Raw("*")),
		sm.From("data_files AS f"),
	)

	applyFiltersAndSearch(q, spec, "f")

	sql, args, err := bob.Build(context.Background(), q)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	wantSQL := `starts_with("f"."path", $2)`
	if !strings.Contains(sql, wantSQL) {
		t.Fatalf("SQL\ngot  %s\nwant substring %s", sql, wantSQL)
	}

	wantArgs := []any{int64(7), prefix}
	if !reflect.DeepEqual(args, wantArgs) {
		t.Fatalf("args\ngot  %#v\nwant %#v", args, wantArgs)
	}
}

func TestApplyFiltersBuildsComparisons(t *testing.T) {
	spec := repository.NewQuerySpec(
		repository.WithFilter("created_at", repository.OpGt, 1),
		repository.WithFilter("created_at", repository.OpGte, 2),
		repository.WithFilter("created_at", repository.OpLt, 3),
		repository.WithFilter("created_at", repository.OpLte, 4),
	)
	q := psql.Select(
		sm.Columns(psql.Raw("*")),
		sm.From("audit_entries AS a"),
	)

	applyFiltersAndSearch(q, spec, "a")

	sql, args, err := bob.Build(context.Background(), q)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	wantSQL := `("a"."created_at" > $1) AND ("a"."created_at" >= $2) AND ("a"."created_at" < $3) AND ("a"."created_at" <= $4)`
	if !strings.Contains(sql, wantSQL) {
		t.Fatalf("SQL\ngot  %s\nwant substring %s", sql, wantSQL)
	}

	wantArgs := []any{1, 2, 3, 4}
	if !reflect.DeepEqual(args, wantArgs) {
		t.Fatalf("args\ngot  %#v\nwant %#v", args, wantArgs)
	}
}

func TestApplyFiltersBuildsInAndRegex(t *testing.T) {
	spec := repository.NewQuerySpec(
		repository.WithFilter("block_template_id", repository.OpIn, []int64{7, 8}),
		repository.WithFilter("name", repository.OpRegex, `^network_[0-9]+$`),
	)
	q := psql.Select(
		sm.Columns(psql.Raw("*")),
		sm.From("blocks AS b"),
	)

	applyFiltersAndSearch(q, spec, "b")

	sql, args, err := bob.Build(context.Background(), q)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	wantSQL := `"b"."block_template_id" = ANY($1) AND "b"."name" ~ $2`
	if !strings.Contains(sql, wantSQL) {
		t.Fatalf("SQL\ngot  %s\nwant substring %s", sql, wantSQL)
	}

	wantArgs := []any{[]int64{7, 8}, `^network_[0-9]+$`}
	if !reflect.DeepEqual(args, wantArgs) {
		t.Fatalf("args\ngot  %#v\nwant %#v", args, wantArgs)
	}
}
