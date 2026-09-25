package savedfilter

import "github.com/amyasnikov/iacinator/internal/domain/meta"

type SavedFilterType string

const BlockSavedFilterType SavedFilterType = "block"

type SavedFilter struct {
	ID             int64
	Type           SavedFilterType
	BoundTo        int64
	Name           string
	BelongsToOwner bool
	Weight         uint16
	Filters        map[string]any
}

func (f SavedFilter) Validate() error {
	errs := meta.NewEntityValidationError("SavedFilter")
	switch f.Type {
	case BlockSavedFilterType:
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
	if len(f.Filters) == 0 {
		errs.AddError(meta.NewFieldError("filters", "must be a non-empty JSON object"))
	}
	return errs.Err()
}
