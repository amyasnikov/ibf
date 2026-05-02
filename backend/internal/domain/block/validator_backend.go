package block

import (
	"encoding/json"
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

	if _, err := vm.RunString(code); err != nil {
		return fmt.Errorf("invalid javascript: %w", err)
	}
	if _, ok := goja.AssertFunction(vm.Get("validate")); !ok {
		return errors.New("validator must define validate(values, context) function")
	}
	return nil
}

func (b GojaBackend) ValidateValues(code string, context *ValidationContext, values map[string]any) error {
	vm, stop := b.newRuntime()
	defer stop()

	if _, err := vm.RunString(code); err != nil {
		return fmt.Errorf("invalid javascript: %w", err)
	}
	validate, ok := goja.AssertFunction(vm.Get("validate"))
	if !ok {
		return errors.New("validator must define validate(values, context) function")
	}

	contextData, err := validationContextData(context)
	if err != nil {
		return fmt.Errorf("invalid validation context: %w", err)
	}
	contextValue := vm.ToValue(contextData)
	valuesValue, err := vmValueFromJSON(vm, values)
	if err != nil {
		return fmt.Errorf("invalid values: %w", err)
	}

	result, err := validate(goja.Undefined(), valuesValue, contextValue)
	if err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}
	if err := updateUserContext(context, contextData); err != nil {
		return fmt.Errorf("invalid validation context mutation: %w", err)
	}
	return validationResultError(result)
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

func vmValueFromJSON(vm *goja.Runtime, value any) (goja.Value, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	return vmValueFromRawJSON(vm, raw)
}

func vmValueFromRawJSON(vm *goja.Runtime, raw json.RawMessage) (goja.Value, error) {
	if len(raw) == 0 {
		return goja.Null(), nil
	}

	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		return nil, err
	}
	return vm.ToValue(value), nil
}

func validationContextData(context *ValidationContext) (map[string]any, error) {
	if context == nil {
		return nil, nil
	}

	userContext, err := jsonMap(context.UserContext)
	if err != nil {
		return nil, err
	}
	relatedProviders, err := jsonValue(context.RelatedProviders)
	if err != nil {
		return nil, err
	}
	relatedBlocks, err := jsonValue(context.RelatedBlocks)
	if err != nil {
		return nil, err
	}

	return map[string]any{
		"userContext":      userContext,
		"relatedProviders": relatedProviders,
		"relatedBlocks":    relatedBlocks,
	}, nil
}

func jsonMap(value map[string]any) (map[string]any, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}

	var result map[string]any
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil, err
	}
	return result, nil
}

func jsonValue(value any) (any, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}

	var result any
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil, err
	}
	return result, nil
}

func updateUserContext(context *ValidationContext, data map[string]any) error {
	if context == nil {
		return nil
	}

	userContext, ok := data["userContext"]
	if !ok {
		return nil
	}

	raw, err := json.Marshal(userContext)
	if err != nil {
		return fmt.Errorf("failed to marshal UserContext after validation: %w", err)
	}
	var value map[string]any
	if err := json.Unmarshal(raw, &value); err != nil {
		return err
	}
	context.UserContext = value
	return nil
}

func validationResultError(result goja.Value) error {
	if result == nil || !result.ToBoolean() {
		return nil
	}
	return errors.New(result.String())
}
