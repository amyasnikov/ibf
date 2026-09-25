package customfilter

import (
	"time"

	domaincustomfilter "github.com/amyasnikov/iacinator/internal/domain/customfilter"
)

type CreateRequest struct {
	Type           domaincustomfilter.CustomFilterType `json:"type"             binding:"required"`
	BoundTo        int64                               `json:"bound_to"`
	Name           string                              `json:"name"             binding:"required"`
	BelongsToOwner bool                                `json:"belongs_to_owner"`
	Weight         uint16                              `json:"weight"`
	Filters        map[string]any                      `json:"filters"          binding:"required" swaggertype:"object"`
}

type UpdateRequest struct {
	Name           *string         `json:"name"`
	BelongsToOwner *bool           `json:"belongs_to_owner"`
	Weight         *uint16         `json:"weight"`
	Filters        *map[string]any `json:"filters" swaggertype:"object"`
}

type CreateResponse struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type CustomFilter struct {
	ID             int64                               `json:"id"`
	Type           domaincustomfilter.CustomFilterType `json:"type"`
	BoundTo        int64                               `json:"bound_to"`
	Name           string                              `json:"name"`
	BelongsToOwner bool                                `json:"belongs_to_owner"`
	Weight         uint16                              `json:"weight"`
	Filters        map[string]any                      `json:"filters" swaggertype:"object"`
	CreatedAt      time.Time                           `json:"created_at"`
	UpdatedAt      time.Time                           `json:"updated_at"`
}
