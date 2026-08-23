package provider

import (
	"encoding/json"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/utils"
)

var EmptyProviderSchema = ProviderSchema{
	Provider: nil,
}

const SecretSchemaAttribute = "x-secret"

type ProviderSchema struct {
	Provider json.RawMessage `json:"provider,omitempty"`
}

// IsEmpty reports whether the provider config schema payload is unset.
func (s ProviderSchema) IsEmpty() bool {
	return len(s.Provider) == 0
}

func (s ProviderSchema) ValidateProvider(data json.RawMessage) ([]meta.SchemaError, error) {
	return utils.ValidateAgainstSchema(s.Provider, data)
}
