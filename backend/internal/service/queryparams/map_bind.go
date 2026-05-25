package queryparams

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"reflect"
	"strconv"
	"strings"

	"github.com/go-playground/validator/v10"

	"github.com/amyasnikov/iacinator/internal/ports/repository"
)

var bindingValidator = newBindingValidator()

func OptionsFromMap(query Query, values map[string]any) ([]repository.QueryOption, error) {
	if err := bindMap(query, values); err != nil {
		return nil, err
	}
	if err := bindingValidator.Struct(query); err != nil {
		return nil, err
	}
	return ExtractOptions(query)
}

func newBindingValidator() *validator.Validate {
	v := validator.New()
	v.SetTagName("binding")
	return v
}

func bindMap(query Query, values map[string]any) error {
	if query == nil {
		return errors.New("query must not be nil")
	}
	v := reflect.ValueOf(query)
	if v.Kind() != reflect.Ptr || v.IsNil() || v.Elem().Kind() != reflect.Struct {
		return fmt.Errorf("query must be a pointer to struct, got %T", query)
	}
	if values == nil {
		values = map[string]any{}
	}
	return bindStruct(v.Elem(), values)
}

func bindStruct(v reflect.Value, values map[string]any) error {
	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		sf := t.Field(i)
		fv := v.Field(i)
		if sf.Anonymous {
			if err := bindEmbeddedField(fv, values); err != nil {
				return err
			}
			continue
		}

		formTag := sf.Tag.Get("form")
		if formTag == "" {
			continue
		}
		formName := formKey(formTag)
		if formName == "" || formName == "-" {
			continue
		}

		raw, ok := values[formName]
		if !ok {
			var found bool
			raw, found = formDefault(formTag)
			if !found {
				continue
			}
		}
		if err := setValue(fv, raw); err != nil {
			return fmt.Errorf("invalid query parameter %q: %w", formName, err)
		}
	}
	return nil
}

func bindEmbeddedField(v reflect.Value, values map[string]any) error {
	if v.Kind() == reflect.Ptr {
		if v.IsNil() {
			v.Set(reflect.New(v.Type().Elem()))
		}
		v = v.Elem()
	}
	if v.Kind() == reflect.Struct {
		return bindStruct(v, values)
	}
	return nil
}

func formDefault(formTag string) (string, bool) {
	for _, part := range strings.Split(formTag, ",")[1:] {
		key, value, found := strings.Cut(part, "=")
		if found && key == "default" {
			return value, true
		}
	}
	return "", false
}

func setValue(v reflect.Value, raw any) error {
	if !v.CanSet() {
		return nil
	}
	if v.Kind() == reflect.Ptr {
		if raw == nil {
			v.SetZero()
			return nil
		}
		ptr := reflect.New(v.Type().Elem())
		if err := setValue(ptr.Elem(), raw); err != nil {
			return err
		}
		v.Set(ptr)
		return nil
	}
	if raw == nil {
		v.SetZero()
		return nil
	}

	rv := reflect.ValueOf(raw)
	if rv.IsValid() && rv.Type().AssignableTo(v.Type()) {
		v.Set(rv)
		return nil
	}

	switch v.Kind() {
	case reflect.String:
		s, ok := raw.(string)
		if !ok {
			return fmt.Errorf("expected string, got %T", raw)
		}
		v.SetString(s)
	case reflect.Bool:
		b, err := toBool(raw)
		if err != nil {
			return err
		}
		v.SetBool(b)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		i, err := toInt64(raw)
		if err != nil {
			return err
		}
		if v.OverflowInt(i) {
			return fmt.Errorf("integer %d overflows %s", i, v.Type())
		}
		v.SetInt(i)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		u, err := toUint64(raw)
		if err != nil {
			return err
		}
		if v.OverflowUint(u) {
			return fmt.Errorf("integer %d overflows %s", u, v.Type())
		}
		v.SetUint(u)
	case reflect.Float32, reflect.Float64:
		f, err := toFloat64(raw)
		if err != nil {
			return err
		}
		if v.OverflowFloat(f) {
			return fmt.Errorf("number %f overflows %s", f, v.Type())
		}
		v.SetFloat(f)
	case reflect.Slice:
		return setSlice(v, raw)
	default:
		return fmt.Errorf("unsupported type %s", v.Type())
	}
	return nil
}

