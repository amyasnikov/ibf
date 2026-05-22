package block

import (
	"context"
	"fmt"

	mapset "github.com/deckarep/golang-set/v2"

	domainblock "github.com/amyasnikov/iacinator/internal/domain/block"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
)

type BlockService struct {
	withUoW    WithBlockUoW
	withUoWTX  WithBlockUoW
	authorizer TenantGranteeAuthorizer
}

func (s *BlockService) validate(ctx context.Context, uow BlockUoW, blk *domainblock.Block) error {
	if err := blk.Validate(); err != nil {
		return err
	}
	if err := s.checkRelationsExist(ctx, uow, blk); err != nil {
		return err
	}
	context, err := s.buildValidationContext(ctx, *blk)
	if err != nil {
		return err
	}
	if err := blk.ValidateWithContext(context); err != nil {
		return err
	}
	return nil
}

func (s *BlockService) checkRelationsExist(ctx context.Context, uow BlockUoW, blk *domainblock.Block) error {
	providerIDs := mapset.NewSet[int64]()
	blockIDs := mapset.NewSet[int64]()
	for relation := range blk.GetBoundRelationFields() {
		switch relation.Field.GetType() {
		case domainblock.FieldTypeBlock:
			blockIDs.Add(relation.Value.(int64))
		case domainblock.FieldTypeProvider:
			providerIDs.Add(relation.Value.(int64))
		}
	}
	existingBlockIDs, err := uow.BlockRepo().Exist(ctx, blockIDs)
	if err != nil {
		return err
	}
	existingProviderIDs, err := uow.ProviderRepo().Exist(ctx, blockIDs)
	if err != nil {
		return err
	}
	schemaErrors := []meta.SchemaError{}
	if missing := blockIDs.Difference(existingBlockIDs); missing.Cardinality() > 0 {
		schemaErrors = append(schemaErrors, meta.SchemaError{
			Message: fmt.Sprintf("The following blocks do not exist: %v", missing.ToSlice()),
			Path:    "$",
		})
	}
	if missing := providerIDs.Difference(existingProviderIDs); missing.Cardinality() > 0 {
		schemaErrors = append(schemaErrors, meta.SchemaError{
			Message: fmt.Sprintf("The following providers do not exist: %v", missing.ToSlice()),
			Path:    "$",
		})
	}
	if len(schemaErrors) > 0 {
		return meta.NewFieldSchemaError("values", schemaErrors).AsValidationError("Block")
	}
	return nil
}

func (s *BlockService) buildValidationContext(
	ctx context.Context,
	blk domainblock.Block,
) (domainblock.ValidationContext, error) {
	return domainblock.ValidationContext{}, nil
}
