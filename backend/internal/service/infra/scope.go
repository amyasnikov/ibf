package infra

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	domainaudit "github.com/amyasnikov/infrabuf/internal/domain/audit"
	domainblock "github.com/amyasnikov/infrabuf/internal/domain/block"
	domaininfra "github.com/amyasnikov/infrabuf/internal/domain/infra"
	domainjob "github.com/amyasnikov/infrabuf/internal/domain/job"
	"github.com/amyasnikov/infrabuf/internal/domain/meta"
	domainprovider "github.com/amyasnikov/infrabuf/internal/domain/provider"
	domainteam "github.com/amyasnikov/infrabuf/internal/domain/team"
	"github.com/amyasnikov/infrabuf/internal/domain/user"
	"github.com/amyasnikov/infrabuf/internal/ports/repository"
	"github.com/amyasnikov/infrabuf/internal/service"
	"github.com/amyasnikov/infrabuf/internal/service/authz"
	"github.com/amyasnikov/infrabuf/internal/service/joblock"
	"github.com/amyasnikov/infrabuf/internal/service/jobs"
)

type InfraScopeService struct {
	withUoW    withInfraScopeUoW
	withUoWTX  withInfraScopeUoW
	authorizer ownerConsumerAuthorizer
}

func NewInfraScopeService(
	withReadUoW, withWriteUoW withInfraScopeUoW,
	authorizer ownerConsumerAuthorizer,
) *InfraScopeService {
	return &InfraScopeService{
		withUoW:    withReadUoW,
		withUoWTX:  withWriteUoW,
		authorizer: authorizer,
	}
}

func (s *InfraScopeService) List(
	ctx context.Context,
	qset repository.QueryOptionSet,
) (res service.ListContainer[InfraScopeBrief], e error) {
	opts, err := qset.QueryOptions()
	if err != nil {
		return res, err
	}
	e = s.withUoW(ctx, func(uow InfraScopeUoW) error {
		count, err := uow.InfraScopeRepo().Count(ctx, opts...)
		if err != nil {
			return err
		}
		list, err := uow.InfraScopeRepo().GetList(ctx, opts...)
		if err != nil {
			return err
		}
		res = service.NewListContainer(count, list.Page, list.PageSize, mapInfraScopes(list.Items))
		return nil
	})
	return res, e
}

func (s *InfraScopeService) GetByID(ctx context.Context, id int64) (res InfraScope, e error) {
	e = s.withUoW(ctx, func(uow InfraScopeUoW) error {
		item, err := uow.InfraScopeRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		res = mapInfraScopeDetail(item)
		return nil
	})
	return res, e
}

func (s *InfraScopeService) Create(
	ctx context.Context,
	caller user.User,
	request InfraScopeCreateRequest,
) (res InfraScopeCreateResponse, e error) {
	e = s.withUoWTX(ctx, func(uow InfraScopeUoW) error {
		infraItem, err := uow.InfraRepo().GetByID(ctx, request.InfraID)
		if err != nil {
			return err
		}
		if err := s.authorizer.RequireOwner(ctx, uow.PermissionRepo(), caller, infraItem.Obj); err != nil {
			return err
		}
		grantedTo, err := getGrantedToTeam(ctx, uow, request.GrantedToID)
		if err != nil {
			return err
		}
		defaultProvider, err := getDefaultProvider(ctx, uow, infraItem.Obj.ID, request.DefaultProviderID)
		if err != nil {
			return err
		}

		t := domaininfra.InfraScope{
			Infra:           infraItem.Obj,
			Name:            request.Name,
			Deduplicator:    request.Deduplicator,
			GrantedTo:       grantedTo.AsLink(),
			DefaultProvider: defaultProvider,
		}
		if err := t.Validate(); err != nil {
			return err
		}
		item, err := uow.InfraScopeRepo().Create(ctx, t)
		if err != nil {
			return err
		}
		res = InfraScopeCreateResponse{
			ID:    item.Obj.ID,
			Infra: item.Obj.Infra.AsLink(),
			Name:  item.Obj.Name,
		}
		changes, err := domainaudit.BuildChanges(meta.EntityTypeInfraScope, item.Obj.ID, nil, item.Obj)
		if err != nil {
			return err
		}
		return recordScopeAudit(ctx, uow, caller, item.Obj, domainaudit.ActionCreate, domainaudit.Diff{
			Changes: changes,
		})
	})
	return res, e
}

