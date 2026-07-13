package infra

import (
	"fmt"
	"iter"

	"github.com/amyasnikov/iacinator/internal/domain/block"
	"github.com/amyasnikov/iacinator/internal/domain/provider"
)

// Infra Tenant aggregate for IaC
type FullInfraTenant struct {
	InfraTenant
	blockMap    map[int64]block.Block
	providerMap map[int64]provider.Provider
}

func NewFullInfraTenant(tenant InfraTenant, blocks []block.Block, providers []provider.Provider) FullInfraTenant {
	t := FullInfraTenant{
		InfraTenant: tenant,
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

func (t FullInfraTenant) ResolveProvider(id int64) (provider.Provider, error) {
	p, ok := t.providerMap[id]
	if !ok {
		return provider.Provider{}, fmt.Errorf("no provider with id %d found under tenant %s", id, t.Name)
	}
	return p, nil
}

func (t FullInfraTenant) ResolveBlock(id int64) (block.Block, error) {
	b, ok := t.blockMap[id]
	if !ok {
		return block.Block{}, fmt.Errorf("no block with id %d found under tenant %s", id, t.Name)
	}
	return b, nil
}

func (t FullInfraTenant) GetBlocks() iter.Seq[block.Block] {
	return func(yield func(block.Block) bool) {
		for id := range t.blockMap {
			if !yield(t.blockMap[id]) {
				return
			}
		}
	}
}
