package service

import (
	"github.com/amyasnikov/iacinator/internal/domain/meta"
	"github.com/amyasnikov/iacinator/internal/ports/repository"
)

type DeletePreview struct {
	Target             DeletePreviewTarget  `json:"target"`
	CanDelete          bool                 `json:"can_delete"`
	PreventingDeletion DeletePreviewSection `json:"preventing_deletion"`
	CascadeDeleted     DeletePreviewSection `json:"cascade_deleted"`
}

type DeletePreviewTarget struct {
	Entity meta.EntityType `json:"entity"`
	ID     int64           `json:"id"`
	Name   string          `json:"name"`
}

type DeletePreviewSection struct {
	Total    int                   `json:"total"`
	Entities []DeletePreviewEntity `json:"entities"`
}

type DeletePreviewEntity struct {
	Entity meta.EntityType     `json:"entity"`
	Total  int                 `json:"total"`
	Items  []DeletePreviewItem `json:"items"`
}

type DeletePreviewItem struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func NewDeletePreview(
	target DeletePreviewTarget,
	preventingDeletion []DeletePreviewEntity,
	cascadeDeleted []DeletePreviewEntity,
) DeletePreview {
	preventingSection := NewDeletePreviewSection(preventingDeletion)
	cascadeSection := NewDeletePreviewSection(cascadeDeleted)
	return DeletePreview{
		Target:             target,
		CanDelete:          preventingSection.Total == 0,
		PreventingDeletion: preventingSection,
		CascadeDeleted:     cascadeSection,
	}
}

func NewDeletePreviewFromImpact(
	target DeletePreviewTarget,
	impact repository.DeletePreviewImpact,
) DeletePreview {
	return NewDeletePreview(
		target,
		mapDeletePreviewEntities(impact.PreventingDeletion),
		mapDeletePreviewEntities(impact.CascadeDeleted),
	)
}

func NewDeletePreviewSection(entities []DeletePreviewEntity) DeletePreviewSection {
	if entities == nil {
		entities = []DeletePreviewEntity{}
	}
	total := 0
	for i := range entities {
		if entities[i].Items == nil {
			entities[i].Items = []DeletePreviewItem{}
		}
		entities[i].Total = len(entities[i].Items)
		total += entities[i].Total
	}
	return DeletePreviewSection{
		Total:    total,
		Entities: entities,
	}
}

func mapDeletePreviewEntities(items []repository.DeletePreviewEntity) []DeletePreviewEntity {
	res := make([]DeletePreviewEntity, 0, len(items))
	for _, item := range items {
		res = append(res, DeletePreviewEntity{
			Entity: item.Entity,
			Items:  mapDeletePreviewItems(item.Items),
		})
	}
	return res
}

func mapDeletePreviewItems(items []meta.Link) []DeletePreviewItem {
	res := make([]DeletePreviewItem, 0, len(items))
	for _, item := range items {
		res = append(res, DeletePreviewItem{
			ID:   item.ID,
			Name: item.Name,
		})
	}
	return res
}
