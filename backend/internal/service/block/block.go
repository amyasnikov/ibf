package block

import (
	"context"
	"errors"
	"fmt"
	"slices"

	mapset "github.com/deckarep/golang-set/v2"

	domainblock "github.com/amyasnikov/infrabuf/internal/domain/block"
	domaininfra "github.com/amyasnikov/infrabuf/internal/domain/infra"
	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	"github.com/amyasnikov/infrabuf/internal/domain/savedfilter"
	"github.com/amyasnikov/infrabuf/internal/domain/user"
	"github.com/amyasnikov/infrabuf/internal/ports/api"
	"github.com/amyasnikov/infrabuf/internal/ports/repository"
	"github.com/amyasnikov/infrabuf/internal/service"
	serviceaudit "github.com/amyasnikov/infrabuf/internal/service/audit"
	"github.com/amyasnikov/infrabuf/internal/service/authz"
	"github.com/amyasnikov/infrabuf/internal/service/joblock"
)

type BlockService struct {
	withUoW          withBlockUoW
	withUoWTX        withBlockUoW
	authorizer       blockAuthorizer
	apiClientFactory func(infraID, scopeID int64, queryLimit int) api.APIClient
	clientQueryLimit int
}

func NewBlockService(
	withReadUoW, withWriteUoW withBlockUoW,
	authorizer blockAuthorizer,
	apiClientFactory func(infraID, scopeID int64, queryLimit int) api.APIClient,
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

func (s *BlockService) resolveSavedFilter(
	ctx context.Context, uow BlockUoW, qset repository.QueryOptionSet, scopeID int64,
) error {
	filterID := qset.SavedFilterID()
	if filterID == 0 {
		return nil
	}
	filter, err := uow.SavedFilterRepo().GetByID(ctx, filterID)
	if errors.Is(err, repository.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if filter.Obj.BoundTo != scopeID || filter.Obj.Type != savedfilter.BlockSavedFilterType {
		return nil // ignore inapropriate filter
	}
	qset.Update(filter.Obj.Filters)
	return nil
}

func (s *BlockService) List(
	ctx context.Context,
	caller user.User,
	scopeID int64,
	qset repository.QueryOptionSet,
) (res service.ListContainer[BlockBrief], e error) {
	e = s.withUoW(ctx, func(uow BlockUoW) error {
		var err error
		if err := s.authorizer.RequireScopeConsumer(
			ctx,
			uow.PermissionRepo(),
			caller,
			domaininfra.InfraScope{ID: scopeID},
		); err != nil {
			return err
		}
		if err := s.resolveSavedFilter(ctx, uow, qset, scopeID); err != nil {
			return err
		}
		opts, err := qset.QueryOptions()
		if err != nil {
			return err
		}
		res, err = s.list(ctx, uow, append(opts, repository.WithScopeID(scopeID))...)
		return err
	})
	return res, e
}

func (s *BlockService) ListByTemplate(
	ctx context.Context,
	caller user.User,
	templateID int64,
	qset repository.QueryOptionSet,
) (res service.ListContainer[BlockBrief], e error) {
	opts, err := qset.QueryOptions()
	if err != nil {
		return res, err
	}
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
		res, err = s.list(ctx, uow, append(opts, repository.WithBlockTemplateID(templateID))...)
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
		if err := s.authorizer.RequireScopeConsumer(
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
	scopeID int64,
	request BlockCreateRequest,
) (res BlockCreateResponse, e error) {
	e = s.withUoWTX(ctx, func(uow BlockUoW) error {
		scope, err := uow.InfraScopeRepo().GetByID(ctx, scopeID)
		if err != nil {
			return err
		}
		if err := s.authorizeManage(ctx, uow, caller, scope.Obj, request.OwnerManaged); err != nil {
			return err
		}
		if err := joblock.RejectInfraScopeLocked(ctx, uow.InfraScopeRepo(), uow.JobRepo(), scopeID); err != nil {
			return err
		}
		tmpl, err := uow.BlockTemplateRepo().GetByID(ctx, request.BlockTemplateID)
		if err != nil {
			return err
		}
		if err := s.validateInfraMatch(tmpl.GetLink("Infra").ID, scope.Obj.Infra.ID); err != nil {
			return err
		}
		blk := domainblock.Block{
			Name:         request.Name,
			Template:     tmpl.Obj,
			Scope:        scopeLinkFromInfraScope(scope.Obj),
			Values:       request.Values,
			Status:       domainblock.BlockStatusNew,
			OwnerManaged: request.OwnerManaged,
		}
		if err := s.validate(ctx, uow, scope.Obj.Infra.ID, &blk); err != nil {
			return err
		}
		item, err := uow.BlockRepo().Create(ctx, scopeID, blk)
		if err != nil {
			return err
		}
		res = BlockCreateResponse{
			ID:   item.Obj.ID,
			Name: item.Obj.Name,
		}
		recorder, err := serviceaudit.NewScopeRecorder(ctx, uow, caller, item.Obj.Scope.AsEntityLink())
		if err != nil {
			return err
		}
		return recorder.Created(ctx, item.Obj)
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
		if err := s.authorizeManage(ctx, uow, caller, item.Obj, item.Obj.OwnerManaged); err != nil {
			return err
		}

		blk := item.Obj
		if err := s.updateBlock(ctx, uow, &blk, request); err != nil {
			return err
		}
		recorder, err := serviceaudit.NewScopeRecorder(ctx, uow, caller, blk.Scope.AsEntityLink())
		if err != nil {
			return err
		}
		return recorder.Updated(ctx, item.Obj, blk)
	})
}

func (s *BlockService) updateBlock(
	ctx context.Context, uow BlockUoW, blk *domainblock.Block, request BlockUpdateRequest,
) error {
	previousStatus := blk.Status
	changes := []repository.BlockField{}
	if request.Name != nil && *request.Name != blk.Name {
		blk.Name = *request.Name
		changes = append(changes, repository.BlockFieldName)
	}
	if request.Values != nil {
		if changed := blk.UpdateValues(*request.Values); changed {
			changes = append(changes, repository.BlockFieldValues)
		}
	}
	if len(changes) == 0 {
		return meta.NewEntityValErrorGeneral("Block", "no changes to update")
	}
	if err := joblock.RejectInfraScopeLocked(ctx, uow.InfraScopeRepo(), uow.JobRepo(), blk.Scope.ID); err != nil {
		return err
	}
	scope, err := uow.InfraScopeRepo().GetByID(ctx, blk.Scope.ID)
	if err != nil {
		return err
	}
	blk.Scope = scopeLinkFromInfraScope(scope.Obj)
	if err := s.validate(ctx, uow, scope.Obj.Infra.ID, blk); err != nil {
		return err
	}
	if previousStatus == domainblock.BlockStatusApplied {
		blk.Status = domainblock.BlockStatusChanged
		changes = append(changes, repository.BlockFieldStatus)
	}
	return uow.BlockRepo().Update(ctx, scope.Obj.ID, *blk, changes...)
}

func (s *BlockService) Delete(ctx context.Context, caller user.User, id int64) error {
	return s.withUoWTX(ctx, func(uow BlockUoW) error {
		item, err := uow.BlockRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := s.authorizeManage(ctx, uow, caller, item.Obj, item.Obj.OwnerManaged); err != nil {
			return err
		}
		if err := joblock.RejectInfraScopeLocked(
			ctx,
			uow.InfraScopeRepo(),
			uow.JobRepo(),
			item.Obj.Scope.ID,
		); err != nil {
			return err
		}
		preview, err := service.GetDeletePreview(ctx, uow.BlockRepo(), item.Obj)
		if err != nil {
			return err
		}
		recorder, err := serviceaudit.NewScopeRecorder(ctx, uow, caller, item.Obj.Scope.AsEntityLink())
		if err != nil {
			return err
		}
		if err := recorder.Deleted(ctx, item.Obj, preview); err != nil {
			return err
		}
		return uow.BlockRepo().Delete(ctx, id)
	})
}

func (s *BlockService) authorizeManage(
	ctx context.Context, uow BlockUoW, caller user.User, entity authz.Entity, ownerManaged bool,
) error {
	if ownerManaged {
		return s.authorizer.RequireOwner(ctx, uow.PermissionRepo(), caller, entity)
	}
	return s.authorizer.RequireScopeConsumer(ctx, uow.PermissionRepo(), caller, entity)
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
		if err := s.authorizer.RequireScopeConsumer(
			ctx,
			uow.PermissionRepo(),
			caller,
			item.Obj,
		); err != nil {
			return err
		}
		res, err = service.GetDeletePreview(ctx, uow.BlockRepo(), item.Obj)
		return err
	})
	return res, e
}

func (s *BlockService) list(
	ctx context.Context,
	uow BlockUoW,
	opts ...repository.QueryOption,
) (service.ListContainer[BlockBrief], error) {
	count, err := uow.BlockRepo().Count(ctx, opts...)
	if err != nil {
		return service.ListContainer[BlockBrief]{}, err
	}
	list, err := uow.BlockRepo().GetList(ctx, opts...)
	if err != nil {
		return service.ListContainer[BlockBrief]{}, err
	}
	return service.NewListContainer(count, list.Page, list.PageSize, mapBlocks(list.Items)), nil
}

func (s *BlockService) validateInfraMatch(templateInfraID, scopeInfraID int64) error {
	if templateInfraID != scopeInfraID {
		return meta.NewEntityValErrorField(
			"Block",
			"block_template",
			"block template does not belong to scope infra",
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
		apiClient := s.apiClientFactory(infraID, blk.Scope.ID, s.clientQueryLimit)
		blk.Template.SetValidationAPIClient(apiClient)
	}
	if err := blk.ValidateAfter(ctx); err != nil {
		return err
	}
	if err := s.checkOwnerManagedRelations(ctx, uow, blk); err != nil {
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
		repository.WithScopeID(blk.Scope.ID),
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
			schemaErrors = append(schemaErrors, meta.NewSchemaError(fmt.Sprintf(
				"%s not found under the parent %s (%d): %v",
				entity,
				parentEntity,
				parentID,
				ids,
			)))
		}
	}
	checkMissing(blockIDs, existingBlockIDs, "blocks", "scope", blk.Scope.ID)
	checkMissing(providerIDs, existingProviderIDs, "providers", "infra", infraID)
	if len(schemaErrors) > 0 {
		return meta.NewFieldSchemaError("values", schemaErrors).AsValidationError("Block")
	}
	return nil
}

func (s *BlockService) checkOwnerManagedRelations(
	ctx context.Context, uow BlockUoW, blk *domainblock.Block,
) error {
	if !blk.OwnerManaged {
		return nil
	}
	blockIDs := mapset.NewSet[int64]()
	for relation := range blk.GetBoundRelationFields() {
		if relation.Field.GetType() == domainblock.FieldTypeBlock && relation.Value != nil {
			blockIDs.Add(relation.ValueOrDefaultInt64())
		}
	}
	if blockIDs.Cardinality() == 0 {
		return nil
	}
	managedIDs, err := uow.BlockRepo().Exist(
		ctx, blockIDs, repository.WithScopeID(blk.Scope.ID), repository.WithEqFilter("owner_managed", true),
	)
	if err != nil {
		return err
	}
	if missing := blockIDs.Difference(managedIDs); missing.Cardinality() > 0 {
		ids := missing.ToSlice()
		slices.Sort(ids)
		return meta.NewFieldSchemaError("values", []meta.SchemaError{
			meta.NewSchemaError(
				fmt.Sprintf("owner-managed blocks can only depend on owner-managed blocks in the same scope: %v", ids),
			),
		}).AsValidationError("Block")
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
	circularIDs, err := uow.BlockRepo().FindCircularDependencies(ctx, blk.Scope.ID, blk.ID, blockIDs)
	if err != nil {
		return err
	}
	if circularIDs.Cardinality() == 0 {
		return nil
	}
	ids := circularIDs.ToSlice()
	slices.Sort(ids)
	return meta.NewFieldSchemaError("values", []meta.SchemaError{
		meta.NewSchemaError(fmt.Sprintf("circular dependency detected through blocks: %v", ids)),
	}).AsValidationError("Block")
}

func mapBlocks(items []meta.WithMeta[domainblock.Block]) []BlockBrief {
	res := make([]BlockBrief, 0, len(items))
	for _, item := range items {
		res = append(res, mapBlockBrief(item))
	}
	return res
}

func mapBlockBrief(item meta.WithMeta[domainblock.Block]) BlockBrief {
	return BlockBrief{
		OwnerManaged:  item.Obj.OwnerManaged,
		ID:            item.Obj.ID,
		Name:          item.Obj.Name,
		Scope:         item.Obj.Scope.AsLink(),
		BlockTemplate: item.Obj.Template.AsLink(),
		Status:        item.Obj.Status,
		CreatedAt:     item.CreatedAt,
		UpdatedAt:     item.UpdatedAt,
	}
}

func mapBlock(item meta.WithMeta[domainblock.Block]) Block {
	return Block{
		BlockBrief:     mapBlockBrief(item),
		Values:         item.Obj.GetSafeValues(),
		DefinedSecrets: item.Obj.GetDefinedSecrets(),
	}
}

func scopeLinkFromInfraScope(scope domaininfra.InfraScope) domainblock.ScopeLink {
	return domainblock.ScopeLink{
		ID:            scope.ID,
		Name:          scope.Name,
		Deduplicator:  scope.Deduplicator,
		DedupIsSuffix: scope.Infra.DedupIsSuffix,
	}
}
