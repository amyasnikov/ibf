package infra

import (
	"encoding/json"
	"fmt"
	"regexp"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/domain/provider"
)

var scopeNameRegexp = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_-]*$`)

type InfraScope struct {
	ID              int64
	Name            string
	Infra           Infra
	Deduplicator    string
	State           json.RawMessage
	DefaultProvider *provider.Provider
	LockedByJob     meta.Link
}

func (t InfraScope) GetID() int64             { return t.ID }
func (t InfraScope) GetType() meta.EntityType { return meta.EntityTypeInfraScope }

func (t *InfraScope) Validate() error {
	errs := meta.NewEntityValidationError("InfraScope")
	errs.AddError(t.validateName())
	errs.AddError(t.validateDeduplicator())
	return errs.Err()
}

func (t *InfraScope) validateName() error {
	if err := meta.ValidateFieldLength("name", t.Name, 1, 255); err != nil {
		return err
	}
	if !scopeNameRegexp.MatchString(t.Name) {
		return meta.NewFieldError(
			"name",
			"must start with a letter or underscore; then letters, digits, underscores or hyphens",
		)
	}
	return nil
}

func (t *InfraScope) validateDeduplicator() error {
	if len(t.Deduplicator) != t.Infra.DedupLength {
		return meta.NewFieldError(
			"deduplicator",
			fmt.Sprintf("must be %d characters", t.Infra.DedupLength),
		)
	}
	return nil
}
