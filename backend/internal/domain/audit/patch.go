package audit

import (
	"bytes"
	"encoding/json"

	"github.com/wI2L/jsondiff"
)

func BuildChanges(before, after json.RawMessage) ([]Change, error) {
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
		changes = append(changes, Change{Op: op.Type, Path: op.Path, Old: op.OldValue, Value: op.Value})
	}
	return changes, nil
}
