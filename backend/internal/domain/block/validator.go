package block

import (
	"context"
	"fmt"
	"time"

	"github.com/amyasnikov/iacinator/internal/domain/datasource"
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

type Validator interface {
	ValidateValues(ctx context.Context, blk *Block) error
	ValidateCode() error
	GetType() ValidatorType
	GetDataSource() datasource.GenericDataSource
	GetPath() string
	GetContext() ValidationContext
	Warning() error
	SetAPIClient(client api.APIClient)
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
	validationContext ValidationContext,
) (*FileValidator, error) {
	v := &FileValidator{
		vType:      ValidatorTypeJS,
		dataSource: source,
		file:       file,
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
	code := string(v.file.Data)
	return v.backend.Validate(code)
}

func (v FileValidator) ValidateValues(ctx context.Context, blk *Block) error {
	code := string(v.file.Data)
	repr := newBlockRepr(*blk)

	if err := v.backend.ValidateValues(ctx, code, v.context, repr); err != nil {
		return err
	}
	// Name and Values are allowed to change in the validator's code
	blk.Name = repr.Name
	blk.Values = repr.Values
	return nil
}

func (v *FileValidator) SetAPIClient(client api.APIClient) {
	v.context.client = client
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
	validationContext ValidationContext,
) (*MissingFileValidator, error) {
	if !vType.IsValid() {
		return nil, fmt.Errorf("unknown validator type: %s", vType)
	}
	return &MissingFileValidator{
		vType:      vType,
		dataSource: source,
		path:       path,
		context:    validationContext,
	}, nil
}

func (v MissingFileValidator) genErr() error {
	return fmt.Errorf("data source %q does not have validator file %q", v.dataSource.Name, v.path)
}

func (v MissingFileValidator) ValidateCode() error                          { return nil }
func (v MissingFileValidator) ValidateValues(context.Context, *Block) error { return v.genErr() }
func (v MissingFileValidator) GetType() ValidatorType                       { return v.vType }
func (v MissingFileValidator) GetDataSource() datasource.GenericDataSource  { return v.dataSource }
func (v MissingFileValidator) GetPath() string                              { return v.path }
func (v MissingFileValidator) GetContext() ValidationContext                { return v.context }
func (v MissingFileValidator) Warning() error                               { return v.genErr() }
func (v MissingFileValidator) SetAPIClient(api.APIClient)                   {}
