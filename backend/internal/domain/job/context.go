package job

import "context"

type contextKey string

const idContextKey contextKey = "job_id"

func ContextWithJobID(ctx context.Context, id int64) context.Context {
	return context.WithValue(ctx, idContextKey, id)
}

func JobIDFromContext(ctx context.Context) (int64, bool) {
	id, ok := ctx.Value(idContextKey).(int64)
	return id, ok
}
