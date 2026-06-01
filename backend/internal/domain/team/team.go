package team

import (
	"regexp"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
)

var shortNameRegexp = regexp.MustCompile(`^[A-Z]+$`)

type Team struct {
	ID        int64
	ShortName string
	FullName  string
}

func (t Team) GetID() int64             { return t.ID }
func (t Team) GetName() string          { return t.ShortName }
func (t Team) GetType() meta.EntityType { return meta.EntityTypeTeam }

func (t Team) AsLink() meta.Link {
	if t.ID == 0 {
		return meta.EmptyLink
	}
	return meta.Link{ID: t.ID, Name: t.ShortName}
}

func (t *Team) Validate() error {
	errs := meta.NewEntityValidationError("Team")
	errs.AddError(meta.ValidateFieldLength("short_name", t.ShortName, 1, 8))
	if t.ShortName != "" && !shortNameRegexp.MatchString(t.ShortName) {
		errs.AddError(meta.NewFieldError("short_name", "must contain only uppercase English letters"))
	}
	errs.AddError(meta.ValidateFieldLength("full_name", t.FullName, 1, 255))
	return errs.Err()
}
