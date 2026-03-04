package authz

import "github.com/amyasnikov/iacinator/internal/domain/meta"

type Entity interface {
	GetID() int64
	GetType() meta.EntityType
}
