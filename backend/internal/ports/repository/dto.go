package repository

type PaginatedList[T any] struct {
	Page     int
	PageSize int
	Items    []T
}
