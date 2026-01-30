package meta

import "fmt"

func NoMeta[T any](objs []WithMeta[T]) []T {
	res := make([]T, len(objs))
	for i, obj := range objs {
		res[i] = obj.Obj
	}
	return res
}

func ValidateFieldLength(fieldName string, value string, minLength int, maxLength int) error {
	if len(value) < minLength {
		msg := fmt.Sprintf("Field must be at least %d characters", minLength)
		if len(value) == 0 {
			msg = "Field is required"
		}
		return NewFieldError(fieldName, msg)
	}
	if len(value) > maxLength {
		return NewFieldError(
			fieldName,
			fmt.Sprintf("Field must be less than %d characters", maxLength),
		)
	}
	return nil
}
