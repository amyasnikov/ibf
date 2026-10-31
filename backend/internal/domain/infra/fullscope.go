package infra

import (
	"fmt"
	"iter"

	mapset "github.com/deckarep/golang-set/v2"

	"github.com/amyasnikov/infrabuf/internal/domain/block"
	"github.com/amyasnikov/infrabuf/internal/domain/provider"
)

// Infra Scope aggregate for IaC
type FullInfraScope struct {
	InfraScope
	blockMap    map[int64]block.Block
	providerMap map[int64]provider.Provider
}

func NewFullInfraScope(scope InfraScope, blocks []block.Block, providers []provider.Provider) FullInfraScope {
	if scope.StateProviderIDs == nil {
		scope.StateProviderIDs = mapset.NewSet[int64]()
	}
	t := FullInfraScope{
		InfraScope:  scope,
		blockMap:    make(map[int64]block.Block, len(blocks)),
		providerMap: make(map[int64]provider.Provider, len(providers)),
	}
	for i := range blocks {
		b := blocks[i]
		t.blockMap[b.ID] = b
	}
	for i := range providers {
		p := providers[i]
		t.providerMap[p.ID] = p
	}
	return t
}

func (t FullInfraScope) ResolveProvider(id int64) (provider.Provider, error) {
	p, ok := t.providerMap[id]
	if !ok {
		return provider.Provider{}, fmt.Errorf("no provider with id %d found under scope %s", id, t.Name)
	}
	return p, nil
}

// ResolveProviderByName finds an infra provider by its name, which is unique per infra.
func (t FullInfraScope) ResolveProviderByName(name string) (provider.Provider, bool) {
	for id := range t.providerMap {
		if t.providerMap[id].Name == name {
			return t.providerMap[id], true
		}
	}
	return provider.Provider{}, false
}

// ConfigProviderIDs returns the IDs of the providers the scope's blocks may be configured with: the values of
// their provider fields and the scope's default provider.
func (t FullInfraScope) ConfigProviderIDs() mapset.Set[int64] {
	ids := mapset.NewSet[int64]()
	if t.DefaultProvider != nil {
		ids.Add(t.DefaultProvider.ID)
	}
	for blk := range t.GetBlocks() {
		for bf := range blk.GetModuleFields() {
			if _, ok := bf.Field.(block.ProviderField); ok && bf.HasValue() {
				if id := bf.ValueOrDefaultInt64(); id != 0 {
					ids.Add(id)
				}
			}
		}
	}
	return ids
}

func (t FullInfraScope) ResolveBlock(id int64) (block.Block, error) {
	b, ok := t.blockMap[id]
	if !ok {
		return block.Block{}, fmt.Errorf("no block with id %d found under scope %s", id, t.Name)
	}
	return b, nil
}

func (t FullInfraScope) GetBlocks() iter.Seq[block.Block] {
	return func(yield func(block.Block) bool) {
		for id := range t.blockMap {
			if !yield(t.blockMap[id]) {
				return
			}
		}
	}
}
