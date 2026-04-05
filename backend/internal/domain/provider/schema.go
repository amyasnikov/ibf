package provider

import (
	"encoding/json"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/utils"
)

var EmptyProviderSchema = ProviderSchema{
	Provider:  nil,
	Resources: nil,
}

type ProviderSchema struct {
	Provider  json.RawMessage            `json:"provider,omitempty"`
	Resources map[string]json.RawMessage `json:"resources,omitempty"`
}

// IsEmpty reports whether both provider and resource schema payloads are unset.
func (s ProviderSchema) IsEmpty() bool {
	if len(s.Provider) > 0 {
		return false
	}
	if s.Resources == nil {
		return true
	}
	return len(s.Resources) == 0
}

func (s ProviderSchema) ValidateProvider(data json.RawMessage) ([]meta.SchemaError, error) {
	return utils.ValidateAgainstSchema(s.Provider, data)
}

func (s ProviderSchema) ValidateResource(name string, data json.RawMessage) ([]meta.SchemaError, error) {
	return utils.ValidateAgainstSchema(s.Resources[name], data)
}
