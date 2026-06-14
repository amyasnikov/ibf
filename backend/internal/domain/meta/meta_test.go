package meta

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

type metaOption[T any] func(*WithMeta[T])

func newValidWithMeta[T any](obj T, opts ...metaOption[T]) WithMeta[T] {
	now := time.Date(2026, time.February, 1, 10, 0, 0, 0, time.UTC)
	w := NewMeta(obj, now, now)
	for _, opt := range opts {
		opt(&w)
	}
	return w
}

func withCounter[T any](name string, count int) metaOption[T] {
	return func(w *WithMeta[T]) {
		w.SetCounter(name, count)
	}
}

func TestNewMetaStoresAttributes(t *testing.T) {
	t.Parallel()

	obj := "data"
	now := time.Now().UTC()
	metaObj := NewMeta(
		obj,
		now,
		now,
		Counter{Name: "DataFile", Count: 3},
		RelatedField{FieldName: "DataSource", ID: 42, DisplayName: "test-source"},
	)

	assert.Equal(t, obj, metaObj.GetObj())
	assert.Equal(t, 3, metaObj.GetRelatedCounter("DataFile"))
	assert.Equal(t, Link{ID: 42, Name: "test-source"}, metaObj.GetLink("DataSource"))
	assert.Equal(t, -1, metaObj.GetRelatedCounter("Unknown"))
	assert.Equal(t, EmptyLink, metaObj.GetLink("Unknown"))
}

type badAttr struct{}

func (badAttr) isMetaAttr() {}

func TestNewMetaUnknownAttributePanics(t *testing.T) {
	t.Parallel()

	assert.Panics(t, func() {
		NewMeta("data", time.Now(), time.Now(), badAttr{})
	})
}

func TestWithMetaWithObj(t *testing.T) {
	t.Parallel()

	metaObj := newValidWithMeta("old")
	updated := metaObj.WithObj("new")
	assert.Equal(t, "new", updated.GetObj())
	assert.Equal(t, "old", metaObj.GetObj())
}

func TestWithMetaSetters(t *testing.T) {
	t.Parallel()

	metaObj := newValidWithMeta("data")
	metaObj.SetCounter("DataFile", 5)
	metaObj.SetLink("DataSource", Link{ID: 7, Name: "ds"})

	assert.Equal(t, 5, metaObj.GetRelatedCounter("DataFile"))
	assert.Equal(t, Link{ID: 7, Name: "ds"}, metaObj.GetLink("DataSource"))
}

func TestListRelatedCounters(t *testing.T) {
	t.Parallel()

	first := NewMeta(
		"first",
		time.Now(),
		time.Now(),
		Counter{Name: "DataFile", Count: 2},
		Counter{Name: "Job", Count: 1},
	)
	second := NewMeta(
		"second",
		time.Now(),
		time.Now(),
		Counter{Name: "DataFile", Count: 3},
	)

	counters := ListRelatedCounters([]WithMeta[string]{first, second})
	assert.Equal(t, 5, counters["DataFile"])
	assert.Equal(t, 1, counters["Job"])
}

func TestNoMeta(t *testing.T) {
	t.Parallel()

	items := []WithMeta[string]{
		newValidWithMeta("a", withCounter[string]("DataFile", 1)),
		newValidWithMeta("b"),
	}

	values := NoMeta(items)
	assert.Equal(t, []string{"a", "b"}, values)
}

func TestValidateFieldLength(t *testing.T) {
	t.Parallel()

	err := ValidateFieldLength("name", "", 1, 5)
	AssertValidationErrorContains(t, err, "field is required")

	err = ValidateFieldLength("name", "toolong", 1, 5)
	AssertValidationErrorContains(t, err, "field must be less than 5 characters")

	err = ValidateFieldLength("name", "ok", 1, 5)
	assert.NoError(t, err)
}