func (s *InfraScopeService) Update(
	ctx context.Context,
	caller user.User,
	id int64,
	request InfraScopeUpdateRequest,
) error {
	return s.withUoWTX(ctx, func(uow InfraScopeUoW) error {
		item, err := uow.InfraScopeRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := s.authorizer.RequireOwner(ctx, uow.PermissionRepo(), caller, item.Obj); err != nil {
			return err
		}

		t := item.Obj
		changes := []repository.InfraScopeField{}
		if request.Name != nil && *request.Name != t.Name {
			t.Name = *request.Name
			changes = append(changes, repository.InfraScopeFieldName)
		}
		if request.Deduplicator != nil && *request.Deduplicator != t.Deduplicator {
			t.Deduplicator = *request.Deduplicator
			changes = append(changes, repository.InfraScopeFieldDeduplicator)
		}

		if request.GrantedTo.IsSet() {
			grantedToID := request.GrantedTo.ValuePtr()
			if grantedToID != nil && *grantedToID <= 0 {
				return meta.NewEntityValErrorField("InfraScope", "granted_to", "must be greater than 0")
			}
			grantedTo, err := getGrantedToTeam(ctx, uow, grantedToID)
			if err != nil {
				return err
			}
			if !equalInt64Ptr(grantedToID, linkIDPtr(item.Obj.GrantedTo)) {
				changes = append(changes, repository.InfraScopeFieldGrantedTo)
			}
			t.GrantedTo = grantedTo.AsLink()
		}
		if request.DefaultProvider.IsSet() {
			defaultProviderChanged, err := updateScopeDefaultProvider(
				ctx,
				uow,
				&t,
				request.DefaultProvider.ValuePtr(),
			)
			if err != nil {
				return err
			}
			if defaultProviderChanged {
				changes = append(changes, repository.InfraScopeFieldDefaultProvider)
			}
		}
		if len(changes) == 0 {
			return meta.NewEntityValErrorGeneral("InfraScope", "no changes to update")
		}
		if err := joblock.RejectInfraScopeLocked(ctx, uow.InfraScopeRepo(), uow.JobRepo(), id); err != nil {
			return err
		}
		if err := t.Validate(); err != nil {
			return err
		}
		if err := uow.InfraScopeRepo().Update(ctx, t, changes...); err != nil {
			return err
		}
		auditChanges, err := domainaudit.BuildChanges(meta.EntityTypeInfraScope, t.ID, item.Obj, t)
		if err != nil {
			return err
		}
		return recordScopeAudit(ctx, uow, caller, t, domainaudit.ActionUpdate, domainaudit.Diff{
			Changes: auditChanges,
		})
	})
}

func (s *InfraScopeService) Delete(ctx context.Context, caller user.User, id int64) error {
	return s.withUoWTX(ctx, func(uow InfraScopeUoW) error {
		item, err := uow.InfraScopeRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := s.authorizer.RequireOwner(ctx, uow.PermissionRepo(), caller, item.Obj); err != nil {
			return err
		}
		if err := joblock.RejectInfraScopeLocked(ctx, uow.InfraScopeRepo(), uow.JobRepo(), id); err != nil {
			return err
		}
		changes, err := domainaudit.BuildChanges(meta.EntityTypeInfraScope, item.Obj.ID, item.Obj, nil)
		if err != nil {
			return err
		}
		preview, err := s.deletePreview(ctx, uow, item.Obj)
		if err != nil {
			return err
		}
		changes = append(changes, domainaudit.ChangesFromDeletePreview(preview)...)
		if err := recordScopeAudit(ctx, uow, caller, item.Obj, domainaudit.ActionDelete, domainaudit.Diff{
			Changes: changes,
		}); err != nil {
			return err
		}
		return uow.InfraScopeRepo().Delete(ctx, id)
	})
}

func (s *InfraScopeService) DeletePreview(
	ctx context.Context,
	caller user.User,
	id int64,
) (res meta.DeletePreview, e error) {
	e = s.withUoW(ctx, func(uow InfraScopeUoW) error {
		item, err := uow.InfraScopeRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := s.authorizer.RequireOwner(ctx, uow.PermissionRepo(), caller, item.Obj); err != nil {
			return err
		}
		res, err = s.deletePreview(ctx, uow, item.Obj)
		return err
	})
	return res, e
}

