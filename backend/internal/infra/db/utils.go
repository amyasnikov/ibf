package db

import (
	"context"

	mapset "github.com/deckarep/golang-set/v2"
	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/bob/dialect/psql"
	"github.com/stephenafamo/bob/dialect/psql/sm"

	"github.com/amyasnikov/iacinator/internal/ports/repository"
)

type scannable interface {
	Scan(dest ...any) error
}

func getPageOffset(page, pageSize int) int {
	if page < 1 {
		page = 1
	}
	return (page - 1) * pageSize
}

func existingIDs(
	ctx context.Context,
	db *connProxy,
	table string,
	alias string,
	ids mapset.Set[int64],
	opts ...repository.QueryOption,
) (mapset.Set[int64], error) {
	existing := mapset.NewSet[int64]()
	if ids == nil || ids.Cardinality() == 0 {
		return existing, nil
	}

	spec := repository.NewQuerySpec(opts...)
	q := psql.Select(
		sm.Columns(psql.Quote(alias, "id")),
		sm.From(table+" AS "+alias),
		sm.Where(psql.Raw("? = ANY(?::bigint[])", psql.Quote(alias, "id"), ids.ToSlice())),
	)
	applyFilters(q, spec.Filters, alias)
	query, args, err := bob.Build(ctx, q)
	if err != nil {
		return existing, err
	}

	rows, err := db.getExec().Query(ctx, query, args...)
	if err != nil {
		return existing, err
	}
	defer rows.Close()

	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return existing, err
		}
		existing.Add(id)
	}
	if err := rows.Err(); err != nil {
		return existing, err
	}
	return existing, nil
}
