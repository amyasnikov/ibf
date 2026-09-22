package customfilter

import (
	"encoding/json"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
)

type CustomFilterType string

const BlockCustomFilterType CustomFilterType = "block"

type CustomFilter struct {
	ID             int64
	Type           CustomFilterType
	BoundTo        int64
	Name           string
	BelongsToOwner bool
	Weight         uint16
	Filters        json.RawMessage
}

func (f CustomFilter) Validate() error {
	errs := meta.NewEntityValidationError("CustomFilter")
	switch f.Type {
	case BlockCustomFilterType:
		if f.BoundTo <= 0 {
			errs.AddError(meta.NewFieldError("bound_to", "must be greater than 0"))
		}
	default:
		errs.AddError(meta.NewFieldError("type", "must be block"))
	}
	errs.AddError(meta.ValidateFieldLength("name", f.Name, 1, 40))
	if f.BelongsToOwner && f.Weight > 999 {
		errs.AddError(meta.NewFieldError("weight", "weight value for owner filters must be between 0 and 999"))
	}
	if !f.BelongsToOwner && (f.Weight < 1000 || f.Weight > 1999) {
		errs.AddError(meta.NewFieldError("weight", "weight value for non-owner filters must be between 1000 and 1999"))
	}
	var filters map[string]json.RawMessage
	if json.Unmarshal(f.Filters, &filters) != nil || len(filters) == 0 {
		errs.AddError(meta.NewFieldError("filters", "must be a non-empty JSON object"))
	}
	return errs.Err()
}
