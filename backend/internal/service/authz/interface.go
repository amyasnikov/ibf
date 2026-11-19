package authz

import "github.com/amyasnikov/ibf/internal/domain/meta"

type Entity interface {
	GetID() int64
	GetType() meta.EntityType
}
