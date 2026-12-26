package provider

import (
	"context"
	"time"

	mapset "github.com/deckarep/golang-set/v2"

	domainaudit "github.com/amyasnikov/ibf/internal/domain/audit"
	domaininfra "github.com/amyasnikov/ibf/internal/domain/infra"
	domainjob "github.com/amyasnikov/ibf/internal/domain/job"
	"github.com/amyasnikov/ibf/internal/domain/meta"
	domainprovider "github.com/amyasnikov/ibf/internal/domain/provider"
	"github.com/amyasnikov/ibf/internal/domain/user"
	portsiac "github.com/amyasnikov/ibf/internal/ports/iac"
	portsjobrunner "github.com/amyasnikov/ibf/internal/ports/jobrunner"
	portslogger "github.com/amyasnikov/ibf/internal/ports/logger"
	"github.com/amyasnikov/ibf/internal/ports/repository"
	"github.com/amyasnikov/ibf/internal/service/authz"
)

type fakeProviderTypeRepo struct {
	countFunc              func(ctx context.Context, opts ...repository.QueryOption) (int, error)
	getListFunc            func(ctx context.Context, opts ...repository.QueryOption) ([]meta.WithMeta[domainprovider.ProviderType], error)
	getByIDFunc            func(ctx context.Context, id int64) (meta.WithMeta[domainprovider.ProviderType], error)
	createFunc             func(ctx context.Context, infraID int64, pt domainprovider.ProviderType) (meta.WithMeta[domainprovider.ProviderType], error)
	updateFunc             func(ctx context.Context, pt domainprovider.ProviderType, fields ...repository.ProviderTypeField) error
	updateFieldsFunc       func(ctx context.Context, id int64, fields ...repository.Field) error
	getDeletePreviewFunc   func(ctx context.Context, id int64) (meta.DeletePreviewImpact, error)
	deleteFunc             func(ctx context.Context, id int64) error
	existFunc              func(ctx context.Context, ids mapset.Set[int64]) (mapset.Set[int64], error)
	setLockedByJobIDFunc   func(ctx context.Context, entityID, jobID int64) error
	clearLockedByJobIDFunc func(ctx context.Context, id, jobID int64) (bool, error)
	lockForScheduleFunc    func(ctx context.Context, id int64) (*int64, error)
}

func (f fakeProviderTypeRepo) Count(ctx context.Context, opts ...repository.QueryOption) (int, error) {
	if f.countFunc != nil {
		return f.countFunc(ctx, opts...)
	}
	panic("Count not implemented")
}

func (f fakeProviderTypeRepo) GetList(
	ctx context.Context,
	opts ...repository.QueryOption,
) (repository.PaginatedList[meta.WithMeta[domainprovider.ProviderType]], error) {
	if f.getListFunc != nil {
		items, err := f.getListFunc(ctx, opts...)
		if err != nil {
			return repository.PaginatedList[meta.WithMeta[domainprovider.ProviderType]]{}, err
		}
		spec := repository.NewQuerySpec(opts...)
		return repository.PaginatedList[meta.WithMeta[domainprovider.ProviderType]]{
			Page:     spec.Page,
			PageSize: spec.PageSize,
			Items:    items,
		}, nil
	}
	panic("GetList not implemented")
}

func (f fakeProviderTypeRepo) GetByID(
	ctx context.Context,
	id int64,
) (meta.WithMeta[domainprovider.ProviderType], error) {
	if f.getByIDFunc != nil {
		return f.getByIDFunc(ctx, id)
	}
	panic("GetByID not implemented")
}

func (f fakeProviderTypeRepo) Create(
	ctx context.Context,
	infraID int64,
	pt domainprovider.ProviderType,
) (meta.WithMeta[domainprovider.ProviderType], error) {
	if f.createFunc != nil {
		return f.createFunc(ctx, infraID, pt)
	}
	panic("Create not implemented")
}

func (f fakeProviderTypeRepo) Update(
	ctx context.Context,
	pt domainprovider.ProviderType,
	fields ...repository.ProviderTypeField,
) error {
	if f.updateFunc != nil {
		return f.updateFunc(ctx, pt, fields...)
	}
	panic("Update not implemented")
}

