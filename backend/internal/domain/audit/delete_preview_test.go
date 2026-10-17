package audit

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/amyasnikov/infrabuf/internal/domain/meta"
)

func TestChangesFromDeletePreview(t *testing.T) {
	preview := meta.NewDeletePreview(
		meta.DeletePreviewTarget{Entity: meta.EntityTypeBlock, ID: 1, Name: "target"},
		meta.NewDeletePreviewImpact(
			[]meta.DeletePreviewEntity{{Entity: meta.EntityTypeBlock, Items: []meta.Link{{ID: 2, Name: "blocker"}}}},
			[]meta.DeletePreviewEntity{
				{Entity: meta.EntityTypeBlock, Items: []meta.Link{{ID: 3, Name: "child"}, {ID: 4, Name: "grandchild"}}},
				{Entity: meta.EntityTypeJob, Items: []meta.Link{{ID: 3, Name: "apply"}}},
			},
		),
	)
	require.Equal(t, []Change{
		{
			Op:   "remove",
			Path: "/block/3",
			Old:  meta.EntityLink{EntityType: meta.EntityTypeBlock, ID: 3, Name: "child"},
		},
		{
			Op:   "remove",
			Path: "/block/4",
			Old:  meta.EntityLink{EntityType: meta.EntityTypeBlock, ID: 4, Name: "grandchild"},
		},
		{
			Op:   "remove",
			Path: "/job/3",
			Old:  meta.EntityLink{EntityType: meta.EntityTypeJob, ID: 3, Name: "apply"},
		},
	}, ChangesFromDeletePreview(preview))
	require.Equal(t, []Change{}, ChangesFromDeletePreview(meta.DeletePreview{}))
}
