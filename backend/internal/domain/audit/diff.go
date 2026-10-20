package audit

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"slices"

	"github.com/wI2L/jsondiff"

	"github.com/amyasnikov/infrabuf/internal/domain/meta"
)

func LinkOf(s Subject) meta.EntityLink {
	return meta.EntityLink{EntityType: s.GetType(), ID: s.GetID(), Name: s.GetName()}
}

// NewDiff returns the changes between two states of a subject. A nil subject stands for an absent entity.
func NewDiff(before, after Subject) (Diff, error) {
	subject := after
	if subject == nil {
		subject = before
	}
	if subject == nil {
		return Diff{Changes: []Change{}, SecretChanges: []string{}}, nil
	}
	path := fmt.Sprintf("/%s/%d", subject.GetType(), subject.GetID())
	changes, err := buildChanges(path, before, after)
	if err != nil {
		return Diff{}, err
	}
	secretChanges, err := buildSecretChanges(path, before, after)
	if err != nil {
		return Diff{}, err
	}
	return Diff{Changes: changes, SecretChanges: secretChanges}, nil
}

func buildChanges(path string, before, after Subject) ([]Change, error) {
	beforeSnapshot, err := snapshot(before)
	if err != nil {
		return nil, err
	}
	afterSnapshot, err := snapshot(after)
	if err != nil {
		return nil, err
	}
	switch {
	case before == nil:
		return []Change{{Op: "add", Path: path, Value: afterSnapshot}}, nil
	case after == nil:
		return []Change{{Op: "remove", Path: path, Old: beforeSnapshot}}, nil
	}
	// UseNumber keeps large integers exact in the diff values.
	unmarshal := func(data []byte, value any) error {
		decoder := json.NewDecoder(bytes.NewReader(data))
		decoder.UseNumber()
		return decoder.Decode(value)
	}
	patch, err := jsondiff.Compare(beforeSnapshot, afterSnapshot, jsondiff.UnmarshalFunc(unmarshal))
	if err != nil {
		return nil, err
	}
	changes := make([]Change, 0, len(patch))
	for _, op := range patch {
		changes = append(changes, Change{Op: op.Type, Path: path + op.Path, Old: op.OldValue, Value: op.Value})
	}
	return changes, nil
}

func snapshot(s Subject) (any, error) {
	if s == nil {
		return nil, nil
	}
	return s.Snapshot()
}

// buildSecretChanges returns the sorted paths of secrets that were added, removed or changed.
func buildSecretChanges(path string, before, after Subject) ([]string, error) {
	beforeValues, err := secretValues(before)
	if err != nil {
		return nil, err
	}
	afterValues, err := secretValues(after)
	if err != nil {
		return nil, err
	}
	pointers := maps.Clone(beforeValues)
	maps.Copy(pointers, afterValues)
	changes := []string{}
	for _, pointer := range slices.Sorted(maps.Keys(pointers)) {
		oldValue, oldExists := beforeValues[pointer]
		newValue, newExists := afterValues[pointer]
		if oldExists != newExists || !reflect.DeepEqual(oldValue, newValue) {
			changes = append(changes, path+pointer)
		}
	}
	return changes, nil
}

func secretValues(s Subject) (map[string]any, error) {
	holder, ok := s.(secretHolder)
	if !ok {
		return map[string]any{}, nil
	}
	return holder.SecretValues()
}

func ChangesFromDeletePreview(preview meta.DeletePreview) []Change {
	changes := []Change{}
	for _, group := range preview.CascadeDeleted.Entities {
		for _, item := range group.Items {
			changes = append(changes, Change{
				Op:   "remove",
				Path: fmt.Sprintf("/%s/%d", group.Entity, item.ID),
				Old:  meta.EntityLink{EntityType: group.Entity, ID: item.ID, Name: item.Name},
			})
		}
	}
	return changes
}
