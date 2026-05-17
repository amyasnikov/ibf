package db

import (
	"context"

	mapset "github.com/deckarep/golang-set/v2"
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
	query string,
	ids mapset.Set[int64],
) (mapset.Set[int64], error) {
	existing := mapset.NewSet[int64]()
	if ids == nil || ids.Cardinality() == 0 {
		return existing, nil
	}

	rows, err := db.getExec().Query(ctx, query, ids.ToSlice())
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
