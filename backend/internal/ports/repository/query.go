package repository

type FilterOp string

const (
	OpEq     FilterOp = "eq"
	OpIn     FilterOp = "in"
	OpGt     FilterOp = "gt"
	OpGte    FilterOp = "gte"
	OpLt     FilterOp = "lt"
	OpLte    FilterOp = "lte"
	OpPrefix FilterOp = "prefix"
	OpRegex  FilterOp = "regex"
)

type QueryOptionSet interface {
	Update(map[string]any)
	QueryOptions() ([]QueryOption, error)
	SavedFilterID() int64
}

type Filter struct {
	Field string
	Op    FilterOp
	Value any
}

type SearchQuery struct {
	Fields []string
	Value  string
}

type QuerySpec struct {
	Page           int
	PageSize       int
	Filters        []Filter
	ComplexFilters complexFilters
	Search         *SearchQuery
	OrderBy        []string
	AuditDetails   bool
}

type QueryOption func(*QuerySpec)

func NewQuerySpec(opts ...QueryOption) QuerySpec {
	spec := QuerySpec{}
	for _, opt := range opts {
		opt(&spec)
	}
	return spec
}

func WithPage(page int) QueryOption {
	return func(qs *QuerySpec) {
		if page < 1 {
			page = 1
		}
		qs.Page = page
	}
}

func WithPageSize(size int) QueryOption {
	return func(qs *QuerySpec) {
		qs.PageSize = size
	}
}

func WithOrder(fields ...string) QueryOption {
	return func(qs *QuerySpec) {
		qs.OrderBy = fields
	}
}

func WithEqFilter(field string, value any) QueryOption {
	return func(qs *QuerySpec) {
		qs.Filters = append(qs.Filters, Filter{
			Field: field,
			Op:    OpEq,
			Value: value,
		})
	}
}

func WithFilter(field string, op FilterOp, value any) QueryOption {
	return func(qs *QuerySpec) {
		qs.Filters = append(qs.Filters, Filter{
			Field: field,
			Op:    op,
			Value: value,
		})
	}
}

func WithSearch(fields []string, value string) QueryOption {
	return func(qs *QuerySpec) {
		qs.Search = &SearchQuery{
			Fields: fields,
			Value:  value,
		}
	}
}
