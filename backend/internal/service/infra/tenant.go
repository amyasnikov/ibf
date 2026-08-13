package infra

import (
	"context"
	"encoding/json"
	"fmt"

	domaininfra "github.com/amyasnikov/iacinator/internal/domain/infra"
	domainjob "github.com/amyasnikov/iacinator/internal/domain/job"
	"github.com/amyasnikov/iacinator/internal/domain/meta"
	domainprovider "github.com/amyasnikov/iacinator/internal/domain/provider"
	domainteam "github.com/amyasnikov/iacinator/internal/domain/team"
	"github.com/amyasnikov/iacinator/internal/domain/user"
	portsjobrunner "github.com/amyasnikov/iacinator/internal/ports/jobrunner"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
	"github.com/amyasnikov/iacinator/internal/service"
	"github.com/amyasnikov/iacinator/internal/service/joblock"
	"github.com/amyasnikov/iacinator/internal/service/jobs"
)

type InfraTenantService struct {
	withUoW    withInfraTenantUoW
	withUoWTX  withInfraTenantUoW
	authorizer ownerGranteeAuthorizer
}

func NewInfraTenantService(
	withReadUoW, withWriteUoW withInfraTenantUoW,
	authorizer ownerGranteeAuthorizer,
) *InfraTenantService {
	return &InfraTenantService{
		withUoW:    withReadUoW,
		withUoWTX:  withWriteUoW,
		authorizer: authorizer,
	}
}

func (s *InfraTenantService) List(
	ctx context.Context,
	opts ...repository.QueryOption,
) (res service.ListContainer[InfraTenantBrief], e error) {
	e = s.withUoW(ctx, func(uow InfraTenantUoW) error {
		count, err := uow.InfraTenantRepo().Count(ctx, opts...)
		if err != nil {
			return err
		}
		list, err := uow.InfraTenantRepo().GetList(ctx, opts...)
		if err != nil {
			return err
		}
		res = service.NewListContainer(count, list.Page, list.PageSize, mapInfraTenants(list.Items))
		return nil
	})
	return res, e
}

func (s *InfraTenantService) GetByID(ctx context.Context, id int64) (res InfraTenant, e error) {
	e = s.withUoW(ctx, func(uow InfraTenantUoW) error {
		item, err := uow.InfraTenantRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		res = mapInfraTenantDetail(item)
		return nil
	})
	return res, e
}

func (s *InfraTenantService) Create(
	ctx context.Context,
	caller user.User,
	request InfraTenantCreateRequest,
) (res InfraTenantCreateResponse, e error) {
	e = s.withUoWTX(ctx, func(uow InfraTenantUoW) error {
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

		t := domaininfra.InfraTenant{
			Infra:           infraItem.Obj,
			Name:            request.Name,
			Deduplicator:    request.Deduplicator,
			DefaultProvider: defaultProvider,
		}
		if err := t.Validate(); err != nil {
			return err
		}
		item, err := uow.InfraTenantRepo().Create(ctx, request.GrantedToID, t)
		if err != nil {
			return err
		}
		if grantedToLink := grantedTo.AsLink(); !grantedToLink.IsEmpty() {
			item.SetLink("GrantedTo", grantedToLink)
		}
		res = InfraTenantCreateResponse{
			ID:    item.Obj.ID,
			Infra: item.Obj.Infra.AsLink(),
			Name:  item.Obj.Name,
		}
		return nil
	})
	return res, e
}

func (s *InfraTenantService) Update(
	ctx context.Context,
	caller user.User,
	id int64,
	request InfraTenantUpdateRequest,
) error {
	return s.withUoWTX(ctx, func(uow InfraTenantUoW) error {
		item, err := uow.InfraTenantRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := s.authorizer.RequireOwner(ctx, uow.PermissionRepo(), caller, item.Obj); err != nil {
			return err
		}

		t := item.Obj
		changes := []repository.InfraTenantField{}
		if request.Name != nil && *request.Name != t.Name {
			t.Name = *request.Name
			changes = append(changes, repository.InfraTenantFieldName)
		}
		if request.Deduplicator != nil && *request.Deduplicator != t.Deduplicator {
			t.Deduplicator = *request.Deduplicator
			changes = append(changes, repository.InfraTenantFieldDeduplicator)
		}

		grantedToID := linkIDPtr(item.GetLink("GrantedTo"))
		if request.GrantedTo.IsSet() {
			grantedToID = request.GrantedTo.ValuePtr()
			if grantedToID != nil && *grantedToID <= 0 {
				return meta.NewEntityValErrorField("InfraTenant", "granted_to", "must be greater than 0")
			}
			if _, err := getGrantedToTeam(ctx, uow, grantedToID); err != nil {
				return err
			}
			if !equalInt64Ptr(grantedToID, linkIDPtr(item.GetLink("GrantedTo"))) {
				changes = append(changes, repository.InfraTenantFieldGrantedTo)
			}
		}
		if request.DefaultProvider.IsSet() {
			defaultProviderChanged, err := updateTenantDefaultProvider(
				ctx,
				uow,
				&t,
				request.DefaultProvider.ValuePtr(),
			)
			if err != nil {
				return err
			}
			if defaultProviderChanged {
				changes = append(changes, repository.InfraTenantFieldDefaultProvider)
			}
		}
		if len(changes) == 0 {
			return meta.NewEntityValErrorGeneral("InfraTenant", "no changes to update")
		}
		if err := joblock.RejectInfraTenantLocked(ctx, uow.InfraTenantRepo(), uow.JobRepo(), id); err != nil {
			return err
		}
		if err := t.Validate(); err != nil {
			return err
		}
		return uow.InfraTenantRepo().Update(ctx, grantedToID, t, changes...)
	})
}

