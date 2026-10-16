package audit

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/wI2L/jsondiff"

	"github.com/amyasnikov/infrabuf/internal/domain/meta"
)

func BuildChanges(entityType meta.EntityType, entityID int64, before, after json.RawMessage) ([]Change, error) {
	path := fmt.Sprintf("/%s/%d", entityType, entityID)
	unmarshal := func(data []byte, value any) error {
		decoder := json.NewDecoder(bytes.NewReader(data))
		decoder.UseNumber()
		return decoder.Decode(value)
	}
	if len(before) == 0 && len(after) == 0 {
		return []Change{}, nil
	}
	if len(before) == 0 {
		var value any
		if err := unmarshal(after, &value); err != nil {
			return nil, err
		}
		return []Change{{Op: "add", Path: path, Value: value}}, nil
	}
	if len(after) == 0 {
		var old any
		if err := unmarshal(before, &old); err != nil {
			return nil, err
		}
		return []Change{{Op: "remove", Path: path, Old: old}}, nil
	}
	patch, err := jsondiff.CompareJSON(before, after, jsondiff.UnmarshalFunc(unmarshal))
	if err != nil {
		return nil, err
	}
	changes := make([]Change, 0, len(patch))
	for _, op := range patch {
		changes = append(changes, Change{Op: op.Type, Path: path + op.Path, Old: op.OldValue, Value: op.Value})
	}
	return changes, nil
}