func (f fakeProviderTypeRepo) UpdateFields(ctx context.Context, id int64, fields ...repository.Field) error {
	if f.updateFieldsFunc != nil {
		return f.updateFieldsFunc(ctx, id, fields...)
	}
	panic("UpdateFields not implemented")
}

func (f fakeProviderTypeRepo) GetDeletePreview(ctx context.Context, id int64) (meta.DeletePreviewImpact, error) {
	if f.getDeletePreviewFunc != nil {
		return f.getDeletePreviewFunc(ctx, id)
	}
	panic("GetDeletePreview not implemented")
}

func (f fakeProviderTypeRepo) Delete(ctx context.Context, id int64) error {
	if f.deleteFunc != nil {
		return f.deleteFunc(ctx, id)
	}
	panic("Delete not implemented")
}

func (f fakeProviderTypeRepo) Exist(
	ctx context.Context,
	ids mapset.Set[int64],
	opts ...repository.QueryOption,
) (mapset.Set[int64], error) {
	if f.existFunc != nil {
		return f.existFunc(ctx, ids)
	}
	panic("Exist not implemented")
}

func (f fakeProviderTypeRepo) LockForSchedule(ctx context.Context, id int64) (*int64, error) {
	if f.lockForScheduleFunc != nil {
		return f.lockForScheduleFunc(ctx, id)
	}
	return nil, nil
}

func (f fakeProviderTypeRepo) SetLockedByJobID(ctx context.Context, entityID, jobID int64) error {
	if f.setLockedByJobIDFunc != nil {
		return f.setLockedByJobIDFunc(ctx, entityID, jobID)
	}
	return nil
}

func (f fakeProviderTypeRepo) ClearLockedByJobID(ctx context.Context, id, jobID int64) (bool, error) {
	if f.clearLockedByJobIDFunc != nil {
		return f.clearLockedByJobIDFunc(ctx, id, jobID)
	}
	return true, nil
}

type fakeJobRepo struct {
	getByIDFunc func(ctx context.Context, id int64) (domainjob.Job, error)
}

func (f fakeJobRepo) Count(context.Context, ...repository.QueryOption) (int, error) {
	panic("Count not implemented")
}

func (f fakeJobRepo) GetList(
	context.Context,
	...repository.QueryOption,
) (repository.PaginatedList[domainjob.Job], error) {
	panic("GetList not implemented")
}

func (f fakeJobRepo) GetByID(ctx context.Context, id int64) (domainjob.Job, error) {
	if f.getByIDFunc != nil {
		return f.getByIDFunc(ctx, id)
	}
	panic("GetByID not implemented")
}

func (f fakeJobRepo) Update(context.Context, domainjob.Job, ...repository.JobField) error {
	panic("Update not implemented")
}

func (f fakeJobRepo) GetDeletePreview(context.Context, int64) (meta.DeletePreviewImpact, error) {
	panic("GetDeletePreview not implemented")
}

func (f fakeJobRepo) Delete(context.Context, int64) error {
	panic("Delete not implemented")
}

type fakeProviderTypeUoW struct {
	providerRepo     repository.ProviderRepository
	providerTypeRepo repository.ProviderTypeRepository
	permissionRepo   repository.PermissionRepository
	infraRepo        repository.InfraRepository
	jobRunner        portsjobrunner.JobRunner
	jobRepo          repository.JobRepository
	auditEntries     *[]domainaudit.Entry
}

// fakeAuditRepo appends created entries to entries when it is set.
type fakeAuditRepo struct {
	repository.AuditRepository
	entries *[]domainaudit.Entry
}

func (f fakeAuditRepo) Create(_ context.Context, entry domainaudit.Entry) error {
	if f.entries != nil {
		*f.entries = append(*f.entries, entry)
	}
	return nil
}

func (u fakeProviderTypeUoW) AuditRepo() repository.AuditRepository {
	return fakeAuditRepo{entries: u.auditEntries}
}

