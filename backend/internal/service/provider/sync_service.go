package provider

import (
	"context"
	"errors"
	"reflect"
	"slices"

	domaininfra "github.com/amyasnikov/ibf/internal/domain/infra"
	"github.com/amyasnikov/ibf/internal/domain/meta"
	domainprovider "github.com/amyasnikov/ibf/internal/domain/provider"
	"github.com/amyasnikov/ibf/internal/domain/user"
	"github.com/amyasnikov/ibf/internal/ports/repository"
	"github.com/amyasnikov/ibf/internal/service"
	serviceaudit "github.com/amyasnikov/ibf/internal/service/audit"
	"github.com/amyasnikov/ibf/internal/service/joblock"
	"github.com/amyasnikov/ibf/internal/service/jobs"
)

// SyncService manages an infra's provider sync configuration and schedules sync jobs.
type SyncService struct {
	withUoW    withSyncUoW
	withUoWTX  withSyncUoW
	authorizer infraOwnerAuthorizer
}

func NewSyncService(withReadUoW, withWriteUoW withSyncUoW, authorizer infraOwnerAuthorizer) *SyncService {
	return &SyncService{withUoW: withReadUoW, withUoWTX: withWriteUoW, authorizer: authorizer}
}

func (s *SyncService) GetConfig(ctx context.Context, caller user.User, id int64) (config SyncConfig, err error) {
	err = s.withUoW(ctx, func(uow SyncUoW) error {
		i, err := s.ownedInfra(ctx, uow, caller, id)
		if err != nil {
			return err
		}
		types, err := listSyncTypes(ctx, uow.ProviderTypeRepo(), id)
		if err != nil {
			return err
		}
		config = SyncConfig{DataSource: i.ProviderSyncDataSource, LockedByJob: i.LockedByJob, Rules: []SyncRuleEntry{}}
		for i := range types {
			if pt := &types[i]; pt.SyncRule != nil {
				config.Rules = append(config.Rules, SyncRuleEntry{ProviderType: pt.AsLink(), SyncRule: *pt.SyncRule})
			}
		}
		return nil
	})
	return config, err
}

// UpdateConfig changes the data source and replaces the rules when the request supplies them. A removed rule stops
// sync from managing the providers of its type.
func (s *SyncService) UpdateConfig(ctx context.Context, caller user.User, id int64, request SyncConfigUpdate) error {
	return s.withUoWTX(ctx, func(uow SyncUoW) error {
		if _, err := s.ownedInfra(ctx, uow, caller, id); err != nil {
			return err
		}
		rules, err := request.ruleMap()
		if err != nil {
			return err
		}
		current, err := lockAvailableInfra(ctx, uow, id)
		if err != nil {
			return err
		}
		types, err := listSyncTypes(ctx, uow.ProviderTypeRepo(), id)
		if err != nil {
			return err
		}
		next, err := nextSyncSource(ctx, uow.DataSourceRepo(), current, request.DataSource)
		if err != nil {
			return err
		}
		if next.ProviderSyncDataSource.IsEmpty() && hasSyncRules(types, rules) {
			return meta.NewEntityValErrorField("Provider sync", "data_source", "required while rules are configured")
		}
		recorder := serviceaudit.NewRecorder(uow.AuditRepo(), caller, serviceaudit.InfraPlacement(current))
		if err := saveSyncRules(ctx, uow, recorder, types, rules); err != nil {
			return err
		}
		if next.ProviderSyncDataSource.ID == current.ProviderSyncDataSource.ID {
			return nil
		}
		if err := uow.InfraRepo().Update(ctx, next, repository.InfraFieldProviderSyncDataSource); err != nil {
			return err
		}
		return recorder.Updated(ctx, current, next)
	})
}

