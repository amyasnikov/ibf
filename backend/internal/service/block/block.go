package block

import (
	"context"
	"fmt"
	"reflect"
	"slices"

	mapset "github.com/deckarep/golang-set/v2"

	domainblock "github.com/amyasnikov/iacinator/internal/domain/block"
	domaininfra "github.com/amyasnikov/iacinator/internal/domain/infra"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	"github.com/amyasnikov/iacinator/internal/ports/api"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/internal/service"
	"github.com/amyasnikov/iacinator/internal/service/joblock"
)

type BlockService struct {
	withUoW          withBlockUoW
	withUoWTX        withBlockUoW
	authorizer       blockAuthorizer
	apiClientFactory func(infraID, tenantID int64, queryLimit int) api.APIClient
	clientQueryLimit int
}

func NewBlockService(
	withReadUoW, withWriteUoW withBlockUoW,
	authorizer blockAuthorizer,
	apiClientFactory func(infraID, tenantID int64, queryLimit int) api.APIClient,
	clientQueryLimit int,
) *BlockService {
	return &BlockService{
		withUoW:          withReadUoW,
		withUoWTX:        withWriteUoW,
		authorizer:       authorizer,
		apiClientFactory: apiClientFactory,
		clientQueryLimit: clientQueryLimit,
	}
}

func (s *BlockService) List(
	ctx context.Context,
	caller user.User,
	tenantID int64,
	opts ...repository.QueryOption,
) (res service.ListContainer[Block], e error) {
	e = s.withUoW(ctx, func(uow BlockUoW) error {
		if err := s.authorizer.RequireTenantGrantee(
			ctx,
			uow.PermissionRepo(),
			caller,
			domaininfra.InfraTenant{ID: tenantID},
		); err != nil {
			return err
		}
		var err error
		res, err = s.list(ctx, uow, append([]repository.QueryOption{repository.WithTenantID(tenantID)}, opts...)...)
		return err
	})
	return res, e
}

func (s *BlockService) ListByTemplate(
	ctx context.Context,
	caller user.User,
	templateID int64,
	opts ...repository.QueryOption,
) (res service.ListContainer[Block], e error) {
	e = s.withUoW(ctx, func(uow BlockUoW) error {
		tmpl, err := uow.BlockTemplateRepo().GetByID(ctx, templateID)
		if err != nil {
			return err
		}
		if err := s.authorizer.RequireOwner(
			ctx,
			uow.PermissionRepo(),
			caller,
			tmpl.Obj,
		); err != nil {
			return err
		}
		res, err = s.list(
			ctx,
			uow,
			append([]repository.QueryOption{repository.WithBlockTemplateID(templateID)}, opts...)...)
		return err
	})
	return res, e
}

func (s *BlockService) GetByID(
	ctx context.Context,
	caller user.User,
	id int64,
) (res Block, e error) {
	e = s.withUoW(ctx, func(uow BlockUoW) error {
		item, err := uow.BlockRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := s.authorizer.RequireTenantGrantee(
			ctx,
			uow.PermissionRepo(),
			caller,
			item.Obj,
		); err != nil {
			return err
		}
		res = mapBlock(item)
		return nil
	})
	return res, e
}

func (s *BlockService) Create(
	ctx context.Context,
	caller user.User,
	tenantID int64,
	request BlockCreateRequest,
) (res BlockCreateResponse, e error) {
	e = s.withUoWTX(ctx, func(uow BlockUoW) error {
		tenant, err := uow.InfraTenantRepo().GetByID(ctx, tenantID)
		if err != nil {
			return err
		}
		if err := s.authorizer.RequireTenantGrantee(
			ctx,
			uow.PermissionRepo(),
			caller,
			tenant.Obj,
		); err != nil {
			return err
		}
		if err := rejectLockedTenant(ctx, uow.InfraTenantRepo(), uow.JobRepo(), tenantID); err != nil {
			return err
		}
		tmpl, err := uow.BlockTemplateRepo().GetByID(ctx, request.BlockTemplateID)
		if err != nil {
			return err
		}
		if err := s.validateInfraMatch(tmpl.GetLink("Infra").ID, tenant.Obj.Infra.ID); err != nil {
			return err
		}
		blk := domainblock.Block{
			Name:     request.Name,
			Template: tmpl.Obj,
			Tenant:   tenantLinkFromInfraTenant(tenant.Obj),
			Values:   request.Values,
			Status:   domainblock.BlockStatusNew,
		}
		if err := s.validate(ctx, uow, tenant.Obj.Infra.ID, &blk); err != nil {
			return err
		}
		item, err := uow.BlockRepo().Create(ctx, tenantID, blk)
		if err != nil {
			return err
		}
		res = BlockCreateResponse{
			ID:   item.Obj.ID,
			Name: item.Obj.Name,
		}
		return nil
	})
	return res, e
}