func (s *InfraScopeService) deletePreview(
	ctx context.Context,
	uow InfraScopeUoW,
	scope domaininfra.InfraScope,
) (meta.DeletePreview, error) {
	impact, err := uow.InfraScopeRepo().GetDeletePreview(ctx, scope.ID)
	if err != nil {
		return meta.DeletePreview{}, err
	}
	return meta.NewDeletePreview(
		meta.DeletePreviewTarget{
			Entity: meta.EntityTypeInfraScope,
			ID:     scope.ID,
			Name:   scope.Name,
		},
		impact,
	), nil
}

func (s *InfraScopeService) ScheduleCalcDiff(
	ctx context.Context,
	caller user.User,
	id int64,
	blockIDs []int64,
) (res jobs.Job, e error) {
	e = s.withUoWTX(ctx, func(uow InfraScopeUoW) error {
		item, err := uow.InfraScopeRepo().GetByID(ctx, id)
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
		ownerTeams, err := authz.ScopeAccessTeams(ctx, uow.PermissionRepo(), id)
		if err != nil {
			return err
		}
		jb, err := joblock.Schedule(
			ctx,
			joblock.InfraScopeLocker(uow.InfraScopeRepo()),
			uow.JobRepo(),
			uow.JobRunner(),
			joblock.ScheduleInput{
				EntityID:   id,
				StartedBy:  caller.AsLink(),
				OwnerTeams: ownerTeams,
				Args: &CalcDiffArgs{
					ScopeID:  id,
					BlockIDs: blockIDs,
				},
			},
		)
		if err != nil {
			return fmt.Errorf("failed to schedule %s job: %w", domainjob.WorkflowCalcDiff, err)
		}
		res, err = jobs.MapJob(jb)
		return err
	})
	return res, e
}

func (s *InfraScopeService) ScheduleApplyPlanned(
	ctx context.Context,
	caller user.User,
	id int64,
	planJobID int64,
) (res jobs.Job, e error) {
	e = s.withUoWTX(ctx, func(uow InfraScopeUoW) error {
		item, err := uow.InfraScopeRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := s.authorizer.RequireScopeConsumer(ctx, uow.PermissionRepo(), caller, item.Obj); err != nil {
			return err
		}
		args, err := plannedApplyArgs(ctx, uow.JobRepo(), id, planJobID)
		if err != nil {
			return err
		}
		ownerTeams, err := authz.ScopeAccessTeams(ctx, uow.PermissionRepo(), id)
		if err != nil {
			return err
		}
		jb, err := joblock.Schedule(
			ctx,
			joblock.InfraScopeLocker(uow.InfraScopeRepo()),
			uow.JobRepo(),
			uow.JobRunner(),
			joblock.ScheduleInput{
				EntityID:   id,
				StartedBy:  caller.AsLink(),
				OwnerTeams: ownerTeams,
				Args:       args,
			},
		)
		if err != nil {
			return fmt.Errorf("failed to schedule %s job: %w", domainjob.WorkflowApplyPlanned, err)
		}
		parameters := struct {
			PlanJobID int64   `json:"plan_job_id"`
			BlockIDs  []int64 `json:"block_ids"`
		}{PlanJobID: planJobID, BlockIDs: args.BlockIDs}
		if err := recordScopeExecution(ctx, uow, caller, item.Obj, jb, ownerTeams, parameters); err != nil {
			return err
		}
		res, err = jobs.MapJob(jb)
		return err
	})
	return res, e
}

func (s *InfraScopeService) ScheduleCalcImport(
	ctx context.Context,
	caller user.User,
	id int64,
	blockIDs []int64,
) (res jobs.Job, e error) {
	e = s.withUoWTX(ctx, func(uow InfraScopeUoW) error {
		scope, err := uow.InfraScopeRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := s.authorizer.RequireOwner(ctx, uow.PermissionRepo(), caller, scope.Obj); err != nil {
			return err
		}
		if err := validateCalcImportBlocksForSchedule(ctx, uow.BlockRepo(), id, blockIDs); err != nil {
			return err
		}
		ownerTeams, err := authz.ScopeAccessTeams(ctx, uow.PermissionRepo(), id)
		if err != nil {
			return err
		}
		jb, err := joblock.Schedule(
			ctx,
			joblock.InfraScopeLocker(uow.InfraScopeRepo()),
			uow.JobRepo(),
			uow.JobRunner(),
			joblock.ScheduleInput{
				EntityID:   id,
				StartedBy:  caller.AsLink(),
				OwnerTeams: ownerTeams,
				Args:       &CalcImportArgs{ScopeID: id, BlockIDs: blockIDs},
			},
		)
		if err != nil {
			return fmt.Errorf("failed to schedule %s job: %w", domainjob.WorkflowCalcImport, err)
		}
		res, err = jobs.MapJob(jb)
		return err
	})
	return res, e
}

