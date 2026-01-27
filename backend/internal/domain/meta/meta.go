package meta

import "time"

type WithMeta[T any] struct {
	Obj             T
	CreatedAt       time.Time
	UpdatedAt       time.Time
	relatedCounters map[string]int
}

func NewMetaWithCounters[T any](obj T, createdAt time.Time, updatedAt time.Time, relatedCounters []Counter) WithMeta[T] {
	relatedCountersMap := make(map[string]int)
	for _, counter := range relatedCounters {
		relatedCountersMap[counter.Name] = counter.Count
	}
	return WithMeta[T]{
		Obj:             obj,
		CreatedAt:       createdAt,
		UpdatedAt:       updatedAt,
		relatedCounters: relatedCountersMap,
	}
}

func (w *WithMeta[T]) GetObj() T {
	return w.Obj
}

func (w *WithMeta[T]) WithObj(obj T) WithMeta[T] {
	w.Obj = obj
	return *w
}

// -1 if not found
// General counters (no filtering) are stored under domain model name, e.g. "DataFile"
func (w *WithMeta[T]) GetRelatedCounter(name string) int {
	if _, ok := w.relatedCounters[name]; ok {
		return w.relatedCounters[name]
	}
	return -1
}

func ListRelatedCounters(objs []WithMeta[any]) map[string]int {
	res := make(map[string]int)
	for _, obj := range objs {
		for name, counter := range obj.relatedCounters {
			res[name] += counter
		}
	}
	return res
}

type Counter struct {
	Name  string
	Count int
}
