package queryparams

import (
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/gin-gonic/gin/binding"

	"github.com/amyasnikov/infrabuf/internal/ports/repository"
)

// parse raw values into a struct, validate with gin, extract all the basic query options
func parseAndExtract(qset qSet, validate func() error) ([]repository.QueryOption, error) {
	if err := binding.MapFormWithTag(qset, qset.getRawValues(), "form"); err != nil {
		return nil, err
	}
	if err := binding.Validator.ValidateStruct(qset); err != nil {
		return nil, err
	}
	qset.setParsed()
	if validate != nil {
		if err := validate(); err != nil {
			return nil, err
		}
	}
	opts := qset.baseQueryOptions()
	if err := extractStructValues(&opts, reflect.ValueOf(qset)); err != nil {
		return nil, err
	}
	return opts, nil
}

func extractStructValues(opts *[]repository.QueryOption, v reflect.Value) error {
	if v.Kind() == reflect.Pointer {
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		panic(fmt.Sprintf("query must be a struct, got %s", v.Kind()))
	}

	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		sf := t.Field(i)
		if sf.Anonymous {
			if err := extractStructValues(opts, v.Field(i)); err != nil {
				return err
			}
			continue
		}
		formTag := sf.Tag.Get("form")
		if formTag == "" {
			continue
		}
		formName := formKey(formTag)
		switch formName {
		case "page", "size", "q":
			continue
		case "sort":
			if sort := v.Field(i).String(); sort != "" {
				*opts = append(*opts, repository.WithOrder(sort))
			}
			continue
		}

		opt, err := extractFilter(sf, v.Field(i), formName)
		if err != nil {
			return err
		}
		if opt != nil {
			*opts = append(*opts, opt)
		}
	}
	return nil
}

func extractFilter(sf reflect.StructField, fv reflect.Value, formName string) (repository.QueryOption, error) {
	if !filterValueSet(fv) {
		return nil, nil
	}

	sqlField := sf.Tag.Get("field")
	if sqlField == "-" {
		return nil, nil
	}
	if sqlField == "" {
		sqlField = formName
	}

	opTag := sf.Tag.Get("op")
	var op repository.FilterOp
	if opTag == "" {
		op = repository.OpEq
	} else {
		op = repository.FilterOp(opTag)
		switch op {
		case repository.OpEq, repository.OpIn, repository.OpGt, repository.OpGte,
			repository.OpLt, repository.OpLte, repository.OpRegex:
		default:
			return nil, fmt.Errorf("unknown filter op %q for field %q", opTag, formName)
		}
	}

	val := fv.Interface()
	if pb, ok := val.(*bool); ok {
		val = *pb
	}
	return repository.WithFilter(sqlField, op, val), nil
}

func formKey(formTag string) string {
	if before, _, ok := strings.Cut(formTag, ","); ok {
		return before
	}
	return formTag
}

func filterValueSet(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.String:
		return strings.TrimSpace(v.String()) != ""
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int() != 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return v.Uint() != 0
	case reflect.Float32, reflect.Float64:
		return v.Float() != 0
	case reflect.Slice:
		return v.Len() > 0
	case reflect.Pointer:
		if v.IsNil() {
			return false
		}
		return filterValueSet(v.Elem())
	case reflect.Struct:
		if t, ok := v.Interface().(time.Time); ok {
			return !t.IsZero()
		}
		return true
	default:
		return true
	}
}
