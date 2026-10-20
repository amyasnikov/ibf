package meta

import (
	"encoding/json"
	"fmt"
	"time"
)

type Link struct {
	ID   int64  `json:"id"`
	Name string `json:"name,omitempty"`
}

var EmptyLink = Link{}

func (l Link) IsEmpty() bool {
	return l == EmptyLink
}

func (l Link) MarshalJSON() ([]byte, error) {
	if l.IsEmpty() {
		return []byte("null"), nil
	}
	type alias Link
	return json.Marshal(alias(l))
}

func (l *Link) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		*l = EmptyLink
		return nil
	}
	type alias Link
	return json.Unmarshal(data, (*alias)(l))
}

func (l Link) IDPtr() *int64 {
	if l.ID == 0 {
		return nil
	}
	return &l.ID
}

type EntityLink struct {
	EntityType EntityType `json:"entity_type"`
	ID         int64      `json:"id"`
	Name       string     `json:"name"`
}

// MarshalJSON keeps a name-only link, which stands for an entity whose identity is lost.
func (l EntityLink) MarshalJSON() ([]byte, error) {
	if l.ID == 0 && l.Name == "" {
		return []byte("null"), nil
	}
	type alias EntityLink
	return json.Marshal(alias(l))
}

type WithMeta[T any] struct {
	Obj               T
	CreatedAt         time.Time
	UpdatedAt         time.Time
	relatedCounters   map[string]int
	relatedFieldLinks map[string]Link
}

func NewMeta[T any](
	obj T,
	createdAt time.Time,
	updatedAt time.Time,
	attrs ...metaAttr,
) WithMeta[T] {
	counters := make(map[string]int)
	fields := make(map[string]Link)
	for _, attr := range attrs {
		switch a := attr.(type) {
		case Counter:
			counters[a.Name] = a.Count
		case RelatedField:
			fields[a.FieldName] = Link{ID: a.ID, Name: a.DisplayName}
		default:
			panic(fmt.Sprintf("unknown meta attribute type: %T", a))
		}
	}
	return WithMeta[T]{
		Obj:               obj,
		CreatedAt:         createdAt,
		UpdatedAt:         updatedAt,
		relatedCounters:   counters,
		relatedFieldLinks: fields,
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

// GetLink returns the Link for the given relation name, or EmptyLink if not found.
func (w *WithMeta[T]) GetLink(name string) Link {
	if link, ok := w.relatedFieldLinks[name]; ok {
		return link
	}
	return EmptyLink
}

// SetLink stores a Link for the given relation name.
func (w *WithMeta[T]) SetLink(name string, link Link) {
	if w.relatedFieldLinks == nil {
		w.relatedFieldLinks = make(map[string]Link)
	}
	w.relatedFieldLinks[name] = link
}

func (w *WithMeta[T]) SetCounter(name string, count int) {
	if w.relatedCounters == nil {
		w.relatedCounters = make(map[string]int)
	}
	w.relatedCounters[name] = count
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
