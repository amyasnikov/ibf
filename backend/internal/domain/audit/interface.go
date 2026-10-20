package audit

import "github.com/amyasnikov/infrabuf/internal/domain/meta"

// Subject is an entity whose changes are audited.
type Subject interface {
	GetID() int64
	GetName() string
	GetType() meta.EntityType
	// Snapshot returns the audit representation of the entity without secret values.
	Snapshot() (any, error)
}

// secretHolder is a Subject whose secrets are audited by path only.
type secretHolder interface {
	// SecretValues maps JSON Pointers of present secrets, relative to the entity, to their values.
	SecretValues() (map[string]any, error)
}
