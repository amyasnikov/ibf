package infra

import (
	"path"
	"strings"

	"github.com/amyasnikov/ibf/internal/domain/meta"
)

type InfraType string

const (
	InfraTypeTerraform InfraType = "terraform"
	InfraTypeOpenTofu  InfraType = "opentofu"
)

type Infra struct {
	ID                     int64
	Name                   string
	Description            string
	Executable             string
	Type                   InfraType
	DedupLength            int
	Team                   meta.Link
	ProviderSyncDataSource meta.Link
	LockedByJob            meta.Link
}

func (i Infra) GetID() int64             { return i.ID }
func (i Infra) GetName() string          { return i.Name }
func (i Infra) GetType() meta.EntityType { return meta.EntityTypeInfra }

func (i Infra) AsLink() meta.Link {
	if i.ID == 0 {
		return meta.EmptyLink
	}
	return meta.Link{ID: i.ID, Name: i.Name}
}

// Snapshot returns the audit representation of the infra.
func (i Infra) Snapshot() (any, error) {
	return struct {
		Name                   string    `json:"name"`
		Description            string    `json:"description"`
		Executable             string    `json:"executable"`
		Type                   InfraType `json:"type"`
		DedupLength            int       `json:"dedup_length"`
		Team                   meta.Link `json:"team"`
		ProviderSyncDataSource meta.Link `json:"provider_sync_data_source,omitzero"`
	}{
		Name:                   i.Name,
		Description:            i.Description,
		Executable:             i.Executable,
		Type:                   i.Type,
		DedupLength:            i.DedupLength,
		Team:                   i.Team,
		ProviderSyncDataSource: i.ProviderSyncDataSource,
	}, nil
}

func (i *Infra) Validate() error {
	errs := meta.NewEntityValidationError("Infra")
	errs.AddError(meta.ValidateFieldLength("name", i.Name, 1, 255))
	errs.AddError(i.validateExecutable())
	if i.Type != InfraTypeTerraform && i.Type != InfraTypeOpenTofu {
		errs.AddError(meta.NewFieldError("type", "only terraform and opentofu are supported"))
	}
	errs.AddError(i.validateDedupLength())
	return errs.Err()
}

func (i *Infra) validateExecutable() error {
	if err := meta.ValidateFieldLength("executable", i.Executable, 1, 255); err != nil {
		return err
	}
	if strings.Contains(i.Executable, "\\") {
		return meta.NewFieldError("executable", "must be a valid POSIX path")
	}
	cleaned := path.Clean(i.Executable)
	if !strings.HasPrefix(cleaned, "/") {
		return meta.NewFieldError("executable", "must be an absolute POSIX path")
	}
	if cleaned == "/" {
		return meta.NewFieldError("executable", "must point to a binary file")
	}
	if cleaned != i.Executable {
		return meta.NewFieldError("executable", "path must be normalized")
	}
	return nil
}

func (i *Infra) validateDedupLength() error {
	if i.DedupLength < 1 || i.DedupLength > 5 {
		return meta.NewFieldError("dedup_length", "must be between 1 and 5 inclusive")
	}
	return nil
}
