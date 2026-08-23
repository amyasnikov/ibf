package block

import (
	"github.com/amyasnikov/iacinator/internal/domain/filevalidation"
)

func newBlockRepr(blk Block) filevalidation.BlockRepr {
	return filevalidation.BlockRepr{
		ID:       blk.ID,
		Name:     blk.Name,
		Template: blk.Template.AsLink(),
		Scope:    blk.Scope.AsLink(),
		Values:   blk.Values,
	}
}
