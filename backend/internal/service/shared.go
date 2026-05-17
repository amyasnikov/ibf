package service

import (
	"bytes"
	"context"
	"encoding/json"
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

type OptionalInt64 struct {
	set   bool
	value *int64
}

func (o *OptionalInt64) UnmarshalJSON(data []byte) error {
	o.set = true
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		o.value = nil
		return nil
	}
	var value int64
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	o.value = &value
	return nil
}

func (o OptionalInt64) IsSet() bool {
	return o.set
}

func (o OptionalInt64) ValuePtr() *int64 {
	return o.value
}

type OptionalFloat64 struct {
	set   bool
	value *float64
}

func (o *OptionalFloat64) UnmarshalJSON(data []byte) error {
	o.set = true
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		o.value = nil
		return nil
	}
	var value float64
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	o.value = &value
	return nil
}

func (o OptionalFloat64) IsSet() bool {
	return o.set
}

func (o OptionalFloat64) ValuePtr() *float64 {
	return o.value
}
