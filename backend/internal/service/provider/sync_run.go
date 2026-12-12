package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	domaininfra "github.com/amyasnikov/ibf/internal/domain/infra"
	"github.com/amyasnikov/ibf/internal/domain/job"
	"github.com/amyasnikov/ibf/internal/domain/meta"
	domainprovider "github.com/amyasnikov/ibf/internal/domain/provider"
	"github.com/amyasnikov/ibf/internal/ports/repository"
	"github.com/amyasnikov/ibf/internal/service/joblock"
)

// SyncRunService runs provider sync jobs. Each provider type is reconciled and committed on its own, and a failed
// type does not stop the others.
type SyncRunService struct {
	withUoWTX withSyncRunUoW
}

func NewSyncRunService(withUoWTX withSyncRunUoW) *SyncRunService {
	return &SyncRunService{withUoWTX: withUoWTX}
}

func (s *SyncRunService) Run(ctx context.Context, keeper *job.JobKeeper, args SyncArgs) error {
	var types []domainprovider.ProviderType
	if err := s.withUoWTX(ctx, func(uow SyncRunUoW) error {
		if _, err := ownedSyncInfra(ctx, uow, args.InfraID); err != nil {
			return err
		}
		var err error
		types, err = selectedSyncTypes(ctx, uow.ProviderTypeRepo(), args.InfraID, args.ProviderTypeIDs)
		return err
	}); err != nil {
		return err
	}

	results := make([]SyncTypeResult, 0, len(types))
	defer func() { keeper.SetOutput(SyncResult{ProviderTypes: results}) }()
	var failed int
	for i := range types {
		pt := &types[i]
		result := SyncTypeResult{ProviderType: pt.AsLink()}
		err := s.withUoWTX(ctx, func(uow SyncRunUoW) error {
			return syncProviderType(ctx, uow, args.InfraID, pt.ID, &result)
		})
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			failed++
			result = SyncTypeResult{ProviderType: pt.AsLink(), Error: syncTypeError(keeper, pt.ID, err)}
		}
		if err != nil || len(result.Conflicts) != 0 || len(result.Retained) != 0 {
			keeper.MarkPartiallyCompleted()
		}
		results = append(results, result)
	}
	if failed == len(types) {
		return errors.New("all selected provider types failed to sync")
	}
	return nil
}

func ownedSyncInfra(ctx context.Context, uow SyncRunUoW, infraID int64) (domaininfra.Infra, error) {
	item, err := uow.InfraRepo().GetByID(ctx, infraID)
	if err != nil {
		return domaininfra.Infra{}, err
	}
	if err := joblock.AssertOwned(item.Obj.LockedByJob, job.JobIDFromContext(ctx)); err != nil {
		return domaininfra.Infra{}, err
	}
	return item.Obj, nil
}

type inventoryError string

func (e inventoryError) Error() string { return string(e) }

func syncTypeError(keeper *job.JobKeeper, typeID int64, err error) string {
	if issue, ok := errors.AsType[inventoryError](err); ok {
		return issue.Error()
	}
	if validation, ok := errors.AsType[meta.EntityValidationError](err); ok {
		return validation.Error()
	}
	keeper.LogError("provider sync could not process the type", "provider_type_id", typeID)
	return "provider sync could not process the type"
}

func syncProviderType(ctx context.Context, uow SyncRunUoW, infraID, typeID int64, result *SyncTypeResult) error {
	i, err := ownedSyncInfra(ctx, uow, infraID)
	if err != nil {
		return err
	}
	if _, err := uow.ProviderTypeRepo().LockForSchedule(ctx, typeID); err != nil {
		return err
	}
	item, err := uow.ProviderTypeRepo().GetByID(ctx, typeID)
	if err != nil {
		return err
	}
	pt := item.Obj
	if pt.SyncRule == nil || !pt.SyncRule.Enabled || !pt.LockedByJob.IsEmpty() {
		return inventoryError("provider sync rule is unavailable or the provider schema is being refreshed")
	}
	if err := pt.ValidateSyncRule(*pt.SyncRule); err != nil {
		return err
	}
	file, err := uow.DataFileRepo().GetByDataSourceAndPath(ctx, i.ProviderSyncDataSource.ID, pt.SyncRule.Path)
	if errors.Is(err, repository.ErrNotFound) {
		return inventoryError(fmt.Sprintf("inventory file %q does not exist", pt.SyncRule.Path))
	}
	if err != nil {
		return err
	}
	providers, err := uow.ProviderRepo().GetList(ctx, repository.WithInfraID(infraID), repository.WithOrder("id"))
	if err != nil {
		return err
	}
	return reconcileInventory(ctx, uow.ProviderRepo(), infraID, pt, file.Obj.Data, meta.NoMeta(providers.Items), result)
}

