package filevalidation

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/dop251/goja"
)

type GojaBackend struct {
	Timeout time.Duration
}

func (b GojaBackend) Validate(code string) error {
	vm, stop := b.newRuntime()
	defer stop()
	_, err := b.extractValidateFunc(vm, code)
	return err
}

func (b GojaBackend) ValidateValues(
	ctx context.Context,
	code string,
	validationContext ValidationContext,
	blk *BlockRepr,
) error {
	vm, stop := b.newRuntime()
	defer stop()
	vm.SetFieldNameMapper(goja.TagFieldNameMapper("json", true))
	validate, err := b.extractValidateFunc(vm, code)
	if err != nil {
		return err
	}

	contextValue, err := b.validationContextValue(ctx, vm, validationContext)
	if err != nil {
		return err
	}
	blockValue := vm.ToValue(blk)

	result, err := validate(goja.Undefined(), blockValue, contextValue)
	if err != nil {
		return validationExecutionError(err)
	}
	if blk == nil || blk.Values == nil {
		return errors.New("cannot persist block or block.values mutation to nil")
	}
	return validationResultError(result)
}

func (b GojaBackend) extractValidateFunc(vm *goja.Runtime, code string) (goja.Callable, error) {
	if _, err := vm.RunString(code); err != nil {
		return nil, fmt.Errorf("invalid javascript: %w", err)
	}
	validate, ok := goja.AssertFunction(vm.Get("validate"))
	if !ok {
		return nil, errors.New("validator must define validate(block, context) function")
	}
	return validate, nil
}

func (b GojaBackend) validationContextValue(
	ctx context.Context,
	vm *goja.Runtime,
	validationContext ValidationContext,
) (goja.Value, error) {
	contextValue := vm.NewObject()
	if err := contextValue.Set("userContext", validationContext.UserContext); err != nil {
		return nil, err
	}
	client, err := b.clientObject(ctx, vm, validationContext)
	if err != nil {
		return nil, err
	}
	if err := contextValue.Set("client", client); err != nil {
		return nil, err
	}
	return contextValue, nil
}

func (b GojaBackend) clientObject(
	ctx context.Context,
	vm *goja.Runtime,
	validationContext ValidationContext,
) (*goja.Object, error) {
	client := vm.NewObject()
	if err := client.Set("get", func(pathValue goja.Value, queryValue goja.Value) (goja.Value, error) {
		if validationContext.client == nil {
			return nil, errors.New("validation API client is not configured")
		}

		path, err := exportClientPath(pathValue)
		if err != nil {
			return nil, err
		}
		query, err := exportClientQuery(vm, queryValue)
		if err != nil {
			return nil, err
		}
		return vm.ToValue(validationContext.client.Get(ctx, path, query)), nil
	}); err != nil {
		return nil, err
	}
	return client, nil
}

func exportClientPath(value goja.Value) (string, error) {
	if value == nil {
		return "", errors.New("context.client.get path is required")
	}
	if goja.IsUndefined(value) || goja.IsNull(value) {
		return "", errors.New("context.client.get path is required")
	}
	path, ok := value.Export().(string)
	if !ok || path == "" {
		return "", errors.New("context.client.get path must be a non-empty string")
	}
	return path, nil
}

func exportClientQuery(vm *goja.Runtime, value goja.Value) (map[string]any, error) {
	if value == nil {
		return map[string]any{}, nil
	}
	if goja.IsUndefined(value) || goja.IsNull(value) {
		return map[string]any{}, nil
	}

	var query map[string]any
	if err := vm.ExportTo(value, &query); err != nil {
		return nil, fmt.Errorf("context.client.get query must be an object: %w", err)
	}
	if query == nil {
		return map[string]any{}, nil
	}
	return query, nil
}

func validationExecutionError(err error) error {
	if ex, ok := errors.AsType[*goja.Exception](err); ok {
		if unwrapped := ex.Unwrap(); unwrapped != nil {
			return fmt.Errorf("validation failed: %w", unwrapped)
		}
	}
	return fmt.Errorf("validation failed: %w", err)
}

func (b GojaBackend) newRuntime() (*goja.Runtime, func()) {
	timeout := b.Timeout
	if timeout == 0 {
		timeout = time.Second
	}

	vm := goja.New()
	timer := time.AfterFunc(timeout, func() {
		vm.Interrupt("validator execution timed out")
	})
	return vm, func() {
		timer.Stop()
	}
}

func validationResultError(result goja.Value) error {
	if result == nil || !result.ToBoolean() {
		return nil
	}
	return errors.New(result.String())
}
