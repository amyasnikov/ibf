package audit

import (
	"bytes"
	"encoding/json"

	"github.com/wI2L/jsondiff"
)

func BuildChanges(path string, before, after json.RawMessage) ([]Change, error) {
	if len(before) == 0 && len(after) == 0 {
		return []Change{}, nil
	}
	if len(before) == 0 {
		return []Change{{Op: "add", Path: path, Value: after}}, nil
	}
	if len(after) == 0 {
		return []Change{{Op: "remove", Path: path, Old: before}}, nil
	}
	patch, err := jsondiff.CompareJSON(before, after, jsondiff.UnmarshalFunc(func(data []byte, value any) error {
		decoder := json.NewDecoder(bytes.NewReader(data))
		decoder.UseNumber()
		return decoder.Decode(value)
	}))
	if err != nil {
		return nil, err
	}
	changes := make([]Change, 0, len(patch))
	for _, op := range patch {
		changes = append(changes, Change{Op: op.Type, Path: path + op.Path, Old: op.OldValue, Value: op.Value})
	}
	return changes, nil
}
