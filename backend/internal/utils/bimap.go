package utils

import (
	"iter"
)

type BiMap[K1, K2 comparable, V any] struct {
	data1 map[K1]*V
	data2 map[K2]*V
}

func NewBiMap[K1, K2 comparable, V any](kf1 func(V) K1, kf2 func(V) K2, data ...V) *BiMap[K1, K2, V] {
	data1 := make(map[K1]*V, len(data))
	data2 := make(map[K2]*V, len(data))
	for i := range data {
		item := data[i]
		data1[kf1(item)] = &item
		data2[kf2(item)] = &item
	}
	return &BiMap[K1, K2, V]{
		data1: data1,
		data2: data2,
	}
}

func (m *BiMap[K1, K2, V]) Get1(key K1) (V, bool) {
	val, ok := m.data1[key]
	if !ok {
		var zero V
		return zero, false
	}
	return *val, true
}

func (m *BiMap[K1, K2, V]) Get2(key K2) (V, bool) {
	val, ok := m.data2[key]
	if !ok {
		var zero V
		return zero, false
	}
	return *val, true
}

// All iterates over the values in arbitrary order.
func (m *BiMap[K1, K2, V]) All() iter.Seq[V] {
	return func(yield func(V) bool) {
		for _, val := range m.data1 {
			if !yield(*val) {
				return
			}
		}
	}
}
