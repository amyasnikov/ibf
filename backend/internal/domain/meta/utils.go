package meta

import "fmt"

func NoMeta[T any](objs []WithMeta[T]) []T {
	res := make([]T, len(objs))
	for i, obj := range objs {
		res[i] = obj.Obj
	}
	return res
}

func ValidateFieldLength(fieldName, value string, minLength, maxLength int) error {
	if value == "" && minLength > 0 {
		return 	NewFieldError(fieldName, "field is required")
	}
	runes := []rune(value)
	if len(runes) < minLength {
		msg := fmt.Sprintf("field must be at least %d characters", minLength)
		return NewFieldError(fieldName, msg)
	}
	if len(runes) > maxLength {
		return NewFieldError(
			fieldName,
			fmt.Sprintf("field must be less than %d characters", maxLength),
		)
	}
	return nil
}
