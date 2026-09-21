package customfilter

import (
	"encoding/json"
	"time"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
)

type CreateRequest struct {
	Name           string          `json:"name"             binding:"required"`
	BelongsToOwner *bool           `json:"belongs_to_owner" binding:"required"`
	Weight         *uint16         `json:"weight"           binding:"required"`
	Filters        json.RawMessage `json:"filters"          binding:"required" swaggertype:"object"`
}

type UpdateRequest struct {
	Name           *string          `json:"name"`
	BelongsToOwner *bool            `json:"belongs_to_owner"`
	Weight         *uint16          `json:"weight"`
	Filters        *json.RawMessage `json:"filters" swaggertype:"object"`
}

type CreateResponse struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type CustomFilter struct {
	ID             int64           `json:"id"`
	Scope          meta.Link       `json:"scope"`
	Name           string          `json:"name"`
	BelongsToOwner bool            `json:"belongs_to_owner"`
	Weight         uint16          `json:"weight"`
	Filters        json.RawMessage `json:"filters" swaggertype:"object"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
}
