package block

import (
	"encoding/json"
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
	ValidateValues(code string, context *ValidationContext, values json.RawMessage) error
}

type Validator struct {
	Type    ValidatorType
	File    datasource.DataFile
	Context json.RawMessage
	backend ValidationBackend
}

func NewValidator(vType ValidatorType, file datasource.DataFile, context json.RawMessage) (*Validator, error) {
	switch vType {
	case ValidatorTypeJS:
		return NewJSValidator(file, context, DefaultJSValidatorTimeout), nil
	default:
		return nil, fmt.Errorf("unknown validator type: %s", vType)
	}
}

func (v *Validator) ValidateCode() error {
	code := string(v.File.Data)
	if err := v.backend.Validate(code); err != nil {
		return err
	}
	return nil
}
