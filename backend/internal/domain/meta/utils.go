package meta

func NoMeta[T any](objs []WithMeta[T]) []T {
	res := make([]T, len(objs))
	for i, obj := range objs {
		res[i] = obj.Obj
	}
	return res
}
