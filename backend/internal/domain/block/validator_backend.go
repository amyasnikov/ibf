package block

import (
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

func (b GojaBackend) ValidateValues(code string, context ValidationContext, values map[string]any) error {
	vm, stop := b.newRuntime()
	defer stop()
	vm.SetFieldNameMapper(goja.UncapFieldNameMapper())

	if _, err := vm.RunString(code); err != nil {
		return fmt.Errorf("invalid javascript: %w", err)
	}
	validate, ok := goja.AssertFunction(vm.Get("validate"))
	if !ok {
		return errors.New("validator must define validate(values, context) function")
	}

	contextValue := vm.ToValue(context)
	valuesData := values
	if valuesData == nil {
		valuesData = map[string]any{}
	}
	valuesValue := vm.ToValue(valuesData)

	result, err := validate(goja.Undefined(), valuesValue, contextValue)
	if err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}
	if values == nil && len(valuesData) > 0 {
		return errors.New("cannot persist values mutations to nil map")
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

func validationResultError(result goja.Value) error {
	if result == nil || !result.ToBoolean() {
		return nil
	}
	return errors.New(result.String())
}
