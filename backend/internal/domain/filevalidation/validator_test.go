package filevalidation

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
)

type fakeValidationBackend struct {
	err error
}

func (b fakeValidationBackend) Validate(string) error {
	return b.err
}

func (b fakeValidationBackend) ValidateValues(
	ctx context.Context,
	code string,
	validationContext ValidationContext,
	blk *BlockRepr,
) error {
	return nil
}

func newTestFileValidator(err error) *FileValidator {
	return &FileValidator{
		vType: ValidatorTypeJS,
		dataSource: meta.Link{
			ID:   2,
			Name: "validators",
		},
		path: "validate.js",
		data: []byte("function validate() { return true }"),
		backend: fakeValidationBackend{
			err: err,
		},
	}
}

func TestFileValidatorValidateCode(t *testing.T) {
	t.Parallel()

	t.Run("valid", func(t *testing.T) {
		t.Parallel()
		assert.NoError(t, newTestFileValidator(nil).ValidateCode())
	})

	t.Run("invalid", func(t *testing.T) {
		t.Parallel()
		err := newTestFileValidator(errors.New("bad validator")).ValidateCode()
		assert.ErrorContains(t, err, "bad validator")
	})
}

func TestMissingFileValidator(t *testing.T) {
	t.Parallel()

	validator, err := NewMissingFileValidator(
		ValidatorTypeJS,
		meta.Link{ID: 2, Name: "validators"},
		"validate.js",
		ValidationContext{},
	)
	assert.NoError(t, err)

	assert.NoError(t, validator.ValidateCode())
	assert.ErrorContains(
		t,
		validator.ValidateValues(context.Background(), &BlockRepr{}),
		"does not have validator file",
	)
	assert.ErrorContains(t, validator.Warning(), "does not have validator file")
}
