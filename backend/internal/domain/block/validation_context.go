package block

import (
	"github.com/amyasnikov/iacinator/internal/domain/provider"
)

type ValidationContext struct {
	UserContext      map[string]any              `json:"userContext"`
	RelatedProviders map[int64]provider.Provider `json:"relatedProviders"`
	RelatedBlocks    map[int64]Block             `json:"relatedBlocks"`
}
