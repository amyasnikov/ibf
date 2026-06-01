package block

import (
	"strings"

	"github.com/amyasnikov/iacinator/internal/domain/meta"
)

type TenantLink struct {
	ID            int64
	Name          string
	Deduplicator  string
	DedupIsSuffix bool
}

func (tl TenantLink) AsLink() meta.Link {
	if tl.ID == 0 {
		return meta.EmptyLink
	}
	return meta.Link{ID: tl.ID, Name: tl.Name}
}

func (tl TenantLink) nameWithDedup(name string) string {
	if tl.DedupIsSuffix {
		return tl.nameWithSuffix(name)
	}
	return tl.nameWithPrefix(name)
}

func (tl TenantLink) nameWithSuffix(name string) string {
	if strings.HasSuffix(name, tl.Deduplicator) {
		return name
	}
	return name + tl.Deduplicator
}

func (tl TenantLink) nameWithPrefix(name string) string {
	if strings.HasPrefix(name, tl.Deduplicator) {
		return name
	}
	return tl.Deduplicator + name
}
