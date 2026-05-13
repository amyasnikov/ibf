package block

import (
	"context"
	"fmt"

	mapset "github.com/deckarep/golang-set/v2"

	domblock "github.com/amyasnikov/iacinator/internal/domain/block"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/internal/service"
)

type BlockTemplateService struct {
	withUoW    WithBlockTemplateUoW
	withUoWTX  WithBlockTemplateUoW
	authorizer InfraOwnerAuthorizer
}

func NewBlockTemplateService(
	withReadUoW, withWriteUoW WithBlockTemplateUoW,
	authorizer InfraOwnerAuthorizer,
) *BlockTemplateService {
	return &BlockTemplateService{
		withUoW:    withReadUoW,
		withUoWTX:  withWriteUoW,
		authorizer: authorizer,
	}
}

func (s *BlockTemplateService) List(
	ctx context.Context,
	caller user.User,
	infraID int64,
	opts ...repository.QueryOption,
) (service.ListContainer[BlockTemplate], error) {
	panic("not implemented")
}

func (s *BlockTemplateService) GetByID(
	ctx context.Context,
	caller user.User,
	id int64,
) (BlockTemplate, error) {
	panic("not implemented")
}

func (s *BlockTemplateService) Create(
	ctx context.Context,
	caller user.User,
	infraID int64,
	request BlockTemplateCreateRequest,
) (BlockTemplateCreateResponse, error) {
	panic("not implemented")
}

func (s *BlockTemplateService) Update(
	ctx context.Context,
	caller user.User,
	id int64,
	request BlockTemplateUpdateRequest,
) error {
	panic("not implemented")
}

func (s *BlockTemplateService) Delete(ctx context.Context, caller user.User, id int64) error {
	panic("not implemented")
}

func (s *BlockTemplateService) validate(ctx context.Context, t domblock.BlockTemplate) error {
	if err := t.Validate(); err != nil {
		return err
	}
	e := s.withUoW(ctx, func(uow BlockTemplateUoW) error {
		schemaErrors := []meta.SchemaError{}
		fillErrors := func(IDs mapset.Set[int64], entity string) {
			schemaErrors = append(schemaErrors, meta.SchemaError{
				Message: fmt.Sprintf("the following %s do not exist: %v", entity, IDs.ToSlice()),
				Path:    "$",
			})
		}
		providerTypeIDs := mapset.NewSet[int64]()
		blockTemplateIDs := mapset.NewSet[int64]()
		for field := range t.GetRelationFields() {
			switch field.GetType() {
			case domblock.FieldTypeProvider:
				providerTypeIDs.Add(field.GetRelationID())
			case domblock.FieldTypeBlock:
				blockTemplateIDs.Add(field.GetRelationID())
			}
		}
		existingProviderTypeIDs, err := uow.ProviderTypeRepo().Exist(ctx, providerTypeIDs)
		if err != nil {
			return err
		}
		existingBlockTemplateIDs, err := uow.BlockTemplateRepo().Exist(ctx, blockTemplateIDs)
		if err != nil {
			return err
		}

		if missing := providerTypeIDs.Difference(existingProviderTypeIDs); missing.ContainsAny() {
			fillErrors(missing, "provider types")
		}
		if missing := blockTemplateIDs.Difference(existingBlockTemplateIDs); missing.ContainsAny() {
			fillErrors(missing, "block templates")
		}
		if len(schemaErrors) > 0 {
			return meta.NewFieldSchemaError("form_fields", schemaErrors)
		}
		return nil
	})
	return e
}
