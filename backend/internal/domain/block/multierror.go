package block

import (
	"strings"

	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	"github.com/amyasnikov/infrabuf/internal/utils"
)

type multiSchemaError struct {
	errors []meta.SchemaError
}

func (e multiSchemaError) Error() string {
	messages := utils.ConvertSlice(e.errors, func(err meta.SchemaError) (string, bool) {
		return err.Error(), true
	})
	return strings.Join(messages, "; ")
}