func (s *SyncService) Schedule(
	ctx context.Context,
	caller user.User,
	id int64,
	request SyncRequest,
) (result jobs.Job, err error) {
	err = s.withUoWTX(ctx, func(uow SyncUoW) error {
		if _, err := s.ownedInfra(ctx, uow, caller, id); err != nil {
			return err
		}
		i, err := lockAvailableInfra(ctx, uow, id)
		if err != nil {
			return err
		}
		if err := joblock.RejectLockedScopes(ctx, uow.InfraRepo(), id); err != nil {
			return err
		}
		if _, err := selectedSyncTypes(ctx, uow.ProviderTypeRepo(), id, request.ProviderTypeIDs); err != nil {
			return err
		}
		if i.ProviderSyncDataSource.IsEmpty() {
			return meta.NewEntityValErrorField("Provider sync", "data_source", "is not configured")
		}
		started, err := joblock.Schedule(ctx, joblock.InfraLocker(uow.InfraRepo()), uow.JobRepo(), uow.JobRunner(),
			joblock.ScheduleInput{
				EntityID:   id,
				StartedBy:  caller.AsLink(),
				OwnerTeams: []int64{i.Team.ID},
				Args:       &SyncArgs{InfraID: id, ProviderTypeIDs: request.ProviderTypeIDs},
			})
		if err != nil {
			return err
		}
		recorder := serviceaudit.NewRecorder(uow.AuditRepo(), caller, serviceaudit.InfraPlacement(i))
		if err := recorder.Executed(ctx, i, started, request); err != nil {
			return err
		}
		result, err = jobs.MapJob(started)
		return err
	})
	return result, err
}

func (s *SyncService) ownedInfra(
	ctx context.Context,
	uow SyncUoW,
	caller user.User,
	id int64,
) (domaininfra.Infra, error) {
	item, err := uow.InfraRepo().GetByID(ctx, id)
	if err != nil {
		return domaininfra.Infra{}, err
	}
	return item.Obj, s.authorizer.RequireOwner(ctx, uow.PermissionRepo(), caller, item.Obj)
}

// lockAvailableInfra locks the infra row until the transaction ends and rejects it while a provider sync runs.
// Scope schedulers take the same row lock before they lock a scope.
func lockAvailableInfra(ctx context.Context, uow SyncUoW, id int64) (domaininfra.Infra, error) {
	if err := joblock.JobLockAvailable(ctx, joblock.InfraLocker(uow.InfraRepo()), uow.JobRepo(), id); err != nil {
		return domaininfra.Infra{}, err
	}
	item, err := uow.InfraRepo().GetByID(ctx, id)
	return item.Obj, err
}

func nextSyncSource(
	ctx context.Context,
	repo repository.DataSourceRepository,
	i domaininfra.Infra,
	source service.OptionalInt64,
) (domaininfra.Infra, error) {
	next := i
	if !source.IsSet() {
		return next, nil
	}
	next.ProviderSyncDataSource = meta.EmptyLink
	if source.ValuePtr() == nil {
		return next, nil
	}
	link, err := ownedSyncSource(ctx, repo, i.Team.ID, *source.ValuePtr())
	next.ProviderSyncDataSource = link
	return next, err
}

// hasSyncRules reports whether rules remain configured: the supplied rules, or the stored ones when rules is nil.
func hasSyncRules(types []domainprovider.ProviderType, rules map[int64]domainprovider.SyncRule) bool {
	if rules != nil {
		return len(rules) > 0
	}
	return slices.ContainsFunc(types, func(pt domainprovider.ProviderType) bool { return pt.SyncRule != nil })
}