func setSlice(v reflect.Value, raw any) error {
	rv := reflect.ValueOf(raw)
	if !rv.IsValid() {
		v.SetZero()
		return nil
	}
	if rv.Kind() != reflect.Slice && rv.Kind() != reflect.Array {
		return fmt.Errorf("expected slice, got %T", raw)
	}
	res := reflect.MakeSlice(v.Type(), rv.Len(), rv.Len())
	for i := 0; i < rv.Len(); i++ {
		if err := setValue(res.Index(i), rv.Index(i).Interface()); err != nil {
			return err
		}
	}
	v.Set(res)
	return nil
}

func toBool(raw any) (bool, error) {
	switch value := raw.(type) {
	case bool:
		return value, nil
	case string:
		b, err := strconv.ParseBool(value)
		if err != nil {
			return false, err
		}
		return b, nil
	default:
		return false, fmt.Errorf("expected bool, got %T", raw)
	}
}

func toInt64(raw any) (int64, error) {
	switch value := raw.(type) {
	case int:
		return int64(value), nil
	case int8:
		return int64(value), nil
	case int16:
		return int64(value), nil
	case int32:
		return int64(value), nil
	case int64:
		return value, nil
	case uint:
		return unsignedToInt64(uint64(value))
	case uint8:
		return int64(value), nil
	case uint16:
		return int64(value), nil
	case uint32:
		return int64(value), nil
	case uint64:
		return unsignedToInt64(value)
	case float32:
		return floatToInt64(float64(value))
	case float64:
		return floatToInt64(value)
	case json.Number:
		return value.Int64()
	case string:
		return strconv.ParseInt(value, 10, 64)
	default:
		return 0, fmt.Errorf("expected integer, got %T", raw)
	}
}

func toUint64(raw any) (uint64, error) {
	switch value := raw.(type) {
	case uint:
		return uint64(value), nil
	case uint8:
		return uint64(value), nil
	case uint16:
		return uint64(value), nil
	case uint32:
		return uint64(value), nil
	case uint64:
		return value, nil
	case int:
		return signedToUint64(int64(value))
	case int8:
		return signedToUint64(int64(value))
	case int16:
		return signedToUint64(int64(value))
	case int32:
		return signedToUint64(int64(value))
	case int64:
		return signedToUint64(value)
	case float32:
		return floatToUint64(float64(value))
	case float64:
		return floatToUint64(value)
	case json.Number:
		u, err := strconv.ParseUint(value.String(), 10, 64)
		if err != nil {
			return 0, err
		}
		return u, nil
	case string:
		return strconv.ParseUint(value, 10, 64)
	default:
		return 0, fmt.Errorf("expected unsigned integer, got %T", raw)
	}
}

func toFloat64(raw any) (float64, error) {
	switch value := raw.(type) {
	case float32:
		return float64(value), nil
	case float64:
		return value, nil
	case int:
		return float64(value), nil
	case int8:
		return float64(value), nil
	case int16:
		return float64(value), nil
	case int32:
		return float64(value), nil
	case int64:
		return float64(value), nil
	case uint:
		return float64(value), nil
	case uint8:
		return float64(value), nil
	case uint16:
		return float64(value), nil
	case uint32:
		return float64(value), nil
	case uint64:
		return float64(value), nil
	case json.Number:
		return value.Float64()
	case string:
		return strconv.ParseFloat(value, 64)
	default:
		return 0, fmt.Errorf("expected number, got %T", raw)
	}
}

func unsignedToInt64(value uint64) (int64, error) {
	if value > math.MaxInt64 {
		return 0, fmt.Errorf("integer %d overflows int64", value)
	}
	return int64(value), nil
}

func signedToUint64(value int64) (uint64, error) {
	if value < 0 {
		return 0, fmt.Errorf("integer %d cannot be unsigned", value)
	}
	return uint64(value), nil
}

func floatToInt64(value float64) (int64, error) {
	if math.Trunc(value) != value {
		return 0, fmt.Errorf("expected integer, got %f", value)
	}
	if value < math.MinInt64 || value > math.MaxInt64 {
		return 0, fmt.Errorf("integer %f overflows int64", value)
	}
	return int64(value), nil
}

func floatToUint64(value float64) (uint64, error) {
	if math.Trunc(value) != value {
		return 0, fmt.Errorf("expected unsigned integer, got %f", value)
	}
	if value < 0 || value > math.MaxUint64 {
		return 0, fmt.Errorf("integer %f overflows uint64", value)
	}
	return uint64(value), nil
}
