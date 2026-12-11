package provider

import (
	"context"
	"errors"
	"reflect"

	domaininfra "github.com/amyasnikov/ibf/internal/domain/infra"
	"github.com/amyasnikov/ibf/internal/domain/meta"
	domainprovider "github.com/amyasnikov/ibf/internal/domain/provider"
	"github.com/amyasnikov/ibf/internal/domain/user"
	"github.com/amyasnikov/ibf/internal/ports/repository"
	serviceaudit "github.com/amyasnikov/ibf/internal/service/audit"
	"github.com/amyasnikov/ibf/internal/service/joblock"
)

type SyncService struct {
	withUoWTX  withSyncUoW
	authorizer infraOwnerAuthorizer
}

func NewSyncService(withUoWTX withSyncUoW, authorizer infraOwnerAuthorizer) *SyncService {
	return &SyncService{withUoWTX: withUoWTX, authorizer: authorizer}
}

func (s *SyncService) GetConfig(ctx context.Context, caller user.User, id int64) (config SyncConfig, err error) {
	err = s.withUoWTX(ctx, func(uow SyncUoW) error {
		i, err := s.lockOwnedInfra(ctx, uow, caller, id)
		if err != nil {
			return err
		}
		types, err := listSyncTypes(ctx, uow, id)
		if err != nil {
			return err
		}
		config = SyncConfig{
			DataSource:  i.ProviderSyncDataSource,
			LockedByJob: i.LockedByJob,
			Rules:       []SyncRuleEntry{},
		}
		for i := range types {
			pt := &types[i]
			if pt.SyncRule != nil {
				config.Rules = append(config.Rules, SyncRuleEntry{ProviderType: pt.AsLink(), SyncRule: *pt.SyncRule})
			}
		}
		return nil
	})
	return config, err
}

func (s *SyncService) PatchConfig(ctx context.Context, caller user.User, id int64, request SyncConfigPatch) error {
	patches, err := rulePatches(request)
	if err != nil {
		return err
	}
	return s.withUoWTX(ctx, func(uow SyncUoW) error {
		current, err := s.lockOwnedInfra(ctx, uow, caller, id)
		if err != nil {
			return err
		}
		if err := joblock.RejectInfraLocked(current); err != nil {
			return err
		}
		next, err := patchSyncSource(ctx, uow, current, request)
		if err != nil {
			return err
		}
		types, err := listSyncTypes(ctx, uow, id)
		if err != nil {
			return err
		}
		return saveSyncConfig(ctx, uow, caller, current, next, types, patches)
	})
}

func (s *SyncService) lockOwnedInfra(
	ctx context.Context,
	uow SyncUoW,
	caller user.User,
	id int64,
) (domaininfra.Infra, error) {
	if err := uow.InfraRepo().LockForUpdate(ctx, id); err != nil {
		return domaininfra.Infra{}, err
	}
	if err := s.authorizer.RequireOwner(ctx, uow.PermissionRepo(), caller, domaininfra.Infra{ID: id}); err != nil {
		return domaininfra.Infra{}, err
	}
	item, err := uow.InfraRepo().GetByID(ctx, id)
	return item.Obj, err
}

func listSyncTypes(ctx context.Context, uow SyncUoW, id int64) ([]domainprovider.ProviderType, error) {
	list, err := uow.ProviderTypeRepo().GetList(ctx, repository.WithInfraID(id), repository.WithOrder("id"))
	return meta.NoMeta(list.Items), err
}

func rulePatches(request SyncConfigPatch) (map[int64]*SyncRulePatch, error) {
	patches := make(map[int64]*SyncRulePatch, len(request.UpsertRules)+len(request.RemoveRules))
	for _, patch := range request.UpsertRules {
		_, duplicate := patches[patch.ProviderTypeID]
		if duplicate || patch.ProviderTypeID <= 0 {
			return nil, meta.NewEntityValErrorField(
				"Provider sync",
				"upsert_rules",
				"provider type IDs must be positive and unique",
			)
		}
		patches[patch.ProviderTypeID] = &patch
	}
	for _, id := range request.RemoveRules {
		_, duplicate := patches[id]
		if duplicate || id <= 0 {
			return nil, meta.NewEntityValErrorField(
				"Provider sync",
				"remove_rules",
				"provider type IDs must be positive and appear only once",
			)
		}
		patches[id] = nil
	}
	return patches, nil
}

func patchSyncSource(
	ctx context.Context,
	uow SyncUoW,
	i domaininfra.Infra,
	request SyncConfigPatch,
) (domaininfra.Infra, error) {
	next := i
	if !request.DataSource.IsSet() {
		if !i.ProviderSyncDataSource.IsEmpty() {
			_, err := ownedSyncSource(ctx, uow, i.Team.ID, i.ProviderSyncDataSource.ID)
			return next, err
		}
		return next, nil
	}
	next.ProviderSyncDataSource = meta.EmptyLink
	if id := request.DataSource.ValuePtr(); id != nil {
		source, err := ownedSyncSource(ctx, uow, i.Team.ID, *id)
		if err != nil {
			return next, err
		}
		next.ProviderSyncDataSource = source
	}
	if next.ProviderSyncDataSource.ID != i.ProviderSyncDataSource.ID {
		if err := rejectManagedProviders(ctx, uow, "data_source", repository.WithInfraID(i.ID)); err != nil {
			return next, err
		}
	}
	return next, nil
}

func ownedSyncSource(ctx context.Context, uow SyncUoW, teamID, sourceID int64) (meta.Link, error) {
	source, err := uow.DataSourceRepo().GetByID(ctx, sourceID)
	if errors.Is(err, repository.ErrNotFound) || (err == nil && source.GetLink("Team").ID != teamID) {
		return meta.EmptyLink, meta.NewEntityValErrorField(
			"Provider sync",
			"data_source",
			"must be a data source owned by the infra's team",
		)
	}
	if err != nil {
		return meta.EmptyLink, err
	}
	return meta.Link{ID: source.Obj.ID, Name: source.Obj.Name}, nil
}