func (s *BlockService) Update(
	ctx context.Context,
	caller user.User,
	id int64,
	request BlockUpdateRequest,
) error {
	return s.withUoWTX(ctx, func(uow BlockUoW) error {
		item, err := uow.BlockRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := s.authorizer.RequireTenantGrantee(
			ctx,
			uow.PermissionRepo(),
			caller,
			item.Obj,
		); err != nil {
			return err
		}

		blk := item.Obj
		previousStatus := blk.Status
		changes := []repository.BlockField{}
		if request.Name != nil && *request.Name != blk.Name {
			blk.Name = *request.Name
			changes = append(changes, repository.BlockFieldName)
		}
		if request.Values != nil && !reflect.DeepEqual(*request.Values, blk.Values) {
			blk.Values = *request.Values
			changes = append(changes, repository.BlockFieldValues)
		}
		if len(changes) == 0 {
			return meta.NewEntityValErrorGeneral("Block", "no changes to update")
		}

		if err := rejectLockedTenant(ctx, uow.InfraTenantRepo(), uow.JobRepo(), blk.Tenant.ID); err != nil {
			return err
		}
		tenant, err := uow.InfraTenantRepo().GetByID(ctx, blk.Tenant.ID)
		if err != nil {
			return err
		}
		blk.Tenant = tenantLinkFromInfraTenant(tenant.Obj)
		if err := s.validate(ctx, uow, tenant.Obj.Infra.ID, &blk); err != nil {
			return err
		}
		if blk.RequiresValidation != item.Obj.RequiresValidation {
			changes = append(changes, repository.BlockFieldRequiresValidation)
		}
		if previousStatus == domainblock.BlockStatusApplied {
			blk.Status = domainblock.BlockStatusChanged
			changes = append(changes, repository.BlockFieldStatus)
		}
		return uow.BlockRepo().Update(ctx, tenant.Obj.ID, blk, changes...)
	})
}

func (s *BlockService) Delete(ctx context.Context, caller user.User, id int64) error {
	return s.withUoWTX(ctx, func(uow BlockUoW) error {
		item, err := uow.BlockRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := s.authorizer.RequireTenantGrantee(
			ctx,
			uow.PermissionRepo(),
			caller,
			item.Obj,
		); err != nil {
			return err
		}
		if err := rejectLockedTenant(ctx, uow.InfraTenantRepo(), uow.JobRepo(), item.Obj.Tenant.ID); err != nil {
			return err
		}
		return uow.BlockRepo().Delete(ctx, id)
	})
}

func (s *BlockService) DeletePreview(
	ctx context.Context,
	caller user.User,
	id int64,
) (res meta.DeletePreview, e error) {
	e = s.withUoW(ctx, func(uow BlockUoW) error {
		item, err := uow.BlockRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := s.authorizer.RequireTenantGrantee(
			ctx,
			uow.PermissionRepo(),
			caller,
			item.Obj,
		); err != nil {
			return err
		}
		impact, err := uow.BlockRepo().GetDeletePreview(ctx, id)
		if err != nil {
			return err
		}
		res = meta.NewDeletePreview(
			meta.DeletePreviewTarget{
				Entity: meta.EntityTypeBlock,
				ID:     item.Obj.ID,
				Name:   item.Obj.Name,
			},
			impact,
		)
		return nil
	})
	return res, e
}

func rejectLockedTenant(
	ctx context.Context,
	repo repository.InfraTenantRepository,
	jobRepo repository.JobRepository,
	tenantID int64,
) error {
	item, err := repo.GetByID(ctx, tenantID)
	if err != nil {
		return err
	}
	return joblock.RejectIfLocked(
		ctx,
		meta.EntityTypeInfraTenant,
		tenantID,
		joblock.LockedByJobIDPtr(item.GetLink("LockedBy")),
		jobRepo,
	)
}

func (s *BlockService) list(
	ctx context.Context,
	uow BlockUoW,
	opts ...repository.QueryOption,
) (service.ListContainer[Block], error) {
	count, err := uow.BlockRepo().Count(ctx, opts...)
	if err != nil {
		return service.ListContainer[Block]{}, err
	}
	list, err := uow.BlockRepo().GetList(ctx, opts...)
	if err != nil {
		return service.ListContainer[Block]{}, err
	}
	return service.NewListContainer(count, list.Page, list.PageSize, mapBlocks(list.Items)), nil
}

func (s *BlockService) validateInfraMatch(templateInfraID, tenantInfraID int64) error {
	if templateInfraID != tenantInfraID {
		return meta.NewEntityValErrorField(
			"Block",
			"block_template",
			"block template does not belong to tenant infra",
		)
	}
	return nil
}

