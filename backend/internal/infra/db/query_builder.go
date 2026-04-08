package db

import (
	"fmt"
	"strings"

	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/bob/dialect/psql"
	"github.com/stephenafamo/bob/dialect/psql/dialect"
	"github.com/stephenafamo/bob/dialect/psql/sm"

	"github.com/amyasnikov/iacinator/internal/ports/repository"
)

type pgSelectQuery = bob.BaseQuery[*dialect.SelectQuery]

func applyFilters(q pgSelectQuery, filters []repository.Filter) {
	for _, f := range filters {
		q.Apply(sm.Where(buildFilterExpr(f)))
	}
}

func buildFilterExpr(f repository.Filter) psql.Expression {
	col := psql.Quote(strings.Split(f.Field, ".")...)
	switch f.Op {
	case repository.OpEq:
		return col.EQ(psql.Arg(f.Value))
	case repository.OpIn:
		return col.In(psql.Arg(f.Value))
	case repository.OpLike:
		return col.OP("LIKE", psql.Arg(f.Value))
	case repository.OpGt:
		return col.GT(psql.Arg(f.Value))
	case repository.OpLt:
		return col.LT(psql.Arg(f.Value))
	default:
		panic(fmt.Sprintf("unsupported filter op: %s", f.Op))
	}
}

func applyOrder(q pgSelectQuery, orderBy []string, defaultOrder string) {
	fields := orderBy
	if len(fields) == 0 {
		fields = []string{defaultOrder}
	}
	for _, field := range fields {
		if col, found := strings.CutPrefix(field, "-"); found {
			q.Apply(sm.OrderBy(psql.Raw(col)).Desc())
		} else {
			q.Apply(sm.OrderBy(psql.Raw(field)).Asc())
		}
	}
}

func applyPagination(q pgSelectQuery, page, pageSize int) {
	if pageSize > 0 {
		q.Apply(sm.Limit(psql.Arg(pageSize)))
		if offset := getPageOffset(page, pageSize); offset > 0 {
			q.Apply(sm.Offset(psql.Arg(offset)))
		}
	}
}
