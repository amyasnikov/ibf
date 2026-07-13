package iac

import (
	"fmt"

	domaininfra "github.com/amyasnikov/iacinator/internal/domain/infra"
	portsiac "github.com/amyasnikov/iacinator/internal/ports/iac"
)

type IaCAdapterFactory struct {
	moduleMaterializer ModuleMaterializer
	adapterMap map[domaininfra.InfraType]func(domaininfra.Infra, ModuleMaterializer) (portsiac.IaCAdapter, error)
}


func (f *IaCAdapterFactory) WithAdapter(infra domaininfra.Infra, fn func(portsiac.IaCAdapter) error) error {
	adapterFn, ok := f.adapterMap[infra.Type]
	if !ok {
		return fmt.Errorf("unsupported iac adapter %q", infra.Type)
	}
	adapter, err := adapterFn(infra, f.moduleMaterializer)
	if err != nil {
		return err
	}
	return fn(adapter)
}
