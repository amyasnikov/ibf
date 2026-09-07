package team

import (
	"crypto/md5"
	"encoding/base64"
	"fmt"
	"regexp"
	"time"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/gosimple/slug"
)

var shortNameRegexp = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]*$`)

type Team struct {
	ID        int64
	ShortName string
	FullName  string
	IdentitySource user.IdentitySource
	ExternalID string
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
	errs.AddError(t.validateShortName())
	errs.AddError(meta.ValidateFieldLength("full_name", t.FullName, 1, 255))
	return errs.Err()
}

func (t *Team) validateShortName() error {
	min, max := t.shortNameLimits()
	if err := meta.ValidateFieldLength("short_name", t.ShortName, min, max); err != nil {
		return err
	}
	if t.ShortName != "" && !shortNameRegexp.MatchString(t.ShortName) {
		return meta.NewFieldError(
			"short_name",
			"must start with a letter and contain only ASCII letters, digits, underscores and dashes",
		)
	}
	return nil
}

func (t *Team) shortNameLimits() (int, int) {
	return 1, 50
}

// slugify name so that it complies with short_name constraints
func (t *Team) ConvertToShortName(name string) {
	shortName := []rune(slug.Make(name))
	minL, maxL := t.shortNameLimits()
	if minL <= len(shortName) && len(shortName) <= maxL {
		t.ShortName = string(shortName)
		return	
	}
	digest := md5.Sum([]byte(name + time.Now().String()))
	suffix := base64.StdEncoding.EncodeToString(digest[:5])[:5]
	if len(shortName) < minL {
		t.ShortName = suffix
		return
	}
	t.ShortName = fmt.Sprintf("%s-%s", string(shortName[:min(maxL-6, len(shortName))]), suffix)
}
