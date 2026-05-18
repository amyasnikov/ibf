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

type validationBackend interface {
	Validate(code string) error
	ValidateValues(code string, context ValidationContext, values map[string]any) error
}

type Validator interface {
	ValidateValues(values map[string]any) error
	ValidateCode() error
	GetType() ValidatorType
	GetDataSource() datasource.GenericDataSource
	GetPath() string
	GetContext() ValidationContext
	Warning() error
}

// file-based validator

type FileValidator struct {
	vType      ValidatorType
	dataSource datasource.GenericDataSource
	file       datasource.DataFile
	context    ValidationContext
	backend    validationBackend
}

func NewValidator(
	vType ValidatorType,
	source datasource.GenericDataSource,
	file datasource.DataFile,
	context ValidationContext,
) (*FileValidator, error) {
	switch vType {
	case ValidatorTypeJS:
		return NewJSValidator(source, file, context, DefaultJSValidatorTimeout), nil
	default:
		return nil, fmt.Errorf("unknown validator type: %s", vType)
	}
}

func NewJSValidator(
	source datasource.GenericDataSource,
	file datasource.DataFile,
	context ValidationContext,
	timeout time.Duration,
) *FileValidator {
	return &FileValidator{
		vType:      ValidatorTypeJS,
		dataSource: source,
		file:       file,
		context:    context,
		backend:    GojaBackend{Timeout: timeout},
	}
}

func (v FileValidator) ValidateCode() error {
	code := string(v.file.Data)
	return v.backend.Validate(code)
}

func (v FileValidator) ValidateValues(values map[string]any) error {
	code := string(v.file.Data)
	return v.backend.ValidateValues(code, v.context, values)
}

func (v FileValidator) GetType() ValidatorType                      { return v.vType }
func (v FileValidator) GetDataSource() datasource.GenericDataSource { return v.dataSource }
func (v FileValidator) GetPath() string                             { return v.file.Path }
func (v FileValidator) GetContext() ValidationContext               { return v.context }
func (v FileValidator) Warning() error                              { return nil }

// file-missing validator

type MissingFileValidator struct {
	vType      ValidatorType
	dataSource datasource.GenericDataSource
	path       string
	context    ValidationContext
}

func NewMissingFileValidator(
	vType ValidatorType,
	source datasource.GenericDataSource,
	path string,
	context ValidationContext,
) (*MissingFileValidator, error) {
	switch vType {
	case ValidatorTypeJS:
		return &MissingFileValidator{
			vType:      vType,
			dataSource: source,
			path:       path,
			context:    context,
		}, nil
	default:
		return nil, fmt.Errorf("unknown validator type: %s", vType)
	}
}

func (v MissingFileValidator) genErr() error {
	return fmt.Errorf("data source %q does not have validator file %q", v.dataSource.Name, v.path)
}

func (v MissingFileValidator) ValidateCode() error                         { return nil }
func (v MissingFileValidator) ValidateValues(values map[string]any) error  { return v.genErr() }
func (v MissingFileValidator) GetType() ValidatorType                      { return v.vType }
func (v MissingFileValidator) GetDataSource() datasource.GenericDataSource { return v.dataSource }
func (v MissingFileValidator) GetPath() string                             { return v.path }
func (v MissingFileValidator) GetContext() ValidationContext               { return v.context }
func (v MissingFileValidator) Warning() error                              { return v.genErr() }
