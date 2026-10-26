package block

import (
	"github.com/amyasnikov/infrabuf/internal/domain/meta"
)

type ScopeLink struct {
	ID           int64
	Name         string
	Deduplicator string
	Infra        meta.Link
}

func (tl ScopeLink) AsLink() meta.Link {
	if tl.ID == 0 {
		return meta.EmptyLink
	}
	return meta.Link{ID: tl.ID, Name: tl.Name}
}

func (tl ScopeLink) AsEntityLink() meta.EntityLink {
	return meta.EntityLink{EntityType: meta.EntityTypeInfraScope, ID: tl.ID, Name: tl.Name}
}
