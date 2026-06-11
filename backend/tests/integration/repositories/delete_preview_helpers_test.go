//go:build integration

package repositories

import "github.com/amyasnikov/iacinator/internal/domain/meta"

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