// saveSyncRules replaces the rules of the infra's provider types with the supplied ones. A nil map keeps them.
func saveSyncRules(
	ctx context.Context,
	uow SyncUoW,
	recorder serviceaudit.Recorder,
	types []domainprovider.ProviderType,
	rules map[int64]domainprovider.SyncRule,
) error {
	if rules == nil {
		return nil
	}
	known := 0
	for i := range types {
		if _, ok := rules[types[i].ID]; ok {
			known++
		}
	}
	if known != len(rules) {
		return meta.NewEntityValErrorField("Provider sync", "rules", "provider types must belong to this infra")
	}
	for i := range types {
		pt := &types[i]
		rule, configured := rules[pt.ID]
		var err error
		switch {
		case configured:
			err = saveSyncRule(ctx, uow, recorder, pt.ID, &rule)
		case pt.SyncRule != nil:
			err = saveSyncRule(ctx, uow, recorder, pt.ID, nil)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func saveSyncRule(
	ctx context.Context,
	uow SyncUoW,
	recorder serviceaudit.Recorder,
	typeID int64,
	rule *domainprovider.SyncRule,
) error {
	// A running sync locks the same row while it reconciles the type.
	if _, err := uow.ProviderTypeRepo().LockForSchedule(ctx, typeID); err != nil {
		return err
	}
	item, err := uow.ProviderTypeRepo().GetByID(ctx, typeID)
	if err != nil {
		return err
	}
	current := item.Obj
	if reflect.DeepEqual(current.SyncRule, rule) {
		return nil
	}
	next := current
	next.SyncRule = rule
	if err := validateStoredSyncRule(next); err != nil {
		return err
	}
	if err := uow.ProviderTypeRepo().Update(ctx, next, repository.ProviderTypeFieldSyncRule); err != nil {
		return err
	}
	if rule == nil {
		if err := uow.ProviderRepo().ClearManagedBySync(ctx, typeID); err != nil {
			return err
		}
	}
	return recorder.Updated(ctx, current, next)
}

// validateStoredSyncRule fully validates an enabled rule. A disabled rule is a draft: it is checked only for parts
// that cannot go stale, so a rule whose schema or defaults changed can still be disabled.
func validateStoredSyncRule(pt domainprovider.ProviderType) error {
	switch {
	case pt.SyncRule == nil:
		return nil
	case pt.SyncRule.Enabled:
		return pt.ValidateSyncRule(*pt.SyncRule)
	default:
		return pt.SyncRule.Validate()
	}
}

func listSyncTypes(
	ctx context.Context,
	repo repository.ProviderTypeRepository,
	infraID int64,
) ([]domainprovider.ProviderType, error) {
	list, err := repo.GetList(ctx, repository.WithInfraID(infraID), repository.WithOrder("id"))
	return meta.NoMeta(list.Items), err
}

// selectedSyncTypes returns the types with enabled rules, limited to ids unless ids is nil.
func selectedSyncTypes(
	ctx context.Context,
	repo repository.ProviderTypeRepository,
	infraID int64,
	ids []int64,
) ([]domainprovider.ProviderType, error) {
	requested := make(map[int64]bool, len(ids))
	for _, id := range ids {
		if id <= 0 || requested[id] {
			return nil, meta.NewEntityValErrorField(
				"Provider sync",
				"provider_type_ids",
				"must contain unique positive IDs",
			)
		}
		requested[id] = true
	}
	types, err := listSyncTypes(ctx, repo, infraID)
	if err != nil {
		return nil, err
	}
	var selected []domainprovider.ProviderType
	for i := range types {
		if pt := &types[i]; pt.SyncRule != nil && pt.SyncRule.Enabled && (ids == nil || requested[pt.ID]) {
			selected = append(selected, *pt)
		}
	}
	if ids != nil && len(selected) != len(ids) {
		return nil, meta.NewEntityValErrorField(
			"Provider sync",
			"provider_type_ids",
			"all requested types must have enabled rules in this infra",
		)
	}
	if len(selected) == 0 {
		return nil, meta.NewEntityValErrorGeneral("Provider sync", "no enabled provider types selected")
	}
	return selected, nil
}

// ownedSyncSource rejects a data source outside the infra's team, which the database refuses to reference.
func ownedSyncSource(
	ctx context.Context,
	repo repository.DataSourceRepository,
	teamID, sourceID int64,
) (meta.Link, error) {
	source, err := repo.GetByID(ctx, sourceID)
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
