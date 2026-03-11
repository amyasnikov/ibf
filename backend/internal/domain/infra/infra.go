package infra

import "github.com/amyasnikov/iacinator/internal/domain/meta"

type InfraType string

const (
	InfraTypeTerraform InfraType = "terraform"
)

type Infra struct {
	ID            int64
	Name          string
	Description   string
	Type          InfraType
	DedupIsSuffix bool
}

func (i Infra) GetID() int64             { return i.ID }
func (i Infra) GetType() meta.EntityType { return meta.EntityTypeInfra }

func (i *Infra) Validate() error {
	errs := meta.NewEntityValidationError("Infra")
	errs.AddError(meta.ValidateFieldLength("name", i.Name, 1, 255))
	if i.Type != InfraTypeTerraform {
		errs.AddError(meta.NewFieldError("type", "only terraform is supported"))
	}
	return errs.Err()
}