func (s *BlockService) validate(ctx context.Context, uow BlockUoW, infraID int64, blk *domainblock.Block) error {
	if err := blk.Validate(); err != nil {
		return err
	}
	if err := s.checkRelationsExist(ctx, uow, infraID, blk); err != nil {
		return err
	}
	if blk.Template.Validator != nil {
		apiClient := s.apiClientFactory(infraID, blk.Tenant.ID, s.clientQueryLimit)
		blk.Template.SetValidationAPIClient(apiClient)
	}
	if err := blk.ValidateAfter(ctx); err != nil {
		return err
	}
	if err := s.checkCircularDependencies(ctx, uow, blk); err != nil {
		return err
	}
	return nil
}

func (s *BlockService) checkRelationsExist(
	ctx context.Context,
	uow BlockUoW,
	infraID int64,
	blk *domainblock.Block,
) error {
	providerIDs := mapset.NewSet[int64]()
	blockIDs := mapset.NewSet[int64]()
	for relation := range blk.GetBoundRelationFields() {
		if relation.Value == nil {
			continue
		}
		switch relation.Field.GetType() {
		case domainblock.FieldTypeBlock:
			blockIDs.Add(relation.ValueOrDefaultInt64())
		case domainblock.FieldTypeProvider:
			providerIDs.Add(relation.ValueOrDefaultInt64())
		}
	}
	existingBlockIDs, err := uow.BlockRepo().Exist(
		ctx,
		blockIDs,
		repository.WithTenantID(blk.Tenant.ID),
	)
	if err != nil {
		return err
	}
	existingProviderIDs, err := uow.ProviderRepo().Exist(
		ctx,
		providerIDs,
		repository.WithInfraID(infraID),
	)
	if err != nil {
		return err
	}
	schemaErrors := []meta.SchemaError{}
	checkMissing := func(
		newIDs mapset.Set[int64],
		existingIDs mapset.Set[int64],
		entity string,
		parentEntity string,
		parentID int64,
	) {
		if missing := newIDs.Difference(existingIDs); missing.Cardinality() > 0 {
			ids := missing.ToSlice()
			slices.Sort(ids)
			schemaErrors = append(schemaErrors, meta.SchemaError{
				Message: fmt.Sprintf(
					"%s not found under the parent %s (%d): %v",
					entity,
					parentEntity,
					parentID,
					ids,
				),
				Path: "$",
			})
		}
	}
	checkMissing(blockIDs, existingBlockIDs, "blocks", "tenant", blk.Tenant.ID)
	checkMissing(providerIDs, existingProviderIDs, "providers", "infra", infraID)
	if len(schemaErrors) > 0 {
		return meta.NewFieldSchemaError("values", schemaErrors).AsValidationError("Block")
	}
	return nil
}

func (s *BlockService) checkCircularDependencies(
	ctx context.Context,
	uow BlockUoW,
	blk *domainblock.Block,
) error {
	if blk.ID <= 0 {
		return nil
	}
	blockIDs := mapset.NewSet[int64]()
	for relation := range blk.GetBoundRelationFields() {
		if relation.ValueOrDefault() == nil || relation.Field.GetType() != domainblock.FieldTypeBlock {
			continue
		}
		blockIDs.Add(relation.ValueOrDefaultInt64())
	}
	if blockIDs.Cardinality() == 0 {
		return nil
	}
	circularIDs, err := uow.BlockRepo().FindCircularDependencies(ctx, blk.Tenant.ID, blk.ID, blockIDs)
	if err != nil {
		return err
	}
	if circularIDs.Cardinality() == 0 {
		return nil
	}
	ids := circularIDs.ToSlice()
	slices.Sort(ids)
	return meta.NewFieldSchemaError("values", []meta.SchemaError{
		{
			Message: fmt.Sprintf("circular dependency detected through blocks: %v", ids),
			Path:    "$",
		},
	}).AsValidationError("Block")
}

func mapBlocks(items []meta.WithMeta[domainblock.Block]) []Block {
	res := make([]Block, 0, len(items))
	for _, item := range items {
		res = append(res, mapBlock(item))
	}
	return res
}

func mapBlock(item meta.WithMeta[domainblock.Block]) Block {
	return Block{
		ID:                 item.Obj.ID,
		Name:               item.Obj.Name,
		Tenant:             item.Obj.Tenant.AsLink(),
		BlockTemplate:      item.Obj.Template.AsLink(),
		Values:             item.Obj.Values,
		Status:             item.Obj.Status,
		RequiresValidation: item.Obj.RequiresValidation,
		CreatedAt:          item.CreatedAt,
		UpdatedAt:          item.UpdatedAt,
	}
}

func tenantLinkFromInfraTenant(tenant domaininfra.InfraTenant) domainblock.TenantLink {
	return domainblock.TenantLink{
		ID:            tenant.ID,
		Name:          tenant.Name,
		Deduplicator:  tenant.Deduplicator,
		DedupIsSuffix: tenant.Infra.DedupIsSuffix,
	}
}
