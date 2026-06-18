package infra

import (
	"encoding/json"
	"fmt"
	"regexp"

	"github.com/amyasnikov/iacinator/internal/domain/block"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/domain/provider"
)

var tenantNameRegexp = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_-]*$`)

type InfraTenant struct {
	ID              int64
	Name            string
	Infra           Infra
	Deduplicator    string
	State           json.RawMessage
	DefaultProvider *provider.Provider
	Blocks          []block.Block
}

func (t InfraTenant) GetID() int64             { return t.ID }
func (t InfraTenant) GetType() meta.EntityType { return meta.EntityTypeInfraTenant }

func (t *InfraTenant) Validate() error {
	errs := meta.NewEntityValidationError("InfraTenant")
	errs.AddError(t.validateName())
	errs.AddError(t.validateDeduplicator())
	return errs.Err()
}

func (t *InfraTenant) validateName() error {
	if err := meta.ValidateFieldLength("name", t.Name, 1, 255); err != nil {
		return err
	}
	if !tenantNameRegexp.MatchString(t.Name) {
		return meta.NewFieldError(
			"name",
			"must start with a letter or underscore; then letters, digits, underscores or hyphens",
		)
	}
	return nil
}

func (t *InfraTenant) validateDeduplicator() error {
	if len(t.Deduplicator) != t.Infra.DedupLength {
		return meta.NewFieldError(
			"deduplicator",
			fmt.Sprintf("must be %d characters", t.Infra.DedupLength),
		)
	}
	return nil
}
