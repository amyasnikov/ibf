package block

import (
	"strings"

	"github.com/amyasnikov/infrabuf/internal/domain/meta"
)

type ScopeLink struct {
	ID            int64
	Name          string
	Deduplicator  string
	DedupIsSuffix bool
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

func (tl ScopeLink) nameWithDedup(name string) string {
	if tl.DedupIsSuffix {
		return tl.nameWithSuffix(name)
	}
	return tl.nameWithPrefix(name)
}

func (tl ScopeLink) nameWithSuffix(name string) string {
	if strings.HasSuffix(name, tl.Deduplicator) {
		return name
	}
	return name + tl.Deduplicator
}

func (tl ScopeLink) nameWithPrefix(name string) string {
	if strings.HasPrefix(name, tl.Deduplicator) {
		return name
	}
	return tl.Deduplicator + name
}
