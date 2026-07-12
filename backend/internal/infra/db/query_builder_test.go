package db

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/bob/dialect/psql"
	"github.com/stephenafamo/bob/dialect/psql/sm"

	"github.com/amyasnikov/iacinator/internal/ports/repository"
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
