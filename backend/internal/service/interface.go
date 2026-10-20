package service

import (
	"context"

	"github.com/amyasnikov/infrabuf/internal/domain/meta"
)

type deletePreviewRepo interface {
	GetDeletePreview(ctx context.Context, id int64) (meta.DeletePreviewImpact, error)
}

type namedEntity interface {
	GetID() int64
	GetName() string
	GetType() meta.EntityType
}
