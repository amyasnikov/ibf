package utils

func ConvertSlice[A, B any](slice []A, convert func(A) (B, bool)) []B {
	result := make([]B, 0, cap(slice))
	for _, a := range slice {
		if res, ok := convert(a); ok {
			result = append(result, res)
		}
	}
	return result
}