func (s *InfraScopeService) ScheduleDoImport(
	ctx context.Context,
	caller user.User,
	id int64,
	resources []ImportResource,
) (res jobs.Job, e error) {
	if err := validateImportResources(resources); err != nil {
		return res, err
	}
	e = s.withUoWTX(ctx, func(uow InfraScopeUoW) error {
		item, err := uow.InfraScopeRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := s.authorizer.RequireOwner(ctx, uow.PermissionRepo(), caller, item.Obj); err != nil {
			return err
		}
		ownerTeams, err := authz.ScopeAccessTeams(ctx, uow.PermissionRepo(), id)
		if err != nil {
			return err
		}
		jb, err := joblock.Schedule(
			ctx,
			joblock.InfraScopeLocker(uow.InfraScopeRepo()),
			uow.JobRepo(),
			uow.JobRunner(),
			joblock.ScheduleInput{
				EntityID:   id,
				StartedBy:  caller.AsLink(),
				OwnerTeams: ownerTeams,
				Args:       &DoImportArgs{ScopeID: id, ImportResources: resources},
			},
		)
		if err != nil {
			return fmt.Errorf("failed to schedule %s job: %w", domainjob.WorkflowDoImport, err)
		}
		parameters := InfraScopeDoImportRequest{ImportResources: resources}
		if err := recordScopeExecution(ctx, uow, caller, item.Obj, jb, ownerTeams, parameters); err != nil {
			return err
		}
		res, err = jobs.MapJob(jb)
		return err
	})
	return res, e
}

func validateCalcImportBlocksForSchedule(
	ctx context.Context,
	repo repository.BlockRepository,
	scopeID int64,
	blockIDs []int64,
) error {
	if len(blockIDs) == 0 {
		return meta.NewEntityValErrorField("InfraScope", "block_ids", "must contain at least one block")
	}
	blocks, err := repo.GetList(
		ctx,
		repository.WithScopeID(scopeID),
		repository.WithFilter("id", repository.OpIn, blockIDs),
	)
	if err != nil {
		return err
	}
	blocksByID := make(map[int64]domainblock.Block, len(blocks.Items))
	for _, block := range blocks.Items {
		blocksByID[block.Obj.ID] = block.Obj
	}
	for _, blockID := range blockIDs {
		block, ok := blocksByID[blockID]
		if !ok {
			return meta.NewEntityValErrorField("InfraScope", "block_ids", "must reference blocks in this scope")
		}
		if block.Status != domainblock.BlockStatusNew {
			return meta.NewEntityValErrorField("InfraScope", "block_ids", "must reference only new blocks")
		}
	}
	return nil
}

func validateImportResources(resources []ImportResource) error {
	if len(resources) == 0 {
		return meta.NewEntityValErrorField("InfraScope", "import_resources", "must contain at least one resource")
	}
	seen := make(map[string]struct{}, len(resources))
	for _, resource := range resources {
		if strings.TrimSpace(resource.Name) == "" || strings.TrimSpace(resource.ID) == "" {
			return meta.NewEntityValErrorField("InfraScope", "import_resources", "name and id are required")
		}
		if _, ok := seen[resource.Name]; ok {
			return meta.NewEntityValErrorField("InfraScope", "import_resources", "resource names must be unique")
		}
		seen[resource.Name] = struct{}{}
	}
	return nil
}

func plannedApplyArgs(
	ctx context.Context,
	jobsRepo repository.JobRepository,
	scopeID, planJobID int64,
) (*ApplyArgs, error) {
	planJob, err := jobsRepo.GetByID(ctx, planJobID)
	if err != nil {
		return nil, err
	}
	if planJob.Workflow != domainjob.WorkflowCalcDiff || planJob.Status != domainjob.JobStatusCompleted {
		return nil, meta.NewEntityValErrorField("InfraScope", "plan_job_id", "must reference a completed diff job")
	}
	var diffArgs CalcDiffArgs
	if err := planJob.UnmarshalArgs(&diffArgs); err != nil {
		return nil, fmt.Errorf("unmarshal diff job arguments: %w", err)
	}
	if diffArgs.ScopeID != scopeID {
		return nil, meta.NewEntityValErrorField("InfraScope", "plan_job_id", "does not belong to scope")
	}
	var output DiffResult
	if err := json.Unmarshal(planJob.Output, &output); err != nil {
		return nil, fmt.Errorf("unmarshal diff job output: %w", err)
	}
	if len(output.Digest) == 0 {
		return nil, meta.NewEntityValErrorField("InfraScope", "plan_job_id", "has no plan digest")
	}
	return &ApplyArgs{
		ScopeID:   scopeID,
		BlockIDs:  diffArgs.BlockIDs,
		PlanJobID: planJob.ID,
		Digest:    output.Digest,
	}, nil
}

