package block

import (
	"encoding/json"

	"github.com/amyasnikov/iacinator/internal/domain/provider"
)

type ValidationContext struct {
	UserContext      json.RawMessage
	RelatedProviders map[int64]provider.Provider
	RelatedBlocks    map[int64]Block
}
