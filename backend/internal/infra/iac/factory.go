package iac

import (
	"fmt"

	domaininfra "github.com/amyasnikov/iacinator/internal/domain/infra"
	portsiac "github.com/amyasnikov/iacinator/internal/ports/iac"
)

type IaCAdapterFactory struct {
	fileMaterializer FileMaterializer
	adapterMap       map[domaininfra.InfraType]func(domaininfra.Infra, FileMaterializer) (portsiac.IaCAdapter, error)
}

func NewIaCAdapterFactory(fileMaterializer FileMaterializer) *IaCAdapterFactory {
	return &IaCAdapterFactory{
		fileMaterializer: fileMaterializer,
		adapterMap: map[domaininfra.InfraType]func(
			domaininfra.Infra,
			FileMaterializer,
		) (portsiac.IaCAdapter, error){
			domaininfra.InfraTypeTerraform: func(
				infra domaininfra.Infra,
				materializeFile FileMaterializer,
			) (portsiac.IaCAdapter, error) {
				return NewTerraformAdapter(infra.Executable, nil, materializeFile)
			},
		},
	}
}

func (f *IaCAdapterFactory) WithAdapter(infra domaininfra.Infra, fn func(portsiac.IaCAdapter) error) error {
	adapterFn, ok := f.adapterMap[infra.Type]
	if !ok {
		return fmt.Errorf("unsupported iac adapter %q", infra.Type)
	}
	adapter, err := adapterFn(infra, f.fileMaterializer)
	if err != nil {
		return err
	}
	return fn(adapter)
}
