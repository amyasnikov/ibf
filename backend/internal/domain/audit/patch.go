package audit

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/wI2L/jsondiff"

	"github.com/amyasnikov/infrabuf/internal/domain/meta"
)

// BuildChanges returns the changes between two snapshots. A nil snapshot stands for an absent entity.
func BuildChanges(entityType meta.EntityType, entityID int64, before, after snapshoter) ([]Change, error) {
	path := fmt.Sprintf("/%s/%d", entityType, entityID)
	switch {
	case before == nil && after == nil:
		return []Change{}, nil
	case before == nil:
		return []Change{{Op: "add", Path: path, Value: after.Snapshot()}}, nil
	case after == nil:
		return []Change{{Op: "remove", Path: path, Old: before.Snapshot()}}, nil
	}
	// UseNumber keeps large integers exact in the diff values.
	unmarshal := func(data []byte, value any) error {
		decoder := json.NewDecoder(bytes.NewReader(data))
		decoder.UseNumber()
		return decoder.Decode(value)
	}
	patch, err := jsondiff.Compare(before.Snapshot(), after.Snapshot(), jsondiff.UnmarshalFunc(unmarshal))
	if err != nil {
		return nil, err
	}
	changes := make([]Change, 0, len(patch))
	for _, op := range patch {
		changes = append(changes, Change{Op: op.Type, Path: path + op.Path, Old: op.OldValue, Value: op.Value})
	}
	return changes, nil
}
