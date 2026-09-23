package queryparams

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
)

func formValues(values map[string]any) map[string][]string {
	form := make(map[string][]string, len(values))
	for key, value := range values {
		strings := valueStrings(value)
		if len(strings) > 0 {
			form[key] = strings
		}
	}
	return form
}

func valueStrings(value any) []string {
	if value == nil {
		return nil
	}

	switch v := value.(type) {
	case []string:
		return v
	case []any:
		res := make([]string, 0, len(v))
		for _, item := range v {
			if item != nil {
				res = append(res, scalarString(item))
			}
		}
		return res
	}

	rv := reflect.ValueOf(value)
	if rv.Kind() == reflect.Slice || rv.Kind() == reflect.Array {
		res := make([]string, 0, rv.Len())
		for i := 0; i < rv.Len(); i++ {
			item := rv.Index(i).Interface()
			if item != nil {
				res = append(res, scalarString(item))
			}
		}
		return res
	}
	return []string{scalarString(value)}
}

func scalarString(value any) string {
	switch v := value.(type) {
	case string:
		return v
	case bool:
		return strconv.FormatBool(v)
	case json.Number:
		return v.String()
	default:
		return fmt.Sprint(v)
	}
}