func rejectManagedProviders(ctx context.Context, uow SyncUoW, field string, filter repository.QueryOption) error {
	count, err := uow.ProviderRepo().Count(ctx, filter, repository.WithEqFilter("managed_by_sync", true))
	if err != nil {
		return err
	}
	if count > 0 {
		return meta.NewEntityValErrorField("Provider sync", field, "cannot change while providers are managed by sync")
	}
	return nil
}

func saveSyncConfig(
	ctx context.Context,
	uow SyncUoW,
	caller user.User,
	current, next domaininfra.Infra,
	types []domainprovider.ProviderType,
	patches map[int64]*SyncRulePatch,
) error {
	recorder := serviceaudit.NewRecorder(uow.AuditRepo(), caller, serviceaudit.InfraPlacement(current))
	sourceChanged := current.ProviderSyncDataSource.ID != next.ProviderSyncDataSource.ID
	for i := range types {
		pt := &types[i]
		patch, changed := patches[pt.ID]
		if changed {
			rule, err := saveSyncRule(ctx, uow, recorder, next, pt.ID, patch)
			if err != nil {
				return err
			}
			pt.SyncRule = rule
			delete(patches, pt.ID)
		}
		if pt.SyncRule == nil {
			continue
		}
		if next.ProviderSyncDataSource.IsEmpty() {
			return meta.NewEntityValErrorField("Provider sync", "data_source", "required while rules are configured")
		}
		if sourceChanged && pt.SyncRule.Enabled {
			if err := requireSyncFile(ctx, uow, next.ProviderSyncDataSource.ID, pt.SyncRule.Path); err != nil {
				return err
			}
		}
	}
	if len(patches) != 0 {
		return meta.NewEntityValErrorGeneral("Provider sync", "all rule provider types must belong to this infra")
	}
	if !sourceChanged {
		return nil
	}
	if err := uow.InfraRepo().Update(ctx, next, repository.InfraFieldProviderSyncDataSource); err != nil {
		return err
	}
	return recorder.Updated(ctx, current, next)
}

func saveSyncRule(
	ctx context.Context,
	uow SyncUoW,
	recorder serviceaudit.Recorder,
	i domaininfra.Infra,
	typeID int64,
	patch *SyncRulePatch,
) (*domainprovider.SyncRule, error) {
	if _, err := uow.ProviderTypeRepo().LockForSchedule(ctx, typeID); err != nil {
		return nil, err
	}
	item, err := uow.ProviderTypeRepo().GetByID(ctx, typeID)
	if err != nil {
		return nil, err
	}
	current := item.Obj
	next := current
	next.SyncRule = applySyncRulePatch(current.SyncRule, patch)
	if reflect.DeepEqual(current.SyncRule, next.SyncRule) {
		return next.SyncRule, nil
	}
	if current.SyncRule != nil && (next.SyncRule == nil || next.SyncRule.Path != current.SyncRule.Path) {
		if err := rejectManagedProviders(ctx, uow, "path", repository.WithProviderTypeID(typeID)); err != nil {
			return nil, err
		}
	}
	if next.SyncRule != nil && !disableOnly(current.SyncRule, next.SyncRule) {
		if err := validateSyncRuleConfig(ctx, uow, next, i.ProviderSyncDataSource.ID); err != nil {
			return nil, err
		}
	}
	if err := uow.ProviderTypeRepo().Update(ctx, next, repository.ProviderTypeFieldSyncRule); err != nil {
		return nil, err
	}
	return next.SyncRule, recorder.Updated(ctx, current, next)
}

func applySyncRulePatch(current *domainprovider.SyncRule, patch *SyncRulePatch) *domainprovider.SyncRule {
	if patch == nil {
		return nil
	}
	rule := domainprovider.SyncRule{Fields: []domainprovider.FieldBinding{}}
	if current != nil {
		rule = *current
	}
	if patch.Enabled != nil {
		rule.Enabled = *patch.Enabled
	}
	if patch.Path != nil {
		rule.Path = *patch.Path
	}
	if patch.NamePath != nil {
		rule.NamePath = *patch.NamePath
	}
	if patch.Fields != nil {
		rule.Fields = *patch.Fields
	}
	return &rule
}

func disableOnly(current, next *domainprovider.SyncRule) bool {
	if current == nil || next.Enabled {
		return false
	}
	disabled := *current
	disabled.Enabled = false
	return reflect.DeepEqual(&disabled, next)
}

func validateSyncRuleConfig(ctx context.Context, uow SyncUoW, pt domainprovider.ProviderType, sourceID int64) error {
	if !pt.LockedByJob.IsEmpty() {
		return meta.LockedError(meta.EntityTypeProviderType, pt.ID, pt.LockedByJob)
	}
	if err := pt.ValidateSyncRule(*pt.SyncRule); err != nil {
		return err
	}
	return requireSyncFile(ctx, uow, sourceID, pt.SyncRule.Path)
}

func requireSyncFile(ctx context.Context, uow SyncUoW, sourceID int64, path string) error {
	if sourceID == 0 {
		return meta.NewEntityValErrorField("Provider sync", "data_source", "required while rules are configured")
	}
	_, err := uow.DataFileRepo().GetByDataSourceAndPath(ctx, sourceID, path)
	if errors.Is(err, repository.ErrNotFound) {
		return meta.NewEntityValErrorField("Provider sync rule", "path", "file does not exist in the data source")
	}
	return err
}
