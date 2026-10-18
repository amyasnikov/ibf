package db

import (
	"fmt"
	"strings"

	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/bob/dialect/psql"
	"github.com/stephenafamo/bob/dialect/psql/dialect"
	"github.com/stephenafamo/bob/dialect/psql/sm"

	"github.com/amyasnikov/infrabuf/internal/ports/repository"
)

type pgSelectQuery = bob.BaseQuery[*dialect.SelectQuery]

// qualifyFieldName prepends mainTablePrefix to column names that are not already qualified.
// mainTablePrefix is a table alias without a dot (e.g. "i", "ds"). Empty prefix leaves fields unchanged.
func qualifyFieldName(mainTablePrefix, column string) string {
	column = strings.TrimSpace(column)
	if mainTablePrefix == "" || strings.Contains(column, ".") {
		return column
	}
	return mainTablePrefix + "." + column
}

// qualifyOrderField applies qualifyFieldName to the column part, preserving a leading "-" for DESC.
func qualifyOrderField(mainTablePrefix, field string) string {
	field = strings.TrimSpace(field)
	if field == "" {
		return field
	}
	desc := false
	if strings.HasPrefix(field, "-") {
		desc = true
		field = field[1:]
	}
	col := qualifyFieldName(mainTablePrefix, field)
	if desc {
		return "-" + col
	}
	return col
}

func applyFilters(q pgSelectQuery, filters []repository.Filter, mainTablePrefix string) {
	for _, f := range filters {
		f2 := f
		f2.Field = qualifyFieldName(mainTablePrefix, f.Field)
		q.Apply(sm.Where(buildFilterExpr(f2)))
	}
}

func applyFiltersAndSearch(q pgSelectQuery, spec repository.QuerySpec, mainTablePrefix string) {
	applyFilters(q, spec.Filters, mainTablePrefix)
	if spec.Search == nil {
		return
	}
	if expr, ok := buildSearchExpr(*spec.Search, mainTablePrefix); ok {
		q.Apply(sm.Where(expr))
	}
}

func buildFilterExpr(f repository.Filter) psql.Expression {
	col := psql.Quote(strings.Split(f.Field, ".")...)
	switch f.Op {
	case repository.OpEq:
		return col.EQ(psql.Arg(f.Value))
	case repository.OpIn:
		return psql.Raw("? = ANY(?)", col, f.Value)
	case repository.OpGt:
		return col.GT(psql.Arg(f.Value))
	case repository.OpGte:
		return col.GTE(psql.Arg(f.Value))
	case repository.OpLt:
		return col.LT(psql.Arg(f.Value))
	case repository.OpLte:
		return col.LTE(psql.Arg(f.Value))
	case repository.OpPrefix:
		return psql.Raw("starts_with(?, ?)", col, f.Value)
	case repository.OpRegex:
		return psql.Raw("? ~ ?", col, f.Value)
	default:
		panic(fmt.Sprintf("unsupported filter op: %s", f.Op))
	}
}

func buildSearchExpr(search repository.SearchQuery, mainTablePrefix string) (psql.Expression, bool) {
	exprs := make([]bob.Expression, 0, len(search.Fields))
	pattern := icontainsPattern(search.Value)
	for _, field := range search.Fields {
		field = qualifyFieldName(mainTablePrefix, field)
		if field == "" {
			continue
		}
		col := psql.Quote(strings.Split(field, ".")...)
		exprs = append(exprs, psql.Raw("? ILIKE ? ESCAPE '\\'", col, pattern))
	}
	if len(exprs) == 0 {
		return psql.Expression{}, false
	}
	return psql.Or(exprs...), true
}

func icontainsPattern(value string) string {
	var b strings.Builder
	b.Grow(len(value) + 2)
	b.WriteByte('%')
	for _, r := range value {
		switch r {
		case '%', '_', '\\':
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	b.WriteByte('%')
	return b.String()
}

func applyOrder(q pgSelectQuery, orderBy []string, defaultOrder, mainTablePrefix string) {
	fields := orderBy
	if len(fields) == 0 {
		fields = []string{defaultOrder}
	}
	for _, field := range fields {
		qf := qualifyOrderField(mainTablePrefix, field)
		if col, found := strings.CutPrefix(qf, "-"); found {
			q.Apply(sm.OrderBy(psql.Raw(col)).Desc())
		} else {
			q.Apply(sm.OrderBy(psql.Raw(qf)).Asc())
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