func (s *InfraTenantService) Delete(ctx context.Context, caller user.User, id int64) error {
	return s.withUoWTX(ctx, func(uow InfraTenantUoW) error {
		item, err := uow.InfraTenantRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := s.authorizer.RequireOwner(ctx, uow.PermissionRepo(), caller, item.Obj); err != nil {
			return err
		}
		if err := joblock.RejectInfraTenantLocked(ctx, uow.InfraTenantRepo(), uow.JobRepo(), id); err != nil {
			return err
		}
		return uow.InfraTenantRepo().Delete(ctx, id)
	})
}

func (s *InfraTenantService) DeletePreview(
	ctx context.Context,
	caller user.User,
	id int64,
) (res meta.DeletePreview, e error) {
	e = s.withUoW(ctx, func(uow InfraTenantUoW) error {
		item, err := uow.InfraTenantRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := s.authorizer.RequireOwner(ctx, uow.PermissionRepo(), caller, item.Obj); err != nil {
			return err
		}
		impact, err := uow.InfraTenantRepo().GetDeletePreview(ctx, id)
		if err != nil {
			return err
		}
		res = meta.NewDeletePreview(
			meta.DeletePreviewTarget{
				Entity: meta.EntityTypeInfraTenant,
				ID:     item.Obj.ID,
				Name:   item.Obj.Name,
			},
			impact,
		)
		return nil
	})
	return res, e
}

func (s *InfraTenantService) ScheduleCalcDiff(
	ctx context.Context,
	caller user.User,
	id int64,
	blockIDs []int64,
) (jobs.Job, error) {
	return s.scheduleTenantJob(ctx, caller, id, &CalcDiffArgs{
		TenantID: id,
		BlockIDs: blockIDs,
	}, domainjob.WorkflowCalcDiff)
}

func (s *InfraTenantService) ScheduleApplyPlanned(
	ctx context.Context,
	caller user.User,
	id int64,
	planJobID int64,
) (res jobs.Job, e error) {
	e = s.withUoWTX(ctx, func(uow InfraTenantUoW) error {
		item, err := uow.InfraTenantRepo().GetByID(ctx, id)
		if err != nil {
			return err
		}
		if err := s.authorizer.RequireTenantGrantee(ctx, uow.PermissionRepo(), caller, item.Obj); err != nil {
			return err
		}
		args, err := plannedApplyArgs(ctx, uow.JobRepo(), id, planJobID)
		if err != nil {
			return err
		}
		ownerTeams, err := tenantJobOwnerTeams(ctx, uow.PermissionRepo(), id)
		if err != nil {
			return err
		}
		jb, err := joblock.Schedule(
			ctx,
			joblock.InfraTenantLocker(uow.InfraTenantRepo()),
			uow.JobRepo(),
			uow.JobRunner(),
			id,
			meta.Link{ID: caller.ID, Name: caller.Username},
			ownerTeams,
			args,
		)
		if err != nil {
			return fmt.Errorf("failed to schedule %s job: %w", domainjob.WorkflowApply, err)
		}
		res, err = jobs.MapJob(jb)
		return err
	})
	return res, e
}

func plannedApplyArgs(
	ctx context.Context,
	jobsRepo repository.JobRepository,
	tenantID, planJobID int64,
) (*ApplyArgs, error) {
	planJob, err := jobsRepo.GetByID(ctx, planJobID)
	if err != nil {
		return nil, err
	}
	if planJob.Workflow != domainjob.WorkflowCalcDiff || planJob.Status != domainjob.JobStatusCompleted {
		return nil, meta.NewEntityValErrorField("InfraTenant", "plan_job_id", "must reference a completed diff job")
	}
	var diffArgs CalcDiffArgs
	if err := planJob.UnmarshalArgs(&diffArgs); err != nil {
		return nil, fmt.Errorf("unmarshal diff job arguments: %w", err)
	}
	if diffArgs.TenantID != tenantID {
		return nil, meta.NewEntityValErrorField("InfraTenant", "plan_job_id", "does not belong to tenant")
	}
	var output DiffJobOutput
	if err := json.Unmarshal(planJob.Output, &output); err != nil {
		return nil, fmt.Errorf("unmarshal diff job output: %w", err)
	}
	if len(output.Digest) == 0 {
		return nil, meta.NewEntityValErrorField("InfraTenant", "plan_job_id", "has no plan digest")
	}
	return &ApplyArgs{
		TenantID:  tenantID,
		BlockIDs:  diffArgs.BlockIDs,
		PlanJobID: planJob.ID,
		Digest:    output.Digest,
	}, nil
}

