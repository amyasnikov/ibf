package utils

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
)

type bimapItem struct {
	ID   int
	Name string
}

func TestBiMap(t *testing.T) {
	t.Parallel()

	m := NewBiMap(
		func(i bimapItem) int { return i.ID },
		func(i bimapItem) string { return i.Name },
		bimapItem{ID: 1, Name: "first"},
		bimapItem{ID: 2, Name: "second"},
	)

	item, ok := m.Get1(2)
	assert.True(t, ok)
	assert.Equal(t, bimapItem{ID: 2, Name: "second"}, item)

	item, ok = m.Get2("first")
	assert.True(t, ok)
	assert.Equal(t, bimapItem{ID: 1, Name: "first"}, item)

	item, ok = m.Get1(3)
	assert.False(t, ok)
	assert.Equal(t, bimapItem{}, item)

	item, ok = m.Get2("missing")
	assert.False(t, ok)
	assert.Equal(t, bimapItem{}, item)

	assert.ElementsMatch(t, []bimapItem{{ID: 1, Name: "first"}, {ID: 2, Name: "second"}}, slices.Collect(m.All()))
}
