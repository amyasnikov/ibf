package infra

import (
	"fmt"
	"iter"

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

func (t FullInfraScope) GetProviders() iter.Seq[provider.Provider] {
	return func(yield func(provider.Provider) bool) {
		for id := range t.providerMap {
			if !yield(t.providerMap[id]) {
				return
			}
		}
	}
}
