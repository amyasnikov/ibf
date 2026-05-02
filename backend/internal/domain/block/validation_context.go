package block

import (
	"github.com/amyasnikov/iacinator/internal/domain/provider"
)

type ValidationContext struct {
	UserContext      map[string]any
	RelatedProviders map[int64]provider.Provider
	RelatedBlocks    map[int64]Block
}
