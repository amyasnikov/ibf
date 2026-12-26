package provider

import (
	"context"
	"testing"

	mapset "github.com/deckarep/golang-set/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amyasnikov/ibf/internal/domain/meta"
	domainprovider "github.com/amyasnikov/ibf/internal/domain/provider"
)

func TestReconcileInventoryActsOnlyOnLockedProviders(t *testing.T) {
	pt := domainprovider.ProviderType{ID: 1, SyncRule: &domainprovider.SyncRule{
		Enabled:  true,
		File:     "devices.json",
		NamePath: "/name",
		Fields:   []domainprovider.FieldBinding{{FieldName: "host", Path: "/host"}},
	}}
	other := domainprovider.ProviderType{ID: 2}
	providers := []domainprovider.Provider{
		{ID: 1, Name: "kept", Type: pt, ManagedBySync: true},
		{ID: 2, Name: "deleted-since-read", Type: pt, ManagedBySync: true},
		{ID: 3, Name: "in-use", Type: pt, ManagedBySync: true},
		{ID: 4, Name: "released-since-read", Type: pt, ManagedBySync: true},
		{ID: 5, Name: "removed", Type: pt, ManagedBySync: true},
		{ID: 6, Name: "manual", Type: pt},
		{ID: 7, Name: "foreign", Type: other, ManagedBySync: true},
	}
	inventory := `[{"name":"kept","host":"a"},{"name":"deleted-since-read","host":"b"},{"name":"new"},
		{"name":"taken-since-read"},{"name":"manual"}]`
	scopes := []meta.DeletePreviewEntity{{Entity: meta.EntityTypeInfraScope, Items: []meta.Link{{ID: 9}}}}
	repo := &fakeSyncProviderRepo{
		created:  mapset.NewSet("new"),
		locked:   mapset.NewSet[int64](1, 3, 5),
		changed:  1,
		previews: map[int64]meta.DeletePreviewImpact{3: meta.NewDeletePreviewImpact(scopes, nil)},
	}
	var result SyncTypeResult

	err := reconcileInventory(context.Background(), repo, 10, pt, []byte(inventory), providers, &result)

	require.NoError(t, err)
	assert.Equal(t, []string{
		"BulkCreate", "LockManagedBySync", "BulkUpdateSyncValues", "GetSyncDeletePreviews", "BulkDelete",
	}, repo.calls, "inserts come before any provider lock")
	assert.Equal(t, []string{"new", "taken-since-read"}, repo.createdNames)
	assert.Equal(t, []int64{1, 2, 3, 4, 5}, repo.lockedIDs)
	assert.Equal(t, []int64{1}, repo.updatedIDs)
	assert.Equal(t, []int64{3, 5}, repo.previewedIDs)
	assert.Equal(t, []int64{5}, repo.deletedIDs)
	assert.Equal(t, 1, result.Created)
	assert.Equal(t, 1, result.Updated)
	assert.Zero(t, result.Unchanged)
	assert.Equal(t, 1, result.Deleted)
	assert.Equal(t, []string{"manual", "taken-since-read"}, result.Conflicts)
	require.Len(t, result.Retained, 1)
	assert.Equal(t, int64(3), result.Retained[0].Provider.ID)
	assert.Equal(t, scopes, result.Retained[0].Blockers)
}
