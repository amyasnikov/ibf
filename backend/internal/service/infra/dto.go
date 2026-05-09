package infra

import (
	"bytes"
	"encoding/json"
	"time"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
)

type InfraCreateRequest struct {
	TeamID        int64  `json:"team"            binding:"required,gt=0"`
	Name          string `json:"name"            binding:"required"`
	Description   string `json:"description"`
	Executable    string `json:"executable"      binding:"required"`
	Type          string `json:"type"            binding:"required"`
	DedupIsSuffix bool   `json:"dedup_is_suffix"`
	DedupLength   int    `json:"dedup_length"    binding:"required"`
}

type InfraCreateResponse struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type InfraUpdateRequest struct {
	TeamID        *int64  `json:"team"            binding:"omitempty,gt=0"`
	Name          *string `json:"name"`
	Description   *string `json:"description"`
	Executable    *string `json:"executable"`
	Type          *string `json:"type"`
	DedupIsSuffix *bool   `json:"dedup_is_suffix"`
	DedupLength   *int    `json:"dedup_length"`
}

type Infra struct {
	ID            int64     `json:"id"`
	Team          meta.Link `json:"team"`
	Name          string    `json:"name"`
	Description   *string   `json:"description,omitempty"`
	Executable    *string   `json:"executable,omitempty"`
	Type          string    `json:"type"`
	DedupIsSuffix bool      `json:"dedup_is_suffix"`
	DedupLength   int       `json:"dedup_length"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type InfraTenantCreateRequest struct {
	InfraID      int64  `json:"infra"        binding:"required,gt=0"`
	Name         string `json:"name"         binding:"required"`
	Deduplicator string `json:"deduplicator" binding:"required"`
	GrantedToID  *int64 `json:"granted_to"   binding:"omitempty,gt=0"`
}

type InfraTenantCreateResponse struct {
	ID    int64     `json:"id"`
	Infra meta.Link `json:"infra"`
	Name  string    `json:"name"`
}

type InfraTenantUpdateRequest struct {
	Name         *string       `json:"name"`
	Deduplicator *string       `json:"deduplicator"`
	GrantedTo    optionalInt64 `json:"granted_to"`
}

type InfraTenant struct {
	ID           int64     `json:"id"`
	Infra        meta.Link `json:"infra"`
	GrantedTo    meta.Link `json:"granted_to"`
	Name         string    `json:"name"`
	Deduplicator string    `json:"deduplicator"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type optionalInt64 struct {
	set   bool
	value *int64
}

func (o *optionalInt64) UnmarshalJSON(data []byte) error {
	o.set = true
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		o.value = nil
		return nil
	}
	var value int64
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	o.value = &value
	return nil
}

func (o optionalInt64) isSet() bool {
	return o.set
}

func (o optionalInt64) valuePtr() *int64 {
	return o.value
}
