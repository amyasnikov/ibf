package repository

type FilterOp string

const (
	OpEq   FilterOp = "eq"
	OpIn   FilterOp = "in"
	OpLike FilterOp = "like"
	OpGt   FilterOp = "gt"
	OpLt   FilterOp = "lt"
)

type Filter struct {
	Field string
	Op    FilterOp
	Value any
}

type QuerySpec struct {
	Page     int
	PageSize int
	Filters  []Filter
	OrderBy  []string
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
