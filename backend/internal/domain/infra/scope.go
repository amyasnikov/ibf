package infra

import (
	"encoding/json"
	"fmt"
	"regexp"

	mapset "github.com/deckarep/golang-set/v2"

	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	"github.com/amyasnikov/infrabuf/internal/domain/provider"
)

var scopeNameRegexp = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_-]*$`)

type InfraScope struct {
	ID              int64
	Name            string
	Infra           Infra
	Deduplicator    string
	State           json.RawMessage
	GrantedTo       meta.Link
	DefaultProvider *provider.Provider
	// StateProviderIDs are the providers recorded in State. They must stay configured while State has
	// resources of them, so they are rendered even when no block uses them.
	StateProviderIDs mapset.Set[int64]
	LockedByJob      meta.Link
}

func (t InfraScope) GetID() int64             { return t.ID }
func (t InfraScope) GetName() string          { return t.Name }
func (t InfraScope) GetType() meta.EntityType { return meta.EntityTypeInfraScope }

// Snapshot returns the audit representation of the scope without the machine-managed IaC state.
func (t InfraScope) Snapshot() (any, error) {
	return struct {
		Name            string    `json:"name"`
		Infra           meta.Link `json:"infra"`
		Deduplicator    string    `json:"deduplicator"`
		GrantedTo       meta.Link `json:"granted_to"`
		DefaultProvider meta.Link `json:"default_provider"`
	}{
		Name:            t.Name,
		Infra:           t.Infra.AsLink(),
		Deduplicator:    t.Deduplicator,
		GrantedTo:       t.GrantedTo,
		DefaultProvider: t.defaultProviderLink(),
	}, nil
}

func (t InfraScope) defaultProviderLink() meta.Link {
	if t.DefaultProvider == nil {
		return meta.EmptyLink
	}
	return t.DefaultProvider.AsLink()
}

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
