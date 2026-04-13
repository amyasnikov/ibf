package service

import (
	"context"
)

type ListContainer[T any] struct {
	Total    int  `json:"total"`
	LastPage bool `json:"last_page"`
	Items    []T  `json:"items"`
}

func NewListContainer[T any](total, page, pageSize int, items []T) ListContainer[T] {
	return ListContainer[T]{
		Total:    total,
		LastPage: page*pageSize >= total,
		Items:    items,
	}
}

type BaseUoW interface {
	Begin(ctx context.Context) error
	Commit(ctx context.Context) error
	Rollback(ctx context.Context) error
}
