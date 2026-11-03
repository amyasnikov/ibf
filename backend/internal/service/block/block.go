package block

import (
	"context"
	"errors"
	"fmt"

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
	apiClientFactory func(infraID int64, queryLimit int) api.APIClient
	clientQueryLimit int
}

func NewBlockService(
	withReadUoW, withWriteUoW withBlockUoW,
	authorizer blockAuthorizer,
	apiClientFactory func(infraID int64, queryLimit int) api.APIClient,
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

// resolveSavedFilter merges the saved filter criteria into qset and limits the result to the filter's scope.
// Filters that are missing, of another type or bound to a scope outside the infra are ignored.
func (s *BlockService) resolveSavedFilter(
	ctx context.Context, uow BlockUoW, qset repository.QueryOptionSet, infraID int64,
) ([]repository.QueryOption, error) {
	filterID := qset.SavedFilterID()
	if filterID == 0 {
		return nil, nil
	}
	filter, err := uow.SavedFilterRepo().GetByID(ctx, filterID)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if filter.Obj.Type != savedfilter.BlockSavedFilterType {
		return nil, nil
	}
	scope, err := uow.InfraScopeRepo().GetByID(ctx, filter.Obj.BoundTo)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if scope.Obj.Infra.ID != infraID {
		return nil, nil
	}
	qset.Update(filter.Obj.Filters)
	return []repository.QueryOption{repository.WithScopeID(filter.Obj.BoundTo)}, nil
}

func (s *BlockService) List(
	ctx context.Context,
	caller user.User,
	infraID int64,
	qset repository.QueryOptionSet,
) (res service.ListContainer[BlockBrief], e error) {
	e = s.withUoW(ctx, func(uow BlockUoW) error {
		if err := s.authorizer.RequireAnyConsumer(
			ctx,
			uow.PermissionRepo(),
			caller,
			domaininfra.Infra{ID: infraID},
		); err != nil {
			return err
		}
		filterOpts, err := s.resolveSavedFilter(ctx, uow, qset, infraID)
		if err != nil {
			return err
		}
		opts, err := qset.QueryOptions()
		if err != nil {
			return err
		}
		opts = append(opts, filterOpts...)
		res, err = s.list(ctx, uow, append(opts, repository.WithInfraID(infraID))...)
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
		if err := s.authorizer.RequireAnyConsumer(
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
	request BlockCreateRequest,
) (res BlockCreateResponse, e error) {
	scopeID := request.ScopeID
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
		apiClient := s.apiClientFactory(infraID, s.clientQueryLimit)
		blk.Template.SetValidationAPIClient(apiClient)
	}
	if err := blk.ValidateAfter(ctx); err != nil {
		return err
	}
	if err := s.checkRelationKinds(ctx, uow, infraID, blk); err != nil {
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
	existingBlockIDs, err := uow.BlockRepo().Exist(
		ctx, relationIDs(blk, domainblock.FieldTypeBlock), repository.WithScopeID(blk.Scope.ID),
	)
	if err != nil {
		return err
	}
	existingProviderIDs, err := uow.ProviderRepo().Exist(
		ctx, relationIDs(blk, domainblock.FieldTypeProvider), repository.WithInfraID(infraID),
	)
	if err != nil {
		return err
	}
	return relationFieldErrors(blk, func(relation domainblock.BoundField[domainblock.RelationField], id int64) string {
		switch relation.Field.GetType() {
		case domainblock.FieldTypeBlock:
			if !existingBlockIDs.Contains(id) {
				return fmt.Sprintf("block %d not found in scope %d", id, blk.Scope.ID)
			}
		case domainblock.FieldTypeProvider:
			if !existingProviderIDs.Contains(id) {
				return fmt.Sprintf("provider %d not found in infra %d", id, infraID)
			}
		}
		return ""
	})
}

// relationKind identifies the type a relation field requires: a block template for block fields or a provider type
// for provider fields.
type relationKind struct {
	fieldType  domainblock.FieldType
	relationID int64
}

func relationKindOf(field domainblock.RelationField) relationKind {
	return relationKind{fieldType: field.GetType(), relationID: field.GetRelationID()}
}

// checkRelationKinds ensures every related block is in the block's scope and uses the block template declared by its
// field, and every related provider is in the infra and has the provider type declared by its field. It runs after
// the template validator, which may change block values.
func (s *BlockService) checkRelationKinds(
	ctx context.Context, uow BlockUoW, infraID int64, blk *domainblock.Block,
) error {
	idsByKind := map[relationKind]mapset.Set[int64]{}
	for relation := range blk.GetBoundRelationFields() {
		if relation.Value == nil {
			continue
		}
		kind := relationKindOf(relation.Field)
		if idsByKind[kind] == nil {
			idsByKind[kind] = mapset.NewSet[int64]()
		}
		idsByKind[kind].Add(relation.ValueOrDefaultInt64())
	}
	matchingByKind := make(map[relationKind]mapset.Set[int64], len(idsByKind))
	for kind, ids := range idsByKind {
		matching, err := existMatchingRelationKind(ctx, uow, infraID, blk.Scope.ID, kind, ids)
		if err != nil {
			return err
		}
		matchingByKind[kind] = matching
	}
	return relationFieldErrors(blk, func(relation domainblock.BoundField[domainblock.RelationField], id int64) string {
		kind := relationKindOf(relation.Field)
		if matchingByKind[kind].Contains(id) {
			return ""
		}
		if kind.fieldType == domainblock.FieldTypeProvider {
			return fmt.Sprintf("provider must have provider type %d", kind.relationID)
		}
		return fmt.Sprintf("block must use block template %d", kind.relationID)
	})
}

func existMatchingRelationKind(
	ctx context.Context, uow BlockUoW, infraID, scopeID int64, kind relationKind, ids mapset.Set[int64],
) (mapset.Set[int64], error) {
	switch kind.fieldType {
	case domainblock.FieldTypeBlock:
		return uow.BlockRepo().Exist(
			ctx, ids, repository.WithScopeID(scopeID), repository.WithBlockTemplateID(kind.relationID),
		)
	case domainblock.FieldTypeProvider:
		return uow.ProviderRepo().Exist(
			ctx, ids, repository.WithInfraID(infraID), repository.WithProviderTypeID(kind.relationID),
		)
	default:
		return nil, fmt.Errorf("unsupported relation field type %q", kind.fieldType)
	}
}

func (s *BlockService) checkOwnerManagedRelations(
	ctx context.Context, uow BlockUoW, blk *domainblock.Block,
) error {
	if !blk.OwnerManaged {
		return nil
	}
	blockIDs := relationIDs(blk, domainblock.FieldTypeBlock)
	if blockIDs.Cardinality() == 0 {
		return nil
	}
	managedIDs, err := uow.BlockRepo().Exist(
		ctx, blockIDs, repository.WithScopeID(blk.Scope.ID), repository.WithEqFilter("owner_managed", true),
	)
	if err != nil {
		return err
	}
	return relationFieldErrors(blk, func(relation domainblock.BoundField[domainblock.RelationField], id int64) string {
		if relation.Field.GetType() != domainblock.FieldTypeBlock || managedIDs.Contains(id) {
			return ""
		}
		return fmt.Sprintf("owner-managed blocks can only depend on owner-managed blocks; block %d is not", id)
	})
}

func (s *BlockService) checkCircularDependencies(
	ctx context.Context,
	uow BlockUoW,
	blk *domainblock.Block,
) error {
	if blk.ID <= 0 {
		return nil
	}
	blockIDs := relationIDs(blk, domainblock.FieldTypeBlock)
	if blockIDs.Cardinality() == 0 {
		return nil
	}
	circularIDs, err := uow.BlockRepo().FindCircularDependencies(ctx, blk.Scope.ID, blk.ID, blockIDs)
	if err != nil {
		return err
	}
	return relationFieldErrors(blk, func(relation domainblock.BoundField[domainblock.RelationField], id int64) string {
		if relation.Field.GetType() != domainblock.FieldTypeBlock || !circularIDs.Contains(id) {
			return ""
		}
		return fmt.Sprintf("circular dependency: block %d already depends on this block", id)
	})
}

// relationIDs returns the IDs set in the block's relation fields of the given type.
func relationIDs(blk *domainblock.Block, fieldType domainblock.FieldType) mapset.Set[int64] {
	ids := mapset.NewSet[int64]()
	for relation := range blk.GetBoundRelationFields() {
		if relation.Value != nil && relation.Field.GetType() == fieldType {
			ids.Add(relation.ValueOrDefaultInt64())
		}
	}
	return ids
}

// relationFieldErrors runs check for every set relation field. check returns an error message for an invalid relation
// or an empty string. Each message is reported at the path of its field, so clients can show it next to that field.
func relationFieldErrors(
	blk *domainblock.Block,
	check func(relation domainblock.BoundField[domainblock.RelationField], id int64) string,
) error {
	schemaErrors := []meta.SchemaError{}
	for relation := range blk.GetBoundRelationFields() {
		if relation.Value == nil {
			continue
		}
		if message := check(relation, relation.ValueOrDefaultInt64()); message != "" {
			schemaErrors = append(schemaErrors, meta.NewSchemaError(message, meta.KeySegment(relation.Field.GetName())))
		}
	}
	if len(schemaErrors) == 0 {
		return nil
	}
	return meta.NewFieldSchemaError("values", schemaErrors).AsValidationError("Block")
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
		Infra:         item.Obj.Scope.Infra,
		BlockTemplate: item.Obj.Template.AsLink(),
		Status:        item.Obj.Status,
		CreatedAt:     item.CreatedAt,
		UpdatedAt:     item.UpdatedAt,
	}
}

func mapBlock(item meta.WithMeta[domainblock.Block]) Block {
	outputs := item.Obj.Outputs
	if outputs == nil {
		outputs = map[string]any{}
	}
	return Block{
		BlockBrief:     mapBlockBrief(item),
		Values:         item.Obj.GetSafeValues(),
		DefinedSecrets: item.Obj.GetDefinedSecrets(),
		Outputs:        outputs,
	}
}

func scopeLinkFromInfraScope(scope domaininfra.InfraScope) domainblock.ScopeLink {
	return domainblock.ScopeLink{
		ID:           scope.ID,
		Name:         scope.Name,
		Deduplicator: scope.Deduplicator,
		Infra:        scope.Infra.AsLink(),
	}
}
