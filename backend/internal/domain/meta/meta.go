package meta

import (
	"fmt"
	"time"
)

type WithMeta[T any] struct {
	Obj             T
	CreatedAt       time.Time
	UpdatedAt       time.Time
	relatedCounters map[string]int
	relatedFieldIDs map[string]int64
}

func NewMeta[T any](
	obj T,
	createdAt time.Time,
	updatedAt time.Time,
	attrs ...metaAttr,
) WithMeta[T] {
	counters := make(map[string]int)
	fields := make(map[string]int64)
	for _, attr := range attrs {
		switch a := attr.(type) {
		case Counter:
			counters[a.Name] = a.Count
		case RelatedField:
			fields[a.Name] = a.ID
		default:
			panic(fmt.Sprintf("unknown meta attribute type: %T", a))
		}
	}
	return WithMeta[T]{
		Obj:             obj,
		CreatedAt:       createdAt,
		UpdatedAt:       updatedAt,
		relatedCounters: counters,
		relatedFieldIDs: fields,
	}
}

func (w *WithMeta[T]) GetObj() T {
	return w.Obj
}

func (w WithMeta[T]) WithObj(obj T) WithMeta[T] {
	w.Obj = obj
	return w
}

// -1 if not found
// General counters (no filtering) are stored under domain model name, e.g. "DataFile"
func (w *WithMeta[T]) GetRelatedCounter(name string) int {
	if _, ok := w.relatedCounters[name]; ok {
		return w.relatedCounters[name]
	}
	return -1
}

// -1 if not found
// Keys = domain model name, e.g. "DataFile"
func (w *WithMeta[T]) GetRelatedFieldID(name string) int64 {
	if _, ok := w.relatedFieldIDs[name]; ok {
		return w.relatedFieldIDs[name]
	}
	return -1
}

func (w *WithMeta[T]) GetOptionalRelatedFieldID(name string) *int64 {
	if id, ok := w.relatedFieldIDs[name]; ok {
		return &id
	}
	return nil
}

func (w *WithMeta[T]) SetCounter(name string, count int) {
	if w.relatedCounters == nil {
		w.relatedCounters = make(map[string]int)
	}
	w.relatedCounters[name] = count
}

func (w *WithMeta[T]) SetRelatedFieldID(name string, id int64) {
	if w.relatedFieldIDs == nil {
		w.relatedFieldIDs = make(map[string]int64)
	}
	w.relatedFieldIDs[name] = id
}

func ListRelatedCounters[T any](objs []WithMeta[T]) map[string]int {
	res := make(map[string]int)
	for _, obj := range objs {
		for name, counter := range obj.relatedCounters {
			res[name] += counter
		}
	}
	return res
}
