package block

import "strings"

type TenantLink struct {
	ID            int64
	Name          string
	Deduplicator  string
	DedupIsSuffix bool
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
