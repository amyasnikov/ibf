package block

import (
	"maps"

	"github.com/amyasnikov/infrabuf/internal/domain/filevalidation"
)

func newBlockRepr(blk Block) filevalidation.BlockRepr {
	return filevalidation.BlockRepr{
		ID:       blk.ID,
		Name:     blk.Name,
		Template: blk.Template.AsLink(),
		Scope:    blk.Scope.AsLink(),
		Infra:    blk.Scope.Infra,
		Values:   maps.Clone(blk.Values),
	}
}
