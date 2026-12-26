package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"

	mapset "github.com/deckarep/golang-set/v2"

	domaininfra "github.com/amyasnikov/ibf/internal/domain/infra"
	"github.com/amyasnikov/ibf/internal/domain/job"
	"github.com/amyasnikov/ibf/internal/domain/meta"
	domainprovider "github.com/amyasnikov/ibf/internal/domain/provider"
	"github.com/amyasnikov/ibf/internal/ports/repository"
	"github.com/amyasnikov/ibf/internal/service/joblock"
	"github.com/amyasnikov/ibf/internal/utils"
)

// SyncRunService runs provider sync jobs. Each provider type is reconciled and committed on its own, and a failed
// type does not stop the others.
type SyncRunService struct {
	withUoWTX withSyncRunUoW
}

func NewSyncRunService(withUoWTX withSyncRunUoW) *SyncRunService {
	return &SyncRunService{withUoWTX: withUoWTX}
}

func (s *SyncRunService) SyncProviders(ctx context.Context, keeper *job.JobKeeper, args SyncArgs) error {
	// The job lock keeps the infra and its sync data source unchanged until the job ends, so read them once.
	var (
		infra domaininfra.Infra
		types []domainprovider.ProviderType
	)
	if err := s.withUoWTX(ctx, func(uow SyncRunUoW) error {
		var err error
		if infra, err = ownedSyncInfra(ctx, uow, args.InfraID); err != nil {
			return err
		}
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
			return syncProviderType(ctx, uow, infra, pt.ID, &result)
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

func syncProviderType(
	ctx context.Context,
	uow SyncRunUoW,
	infra domaininfra.Infra,
	typeID int64,
	result *SyncTypeResult,
) error {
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
	file, err := uow.DataFileRepo().GetByDataSourceAndPath(ctx, infra.ProviderSyncDataSource.ID, pt.SyncRule.File)
	if errors.Is(err, repository.ErrNotFound) {
		return inventoryError(fmt.Sprintf("inventory file %q does not exist", pt.SyncRule.File))
	}
	if err != nil {
		return err
	}
	providers, err := uow.ProviderRepo().GetList(ctx, repository.WithInfraID(infra.ID), repository.WithOrder("id"))
	if err != nil {
		return err
	}
	return reconcileInventory(
		ctx,
		uow.ProviderRepo(),
		infra.ID,
		pt,
		file.Obj.Data,
		meta.NoMeta(providers.Items),
		result,
	)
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
	desired, err := inventoryProviders(ctx, pt, data, providers, result)
	if err != nil {
		return err
	}
	// An insert takes a key-share lock on the infra row, and block template writes hold that row lock while they
	// reference providers. Insert before locking any existing provider, or the two can deadlock.
	listed, err := createInventoryProviders(ctx, repo, infraID, desired, result)
	if err != nil {
		return err
	}
	var managed []domainprovider.Provider
	for i := range providers {
		if providers[i].Type.ID == pt.ID && providers[i].ManagedBySync {
			managed = append(managed, providers[i])
		}
	}
	// A provider deleted or released from sync since the list was read is not locked, and sync leaves it alone.
	locked, err := repo.LockManagedBySync(ctx, pt.ID, providerIDs(managed))
	if err != nil {
		return err
	}
	listedIDs := mapset.NewSetWithSize[int64](len(listed))
	updates := make([]domainprovider.Provider, 0, len(listed))
	for i := range listed {
		listedIDs.Add(listed[i].ID)
		if locked.Contains(listed[i].ID) {
			updates = append(updates, listed[i])
		}
	}
	changed, err := repo.BulkUpdateSyncValues(ctx, updates)
	if err != nil {
		return err
	}
	result.Updated, result.Unchanged = changed, len(updates)-changed
	missing := slices.DeleteFunc(managed, func(p domainprovider.Provider) bool {
		return listedIDs.Contains(p.ID) || !locked.Contains(p.ID)
	})
	return removeMissingProviders(ctx, repo, missing, result)
}

// createInventoryProviders inserts the providers new to the infra and returns the listed providers that exist.
func createInventoryProviders(
	ctx context.Context,
	repo repository.ProviderRepository,
	infraID int64,
	desired []domainprovider.Provider,
	result *SyncTypeResult,
) ([]domainprovider.Provider, error) {
	var added, listed []domainprovider.Provider
	for i := range desired {
		if desired[i].ID == 0 {
			added = append(added, desired[i])
		} else {
			listed = append(listed, desired[i])
		}
	}
	created, err := repo.BulkCreate(ctx, infraID, added)
	if err != nil {
		return nil, err
	}
	for i := range added {
		// another transaction took the name after the provider list was read
		if !created.Contains(added[i].Name) {
			result.Conflicts = append(result.Conflicts, added[i].Name)
			continue
		}
		result.Created++
	}
	return listed, nil
}

func inventoryProviders(
	ctx context.Context,
	pt domainprovider.ProviderType,
	data []byte,
	providers []domainprovider.Provider,
	result *SyncTypeResult,
) ([]domainprovider.Provider, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	var records []map[string]any
	if err := decoder.Decode(&records); err != nil || records == nil ||
		!errors.Is(decoder.Decode(&struct{}{}), io.EOF) {
		return nil, inventoryError("inventory must be a JSON array of objects")
	}
	existing := make(map[string]*domainprovider.Provider, len(providers))
	for i := range providers {
		existing[providers[i].Name] = &providers[i]
	}
	desired := make([]domainprovider.Provider, 0, len(records))
	names := mapset.NewSetWithSize[string](len(records))
	for index, record := range records {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		name, err := pt.SyncRule.RecordName(record)
		if err != nil {
			return nil, inventoryError(fmt.Sprintf("record %d: %s", index, err))
		}
		if !names.Add(name) {
			return nil, inventoryError(fmt.Sprintf("record %d has a duplicate provider name", index))
		}
		prev, exists := existing[name]
		if exists && (prev.Type.ID != pt.ID || !prev.ManagedBySync) {
			result.Conflicts = append(result.Conflicts, name)
			continue
		}
		values := pt.SyncRule.RecordValues(record)
		p := domainprovider.Provider{Name: name, Type: pt, Values: values, ManagedBySync: true}
		if err := p.Validate(); err != nil {
			return nil, invalidInventoryProvider(index, err)
		}
		if exists {
			p.ID = prev.ID
		}
		desired = append(desired, p)
	}
	return desired, nil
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

// removeMissingProviders deletes the locked providers the inventory no longer lists, except those still in use. The
// lock keeps new references, such as a scope default, away until the transaction ends.
func removeMissingProviders(
	ctx context.Context,
	repo repository.ProviderRepository,
	missing []domainprovider.Provider,
	result *SyncTypeResult,
) error {
	previews, err := repo.GetSyncDeletePreviews(ctx, providerIDs(missing))
	if err != nil {
		return err
	}
	deletable := make([]int64, 0, len(missing))
	for i := range missing {
		p := &missing[i]
		if preview, blocked := previews[p.ID]; blocked {
			result.Retained = append(
				result.Retained,
				SyncRetained{Provider: p.AsLink(), Blockers: preview.PreventingDeletion.Entities},
			)
			continue
		}
		deletable = append(deletable, p.ID)
	}
	if err := repo.BulkDelete(ctx, deletable); err != nil {
		return err
	}
	result.Deleted = len(deletable)
	return nil
}

func providerIDs(providers []domainprovider.Provider) []int64 {
	return utils.ConvertSlice(providers, func(p domainprovider.Provider) (int64, bool) {
		return p.ID, true
	})
}
