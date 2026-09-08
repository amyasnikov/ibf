package utils

func ConvertSlice[A, B any](slice []A, convert func(A) B) []B {
	result := make([]B, len(slice))
	for i, a := range slice {
		result[i] = convert(a)
	}
	return result
}
