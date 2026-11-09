package mcp

import (
	"context"
	"fmt"

	"github.com/amyasnikov/infrabuf/internal/api/rest"
	"github.com/amyasnikov/infrabuf/internal/domain/user"
	"github.com/amyasnikov/infrabuf/internal/ports/repository"
)

func callerNoInput[T any](fn func(context.Context, user.User) (T, error)) operationExecutor {
	return func(ctx context.Context, caller user.User, _ ExecuteInput) (any, error) {
		return fn(ctx, caller)
	}
}

func byID[T any](fn func(context.Context, int64) (T, error)) operationExecutor {
	return func(ctx context.Context, _ user.User, input ExecuteInput) (any, error) {
		id, err := operationID(input)
		if err != nil {
			return nil, err
		}
		return fn(ctx, id)
	}
}

func callerByID[T any](fn func(context.Context, user.User, int64) (T, error)) operationExecutor {
	return func(ctx context.Context, caller user.User, input ExecuteInput) (any, error) {
		id, err := operationID(input)
		if err != nil {
			return nil, err
		}
		return fn(ctx, caller, id)
	}
}

func list[Q querySet, T any](
	newQuery func() Q,
	fn func(context.Context, repository.QueryOptionSet) (T, error),
) operationExecutor {
	return func(ctx context.Context, caller user.User, input ExecuteInput) (any, error) {
		qset := decodeQuery(input.Query, caller, newQuery())
		return fn(ctx, qset)
	}
}

func callerList[Q querySet, T any](
	newQuery func() Q,
	fn func(context.Context, user.User, repository.QueryOptionSet) (T, error),
) operationExecutor {
	return func(ctx context.Context, caller user.User, input ExecuteInput) (any, error) {
		qset := decodeQuery(input.Query, caller, newQuery())
		return fn(ctx, caller, qset)
	}
}

func scopedList[Q querySet, T any](
	newQuery func() Q,
	fn func(context.Context, user.User, int64, repository.QueryOptionSet) (T, error),
) operationExecutor {
	return func(ctx context.Context, caller user.User, input ExecuteInput) (any, error) {
		id, err := operationID(input)
		if err != nil {
			return nil, err
		}
		qset := decodeQuery(input.Query, caller, newQuery())
		return fn(ctx, caller, id, qset)
	}
}

func withBody[R any, T any](fn func(context.Context, user.User, R) (T, error)) operationExecutor {
	return func(ctx context.Context, caller user.User, input ExecuteInput) (any, error) {
		request, err := decodeBody[R](input.Body)
		if err != nil {
			return nil, err
		}
		return fn(ctx, caller, request)
	}
}

func withIDAndBody[R any, T any](
	fn func(context.Context, user.User, int64, R) (T, error),
) operationExecutor {
	return func(ctx context.Context, caller user.User, input ExecuteInput) (any, error) {
		id, err := operationID(input)
		if err != nil {
			return nil, err
		}
		request, err := decodeBody[R](input.Body)
		if err != nil {
			return nil, err
		}
		return fn(ctx, caller, id, request)
	}
}

func update[R any](message string, fn func(context.Context, user.User, int64, R) error) operationExecutor {
	return func(ctx context.Context, caller user.User, input ExecuteInput) (any, error) {
		id, err := operationID(input)
		if err != nil {
			return nil, err
		}
		request, err := decodeBody[R](input.Body)
		if err != nil {
			return nil, err
		}
		if err := fn(ctx, caller, id, request); err != nil {
			return nil, err
		}
		return rest.MessageResponse{Message: message}, nil
	}
}

func remove(fn func(context.Context, user.User, int64) error) operationExecutor {
	return func(ctx context.Context, caller user.User, input ExecuteInput) (any, error) {
		id, err := operationID(input)
		if err != nil {
			return nil, err
		}
		if err := fn(ctx, caller, id); err != nil {
			return nil, err
		}
		return map[string]any{"result": nil}, nil
	}
}

func cancelJob(fn func(context.Context, user.User, int64) error) operationExecutor {
	return func(ctx context.Context, caller user.User, input ExecuteInput) (any, error) {
		id, err := operationID(input)
		if err != nil {
			return nil, err
		}
		if err := fn(ctx, caller, id); err != nil {
			return nil, err
		}
		return rest.MessageResponse{Message: fmt.Sprintf("job %d cancelled", id)}, nil
	}
}
