package block

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/dop251/goja"

	"github.com/amyasnikov/iacinator/internal/domain/datasource"
)

type GojaBakend struct {
	Timeout time.Duration
}

func NewJSValidator(file datasource.DataFile, context json.RawMessage, timeout time.Duration) *Validator {
	return &Validator{
		Type:    ValidatorTypeJS,
		File:    file,
		Context: context,
		backend: GojaBakend{Timeout: timeout},
	}
}

func (b GojaBakend) Validate(code string) error {
	vm, stop := b.newRuntime()
	defer stop()

	if _, err := vm.RunString(code); err != nil {
		return fmt.Errorf("invalid javascript: %w", err)
	}
	if _, ok := goja.AssertFunction(vm.Get("validate")); !ok {
		return errors.New("validator must define validate(context, values) function")
	}
	return nil
}

func (b GojaBakend) ValidateValues(code string, context *ValidationContext, values json.RawMessage) error {
	vm, stop := b.newRuntime()
	defer stop()

	if _, err := vm.RunString(code); err != nil {
		return fmt.Errorf("invalid javascript: %w", err)
	}
	validate, ok := goja.AssertFunction(vm.Get("validate"))
	if !ok {
		return errors.New("validator must define validate(context, values) function")
	}

	contextValue, err := vmValueFromJSON(vm, context)
	if err != nil {
		return fmt.Errorf("invalid validation context: %w", err)
	}
	valuesValue, err := vmValueFromRawJSON(vm, values)
	if err != nil {
		return fmt.Errorf("invalid values: %w", err)
	}

	result, err := validate(goja.Undefined(), contextValue, valuesValue)
	if err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}
	return validationResultError(result)
}

func (b GojaBakend) newRuntime() (*goja.Runtime, func()) {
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

func validationResultError(result goja.Value) error {
	if result == nil || goja.IsUndefined(result) || goja.IsNull(result) {
		return nil
	}

	exported := result.Export()
	switch value := exported.(type) {
	case bool:
		if !value {
			return errors.New("validation returned false")
		}
	case string:
		if value != "" {
			return errors.New(value)
		}
	case error:
		return value
	}

	return nil
}
