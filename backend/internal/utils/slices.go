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

func ConvertMap[K comparable, V1, V2 any](m map[K]V1, convert func(V1) (V2, bool)) map[K]V2 {
	result := make(map[K]V2, len(m))
	for k, v := range m {
		if new_v, ok := convert(v); ok {
			result[k] = new_v
		}
	}
	return result
}
