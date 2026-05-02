package block

import (
	"fmt"
	"time"

	"github.com/amyasnikov/iacinator/internal/domain/datasource"
)

type ValidatorType string

const (
	ValidatorTypeJS ValidatorType = "javascript"
)

const DefaultJSValidatorTimeout = 1 * time.Second

type ValidationBackend interface {
	Validate(code string) error
	ValidateValues(code string, context ValidationContext, values map[string]any) error
}

type Validator struct {
	Type    ValidatorType
	File    datasource.DataFile
	Context ValidationContext
	backend ValidationBackend
}

func NewValidator(vType ValidatorType, file datasource.DataFile, context ValidationContext) (*Validator, error) {
	switch vType {
	case ValidatorTypeJS:
		return NewJSValidator(file, context, DefaultJSValidatorTimeout), nil
	default:
		return nil, fmt.Errorf("unknown validator type: %s", vType)
	}
}

func NewJSValidator(file datasource.DataFile, context ValidationContext, timeout time.Duration) *Validator {
	return &Validator{
		Type:    ValidatorTypeJS,
		File:    file,
		Context: context,
		backend: GojaBackend{Timeout: timeout},
	}
}

func (v Validator) ValidateCode() error {
	code := string(v.File.Data)
	if err := v.backend.Validate(code); err != nil {
		return err
	}
	return nil
}

func (v *Validator) validateValues(values map[string]any) error {
	code := string(v.File.Data)
	if err := v.backend.ValidateValues(code, v.Context, values); err != nil {
		return err
	}
	return nil
}
