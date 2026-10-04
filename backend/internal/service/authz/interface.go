package authz

import "github.com/amyasnikov/infrabuf/internal/domain/meta"

type Entity interface {
	GetID() int64
	GetType() meta.EntityType
}
