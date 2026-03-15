package core

import (
	"golang.org/x/tools/go/packages"
	"gopkg.in/yaml.v3"
)

type ContainerBuilder interface {
	ModuleDir() string
	SetModuleDir(dir string)

	GetParameters() map[string]any
	GetParameter(name string) any

	GetServices() ContainerBuilderServices
	Has(name string) bool
	Get(name string) *Definition
	Set(name string, definition *Definition)
}

type ContainerBuilderWithPackages interface {
	ContainerBuilder
	Packages() []*packages.Package
	SetPackages([]*packages.Package)
	Module() Module
	SetModule(Module)
}

type ContainerBuilderServices map[string]*Definition

func (cbs *ContainerBuilderServices) UnmarshalYAML(value *yaml.Node) error {
	data := map[string]*Definition{}
	if err := value.Decode(&data); err != nil {
		return err
	}
	for k, v := range data {
		v.ForType = WrapType(ParseType(k))
		(*cbs)[k] = v
	}
	return nil
}