func mapInfraScopes(items []meta.WithMeta[domaininfra.InfraScope]) []InfraScopeBrief {
	res := make([]InfraScopeBrief, 0, len(items))
	for _, item := range items {
		res = append(res, mapInfraScopeList(item))
	}
	return res
}

func mapInfraScopeList(item meta.WithMeta[domaininfra.InfraScope]) InfraScopeBrief {
	return mapInfraScopeBase(item)
}

func mapInfraScopeDetail(item meta.WithMeta[domaininfra.InfraScope]) InfraScope {
	res := mapInfraScopeBase(item)
	return InfraScope{InfraScopeBrief: res, State: scopeState(item.Obj.State)}
}

func mapInfraScopeBase(item meta.WithMeta[domaininfra.InfraScope]) InfraScopeBrief {
	return InfraScopeBrief{
		ID:              item.Obj.ID,
		Infra:           item.Obj.Infra.AsLink(),
		GrantedTo:       item.Obj.GrantedTo,
		DefaultProvider: providerLink(item.Obj.DefaultProvider),
		Name:            item.Obj.Name,
		Deduplicator:    item.Obj.Deduplicator,
		LockedByJob:     item.Obj.LockedByJob,
		CreatedAt:       item.CreatedAt,
		UpdatedAt:       item.UpdatedAt,
	}
}

func scopeState(state []byte) []byte {
	if len(state) == 0 {
		return []byte("{}")
	}
	return state
}

func getGrantedToTeam(
	ctx context.Context,
	uow InfraScopeUoW,
	grantedToID *int64,
) (domainteam.Team, error) {
	if grantedToID == nil {
		return domainteam.Team{}, nil
	}
	item, err := uow.TeamRepo().GetByID(ctx, *grantedToID)
	if err != nil {
		return domainteam.Team{}, err
	}
	return item.Obj, nil
}

func getDefaultProvider(
	ctx context.Context,
	uow InfraScopeUoW,
	scopeInfraID int64,
	defaultProviderID *int64,
) (*domainprovider.Provider, error) {
	if defaultProviderID == nil {
		return nil, nil
	}
	item, err := uow.ProviderRepo().GetByID(ctx, *defaultProviderID)
	if err != nil {
		return nil, err
	}
	if item.GetLink("Infra").ID != scopeInfraID {
		return nil, meta.NewEntityValErrorField(
			"InfraScope",
			"default_provider",
			"provider does not belong to scope infra",
		)
	}
	return &item.Obj, nil
}

func updateScopeDefaultProvider(
	ctx context.Context,
	uow InfraScopeUoW,
	scope *domaininfra.InfraScope,
	defaultProviderID *int64,
) (bool, error) {
	if defaultProviderID != nil && *defaultProviderID <= 0 {
		return false, meta.NewEntityValErrorField(
			"InfraScope",
			"default_provider",
			"must be greater than 0",
		)
	}
	defaultProvider, err := getDefaultProvider(ctx, uow, scope.Infra.ID, defaultProviderID)
	if err != nil {
		return false, err
	}
	changed := !equalInt64Ptr(defaultProviderID, providerIDPtr(scope.DefaultProvider))
	scope.DefaultProvider = defaultProvider
	return changed, nil
}

func linkIDPtr(link meta.Link) *int64 {
	if link.IsEmpty() {
		return nil
	}
	id := link.ID
	return &id
}

func providerIDPtr(provider *domainprovider.Provider) *int64 {
	if provider == nil || provider.ID == 0 {
		return nil
	}
	id := provider.ID
	return &id
}

func providerLink(provider *domainprovider.Provider) meta.Link {
	if provider == nil {
		return meta.EmptyLink
	}
	return provider.AsLink()
}

func equalInt64Ptr(a, b *int64) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}