func reconcileInventory(
	ctx context.Context,
	repo repository.ProviderRepository,
	infraID int64,
	pt domainprovider.ProviderType,
	data []byte,
	providers []domainprovider.Provider,
	result *SyncTypeResult,
) error {
	existing := make(map[string]*domainprovider.Provider, len(providers))
	for i := range providers {
		p := &providers[i]
		existing[p.Name] = p
	}
	desired, names, err := inventoryProviders(ctx, pt, data, existing, result)
	if err != nil {
		return err
	}
	// Inserts can acquire an infra foreign-key lock. Do them before locking existing providers.
	for i := range desired {
		p := &desired[i]
		if _, present := existing[p.Name]; !present {
			if _, err := repo.Create(ctx, infraID, *p); err != nil {
				if _, duplicate := errors.AsType[meta.DuplicateFieldError](err); duplicate {
					result.Conflicts = append(result.Conflicts, p.Name)
					continue
				}
				return err
			}
			result.Created++
		}
	}
	for i := range desired {
		p := &desired[i]
		if previous, present := existing[p.Name]; present {
			if err := updateSyncedProvider(ctx, repo, previous.ID, p.Values, result); err != nil {
				return err
			}
		}
	}
	for i := range providers {
		p := &providers[i]
		if p.Type.ID == pt.ID && p.ManagedBySync && !names[p.Name] {
			if err := removeMissingProvider(ctx, repo, *p, result); err != nil {
				return err
			}
		}
	}
	return nil
}

func inventoryProviders(
	ctx context.Context,
	pt domainprovider.ProviderType,
	data []byte,
	existing map[string]*domainprovider.Provider,
	result *SyncTypeResult,
) ([]domainprovider.Provider, map[string]bool, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	var records []map[string]any
	if err := decoder.Decode(&records); err != nil || records == nil ||
		!errors.Is(decoder.Decode(&struct{}{}), io.EOF) {
		return nil, nil, inventoryError("inventory must be a JSON array of objects")
	}
	desired := make([]domainprovider.Provider, 0, len(records))
	names := make(map[string]bool, len(records))
	for index, record := range records {
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}
		name, err := pt.SyncRule.RecordName(record)
		if err != nil {
			return nil, nil, inventoryError(fmt.Sprintf("record %d: %s", index, err))
		}
		if names[name] {
			return nil, nil, inventoryError(fmt.Sprintf("record %d has a duplicate provider name", index))
		}
		names[name] = true
		if prev, exists := existing[name]; exists && (prev.Type.ID != pt.ID || !prev.ManagedBySync) {
			result.Conflicts = append(result.Conflicts, name)
			continue
		}
		values, err := pt.SyncRule.RecordValues(record)
		if err != nil {
			return nil, nil, inventoryError(fmt.Sprintf("record %d: %s", index, err))
		}
		p := domainprovider.Provider{Name: name, Type: pt, Values: values, ManagedBySync: true}
		if err := p.Validate(); err != nil {
			return nil, nil, invalidInventoryProvider(index, err)
		}
		desired = append(desired, p)
	}
	return desired, names, nil
}

func invalidInventoryProvider(index int, err error) inventoryError {
	if validation, ok := errors.AsType[meta.EntityValidationError](err); ok && len(validation.FieldErrors) > 0 {
		field := validation.FieldErrors[0]
		if len(field.SchemaErrors) > 0 {
			return inventoryError(
				fmt.Sprintf("record %d: invalid provider value at %s", index, field.SchemaErrors[0].Path()),
			)
		}
		return inventoryError(fmt.Sprintf("record %d: invalid provider field %s", index, field.FieldName))
	}
	return inventoryError(fmt.Sprintf("record %d has invalid provider values", index))
}

func updateSyncedProvider(
	ctx context.Context,
	repo repository.ProviderRepository,
	id int64,
	values map[string]any,
	result *SyncTypeResult,
) error {
	if err := repo.LockForUpdate(ctx, id); err != nil {
		return err
	}
	changed, err := repo.UpdateSyncValues(ctx, id, values)
	if err != nil {
		return err
	}
	if changed {
		result.Updated++
	} else {
		result.Unchanged++
	}
	return nil
}

func removeMissingProvider(
	ctx context.Context,
	repo repository.ProviderRepository,
	p domainprovider.Provider,
	result *SyncTypeResult,
) error {
	// Scope defaults can change during sync. Lock the target before reading its references.
	if err := repo.LockForUpdate(ctx, p.ID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil
		}
		return err
	}
	impact, err := repo.GetSyncDeletePreview(ctx, p.ID)
	if err != nil {
		return err
	}
	if impact.PreventingDeletion.Total != 0 {
		result.Retained = append(
			result.Retained,
			SyncRetained{Provider: p.AsLink(), Blockers: impact.PreventingDeletion.Entities},
		)
		return nil
	}
	if err := repo.Delete(ctx, p.ID); err != nil {
		return err
	}
	result.Deleted++
	return nil
}
