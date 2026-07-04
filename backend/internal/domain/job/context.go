package job

import "context"

type contextKey string

const idContextKey contextKey = "job_id"

func ContextWithJobID(ctx context.Context, id int64) context.Context {
	return context.WithValue(ctx, idContextKey, id)
}

func JobIDFromContext(ctx context.Context) (id *int64) {
	if value, ok := ctx.Value(idContextKey).(int64); ok {
		id = &value
	}
	return id
}