func (u fakeProviderTypeUoW) Begin(ctx context.Context) error    { return nil }
func (u fakeProviderTypeUoW) Commit(ctx context.Context) error   { return nil }
func (u fakeProviderTypeUoW) Rollback(ctx context.Context) error { return nil }

func (u fakeProviderTypeUoW) ProviderRepo() repository.ProviderRepository {
	return u.providerRepo
}

func (u fakeProviderTypeUoW) ProviderTypeRepo() repository.ProviderTypeRepository {
	return u.providerTypeRepo
}

func (u fakeProviderTypeUoW) PermissionRepo() repository.PermissionRepository {
	if u.permissionRepo == nil {
		return fakeOwnerTeamRepo{teamID: 1}
	}
	return u.permissionRepo
}

type fakeOwnerTeamRepo struct {
	repository.PermissionRepository
	teamID int64
}

func (f fakeOwnerTeamRepo) GetOwnerTeamID(context.Context, meta.EntityType, int64) (int64, error) {
	return f.teamID, nil
}

func (u fakeProviderTypeUoW) InfraRepo() repository.InfraRepository {
	if u.infraRepo != nil {
		return u.infraRepo
	}
	return fakeInfraRepo{}
}

func (u fakeProviderTypeUoW) JobRunner() portsjobrunner.JobRunner {
	return u.jobRunner
}

func (u fakeProviderTypeUoW) JobRepo() repository.JobRepository {
	return u.jobRepo
}

func fakeWithProviderTypeUoW(uow ProviderTypeUoW, err error) withProviderTypeUoW {
	return func(ctx context.Context, fn func(ProviderTypeUoW) error) error {
		if err != nil {
			return err
		}
		return fn(uow)
	}
}

type fakeJobRunner struct {
	runJobFunc         func(ctx context.Context, startedByUserID int64, args portsjobrunner.JobArgs) (domainjob.Job, error)
	runJobWithMetaFunc func(context.Context, meta.Link, []int64, portsjobrunner.JobArgs) (domainjob.Job, error)
}

func (f fakeJobRunner) RunJob(
	ctx context.Context,
	startedBy meta.Link,
	ownerTeams []int64,
	args portsjobrunner.JobArgs,
) (domainjob.Job, error) {
	if f.runJobWithMetaFunc != nil {
		return f.runJobWithMetaFunc(ctx, startedBy, ownerTeams, args)
	}
	if f.runJobFunc != nil {
		return f.runJobFunc(ctx, startedBy.ID, args)
	}
	panic("RunJob not implemented")
}

type fakeLogger struct {
	infos    []string
	warnings []string
	errors   []string
}

func (l *fakeLogger) LogInfo(message string, extra ...any) {
	l.infos = append(l.infos, message)
}

func (l *fakeLogger) LogWarning(message string, extra ...any) {
	l.warnings = append(l.warnings, message)
}

func (l *fakeLogger) LogError(message string, extra ...any) {
	l.errors = append(l.errors, message)
}

type fakeAuthorizer struct {
	requireOwnerFunc func(
		ctx context.Context,
		repo repository.PermissionRepository,
		caller user.User,
		entity authz.Entity,
		opts ...authz.AuthorizerOption,
	) error
	requireAnyConsumerFunc func(
		ctx context.Context,
		repo repository.PermissionRepository,
		caller user.User,
		entity authz.Entity,
		opts ...authz.AuthorizerOption,
	) error
}

func (f fakeAuthorizer) RequireOwner(
	ctx context.Context,
	repo repository.PermissionRepository,
	caller user.User,
	entity authz.Entity,
	opts ...authz.AuthorizerOption,
) error {
	if f.requireOwnerFunc != nil {
		return f.requireOwnerFunc(ctx, repo, caller, entity, opts...)
	}
	return nil
}

func (f fakeAuthorizer) RequireAnyConsumer(
	ctx context.Context,
	repo repository.PermissionRepository,
	caller user.User,
	entity authz.Entity,
	opts ...authz.AuthorizerOption,
) error {
	if f.requireAnyConsumerFunc != nil {
		return f.requireAnyConsumerFunc(ctx, repo, caller, entity, opts...)
	}
	return nil
}

