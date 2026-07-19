package filevalidation

import (
	"context"
	"fmt"
	"time"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/ports/api"
)

type ValidatorType string

const (
	ValidatorTypeJS ValidatorType = "javascript"
)

const DefaultJSValidatorTimeout = 1 * time.Second

func (t ValidatorType) IsValid() bool {
	return t == ValidatorTypeJS
}

type validationBackend interface {
	Validate(code string) error
	ValidateValues(ctx context.Context, code string, validationContext ValidationContext, blk *BlockRepr) error
}

type FileValidator struct {
	vType      ValidatorType
	dataSource meta.Link
	path       string
	data       []byte
	context    ValidationContext
	backend    validationBackend
}

func NewFileValidator(
	vType ValidatorType,
	dataSource meta.Link,
	path string,
	data []byte,
	validationContext ValidationContext,
) (*FileValidator, error) {
	v := &FileValidator{
		vType:      vType,
		dataSource: dataSource,
		path:       path,
		data:       data,
		context:    validationContext,
	}
	switch vType {
	case ValidatorTypeJS:
		v.backend = GojaBackend{Timeout: DefaultJSValidatorTimeout}
		return v, nil
	default:
		return nil, fmt.Errorf("unknown validator type: %s", vType)
	}
}

func (v FileValidator) ValidateCode() error {
	return v.backend.Validate(string(v.data))
}

func (v FileValidator) ValidateValues(ctx context.Context, blk *BlockRepr) error {
	return v.backend.ValidateValues(ctx, string(v.data), v.context, blk)
}

func (v *FileValidator) SetAPIClient(client api.APIClient) {
	v.context.client = client
}

func (v FileValidator) GetType() ValidatorType        { return v.vType }
func (v FileValidator) GetDataSource() meta.Link      { return v.dataSource }
func (v FileValidator) GetPath() string               { return v.path }
func (v FileValidator) GetContext() ValidationContext { return v.context }
func (v FileValidator) Warning() error                { return nil }

type MissingFileValidator struct {
	vType      ValidatorType
	dataSource meta.Link
	path       string
	context    ValidationContext
}

func NewMissingFileValidator(
	vType ValidatorType,
	dataSource meta.Link,
	path string,
	validationContext ValidationContext,
) (*MissingFileValidator, error) {
	if !vType.IsValid() {
		return nil, fmt.Errorf("unknown validator type: %s", vType)
	}
	return &MissingFileValidator{
		vType:      vType,
		dataSource: dataSource,
		path:       path,
		context:    validationContext,
	}, nil
}

func (v MissingFileValidator) genErr() error {
	return fmt.Errorf("data source %q does not have validator file %q", v.dataSource.Name, v.path)
}

func (v MissingFileValidator) ValidateCode() error { return nil }

func (v MissingFileValidator) ValidateValues(context.Context, *BlockRepr) error {
	return v.genErr()
}

func (v MissingFileValidator) GetType() ValidatorType        { return v.vType }
func (v MissingFileValidator) GetDataSource() meta.Link      { return v.dataSource }
func (v MissingFileValidator) GetPath() string               { return v.path }
func (v MissingFileValidator) GetContext() ValidationContext { return v.context }
func (v MissingFileValidator) Warning() error                { return v.genErr() }
func (v MissingFileValidator) SetAPIClient(api.APIClient)    {}