func (s *InfraTenantService) scheduleTenantJob(
	ctx context.Context,
	caller user.User,
	id int64,
	args portsjobrunner.JobArgs,
	workflow domainjob.Workflow,
) (res jobs.Job, e error) {
	e = s.withUoWTX(ctx, func(uow InfraTenantUoW) error {
		item, err := uow.InfraTenantRepo().GetByID(ctx, id)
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
		ownerTeams, err := tenantJobOwnerTeams(ctx, uow.PermissionRepo(), id)
		if err != nil {
			return err
		}
		jb, err := joblock.Schedule(
			ctx,
			joblock.InfraTenantLocker(uow.InfraTenantRepo()),
			uow.JobRepo(),
			uow.JobRunner(),
			id,
			meta.Link{ID: caller.ID, Name: caller.Username},
			ownerTeams,
			args,
		)
		if err != nil {
			return fmt.Errorf("failed to schedule %s job: %w", workflow, err)
		}
		res, err = jobs.MapJob(jb)
		return err
	})
	return res, e
}

func tenantJobOwnerTeams(
	ctx context.Context,
	repo repository.PermissionRepository,
	tenantID int64,
) ([]int64, error) {
	ownerTeamID, err := repo.GetOwnerTeamID(ctx, meta.EntityTypeInfraTenant, tenantID)
	if err != nil {
		return nil, err
	}
	granteeTeamID, err := repo.GetGranteeTeamID(ctx, meta.EntityTypeInfraTenant, tenantID)
	if err != nil {
		return nil, err
	}
	if granteeTeamID == 0 || granteeTeamID == ownerTeamID {
		return []int64{ownerTeamID}, nil
	}
	return []int64{ownerTeamID, granteeTeamID}, nil
}

func mapInfraTenants(items []meta.WithMeta[domaininfra.InfraTenant]) []InfraTenantBrief {
	res := make([]InfraTenantBrief, 0, len(items))
	for _, item := range items {
		res = append(res, mapInfraTenantList(item))
	}
	return res
}

func mapInfraTenantList(item meta.WithMeta[domaininfra.InfraTenant]) InfraTenantBrief {
	return mapInfraTenantBase(item)
}

func mapInfraTenantDetail(item meta.WithMeta[domaininfra.InfraTenant]) InfraTenant {
	res := mapInfraTenantBase(item)
	return InfraTenant{InfraTenantBrief: res, State: tenantState(item.Obj.State)}
}

func mapInfraTenantBase(item meta.WithMeta[domaininfra.InfraTenant]) InfraTenantBrief {
	return InfraTenantBrief{
		ID:              item.Obj.ID,
		Infra:           item.Obj.Infra.AsLink(),
		GrantedTo:       item.GetLink("GrantedTo"),
		DefaultProvider: providerLink(item.Obj.DefaultProvider),
		Name:            item.Obj.Name,
		Deduplicator:    item.Obj.Deduplicator,
		LockedByJob:     item.Obj.LockedByJob,
		CreatedAt:       item.CreatedAt,
		UpdatedAt:       item.UpdatedAt,
	}
}

func tenantState(state []byte) []byte {
	if len(state) == 0 {
		return []byte("{}")
	}
	return state
}

func getGrantedToTeam(
	ctx context.Context,
	uow InfraTenantUoW,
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
	uow InfraTenantUoW,
	tenantInfraID int64,
	defaultProviderID *int64,
) (*domainprovider.Provider, error) {
	if defaultProviderID == nil {
		return nil, nil
	}
	item, err := uow.ProviderRepo().GetByID(ctx, *defaultProviderID)
	if err != nil {
		return nil, err
	}
	if item.GetLink("Infra").ID != tenantInfraID {
		return nil, meta.NewEntityValErrorField(
			"InfraTenant",
			"default_provider",
			"provider does not belong to tenant infra",
		)
	}
	return &item.Obj, nil
}

func updateTenantDefaultProvider(
	ctx context.Context,
	uow InfraTenantUoW,
	tenant *domaininfra.InfraTenant,
	defaultProviderID *int64,
) (bool, error) {
	if defaultProviderID != nil && *defaultProviderID <= 0 {
		return false, meta.NewEntityValErrorField(
			"InfraTenant",
			"default_provider",
			"must be greater than 0",
		)
	}
	defaultProvider, err := getDefaultProvider(ctx, uow, tenant.Infra.ID, defaultProviderID)
	if err != nil {
		return false, err
	}
	changed := !equalInt64Ptr(defaultProviderID, providerIDPtr(tenant.DefaultProvider))
	tenant.DefaultProvider = defaultProvider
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