type fakeInfraRepo struct {
	repository.InfraRepository
	getByIDFunc func(ctx context.Context, id int64) (meta.WithMeta[domaininfra.Infra], error)
}

func (f fakeInfraRepo) Count(ctx context.Context, opts ...repository.QueryOption) (int, error) {
	panic("Count not implemented")
}

func (f fakeInfraRepo) GetList(
	ctx context.Context,
	opts ...repository.QueryOption,
) (repository.PaginatedList[meta.WithMeta[domaininfra.Infra]], error) {
	panic("GetList not implemented")
}

func (f fakeInfraRepo) GetByID(
	ctx context.Context,
	id int64,
) (meta.WithMeta[domaininfra.Infra], error) {
	if f.getByIDFunc != nil {
		return f.getByIDFunc(ctx, id)
	}
	return meta.NewMeta(
		domaininfra.Infra{ID: id, Name: "core", Team: meta.Link{ID: 1, Name: "NET"}},
		time.Time{},
		time.Time{},
	), nil
}

func (f fakeInfraRepo) Create(
	ctx context.Context,
	i domaininfra.Infra,
) (meta.WithMeta[domaininfra.Infra], error) {
	panic("Create not implemented")
}

func (f fakeInfraRepo) Update(
	ctx context.Context,
	i domaininfra.Infra,
	fields ...repository.InfraField,
) error {
	panic("Update not implemented")
}

func (f fakeInfraRepo) GetDeletePreview(ctx context.Context, id int64) (meta.DeletePreviewImpact, error) {
	panic("GetDeletePreview not implemented")
}

func (f fakeInfraRepo) Delete(ctx context.Context, id int64) error {
	panic("Delete not implemented")
}

func (f fakeInfraRepo) LockForUpdate(ctx context.Context, id int64) error {
	panic("LockForUpdate not implemented")
}

func (f fakeInfraRepo) ApplyDataSourceRefCountDelta(
	ctx context.Context,
	infraID int64,
	oldRefs, newRefs []int64,
) error {
	panic("ApplyDataSourceRefCountDelta not implemented")
}

type fakeTerraformProviderSchemaFiller struct {
	fillProviderSchemaFunc func(ctx context.Context, providerType *domainprovider.ProviderType) error
}

func (f fakeTerraformProviderSchemaFiller) FillProviderSchema(
	ctx context.Context,
	providerType *domainprovider.ProviderType,
) error {
	if f.fillProviderSchemaFunc != nil {
		return f.fillProviderSchemaFunc(ctx, providerType)
	}
	panic("FillProviderSchema not implemented")
}

func (f fakeTerraformProviderSchemaFiller) GetDiff(
	context.Context,
	*domaininfra.FullInfraScope,
	[]int64,
) (portsiac.Diff, error) {
	panic("GetDiff not implemented")
}

func (f fakeTerraformProviderSchemaFiller) GetImportResources(
	context.Context,
	*domaininfra.FullInfraScope,
	[]int64,
) ([]portsiac.ResourceRef, error) {
	panic("GetImportResources not implemented")
}

func (f fakeTerraformProviderSchemaFiller) Apply(context.Context, *domaininfra.FullInfraScope, []int64) error {
	panic("Apply not implemented")
}

func (f fakeTerraformProviderSchemaFiller) ApplyVerified(
	context.Context,
	*domaininfra.FullInfraScope,
	[]int64,
	[]byte,
) (portsiac.BlockOutputs, error) {
	panic("ApplyVerified not implemented")
}

func (f fakeTerraformProviderSchemaFiller) Import(
	context.Context,
	*domaininfra.FullInfraScope,
	[]portsiac.ImportResource,
) ([]portsiac.ImportResult, error) {
	panic("Import not implemented")
}

func fakeWithIaCAdapter(adapter portsiac.IaCAdapter) portsiac.WithIaCAdapter {
	return func(_ domaininfra.Infra, fn func(portsiac.IaCAdapter) error) error {
		return fn(adapter)
	}
}

var _ portslogger.Logger = (*fakeLogger)(nil)
