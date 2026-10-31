//go:build integration

package repositories

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amyasnikov/infrabuf/internal/domain/meta"
)

func previewEntity(section meta.DeletePreviewSection, entity meta.EntityType) (meta.DeletePreviewEntity, bool) {
	for _, item := range section.Entities {
		if item.Entity == entity {
			return item, true
		}
	}
	return meta.DeletePreviewEntity{}, false
}

func previewLinkIDs(entity meta.DeletePreviewEntity) []int64 {
	res := make([]int64, 0, len(entity.Items))
	for _, item := range entity.Items {
		res = append(res, item.ID)
	}
	return res
}

func requireDeletionBlocked(t *testing.T, err error) {
	t.Helper()
	var expected interface {
		ErrorKind() meta.ErrorKind
	}
	require.ErrorAs(t, err, &expected)
	assert.Equal(t, meta.ErrorKindDeletionBlocked, expected.ErrorKind())
}
