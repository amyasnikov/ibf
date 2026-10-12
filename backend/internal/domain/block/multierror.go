package block

import (
	"errors"
	"strings"

	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	"github.com/amyasnikov/infrabuf/internal/utils"
)

type multiSchemaError struct {
	errors []meta.SchemaError
}

func asSchemaErrors(err error) ([]meta.SchemaError, bool) {
	if schemaErr, ok := errors.AsType[meta.SchemaError](err); ok {
		return []meta.SchemaError{schemaErr}, true
	}
	if multiErr, ok := errors.AsType[multiSchemaError](err); ok {
		return multiErr.errors, true
	}
	return nil, false
}

func (e multiSchemaError) Error() string {
	messages := utils.ConvertSlice(e.errors, func(err meta.SchemaError) (string, bool) {
		return err.Error(), true
	})
	return strings.Join(messages, "; ")
}
