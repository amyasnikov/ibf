package repository

import "github.com/amyasnikov/iacinator/internal/domain/meta"

type DeletePreviewImpact struct {
	PreventingDeletion []DeletePreviewEntity
	CascadeDeleted     []DeletePreviewEntity
}

type DeletePreviewEntity struct {
	Entity meta.EntityType
	Items  []meta.Link
}
