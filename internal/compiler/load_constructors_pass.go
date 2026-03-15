package compiler

import (
	"fmt"
	"go/types"
	"strings"

	"github.com/tmilos/godi/pkg/core"
	"golang.org/x/tools/go/packages"
)

var _ core.CompilerPass = (*loadConstructorsPass)(nil)

type loadConstructorsPass struct{}

func (p *loadConstructorsPass) Process(cb core.ContainerBuilder) error {
	cbp, ok := cb.(core.ContainerBuilderWithPackages)
	if !ok {
		return ErrNotContainerBuilderWithPackages
	}

	return p.processInternal(cbp)
}

func (p *loadConstructorsPass) processInternal(cb core.ContainerBuilderWithPackages) error {
	for _, pkg := range cb.Packages() {
		if len(pkg.Errors) > 0 {
			continue
		}

		fmt.Println()
		fmt.Println(pkg.PkgPath)

		scope := pkg.Types.Scope()
		for _, name := range scope.Names() {
			obj := scope.Lookup(name)
			switch tt := obj.Type().(type) {
			case *types.Signature:
				p.handleFunction(cb, pkg, obj, tt)
			case *types.Named:
				switch ttt := tt.Underlying().(type) {
				case *types.Interface:
					p.handleInterface(cb, pkg, obj, ttt)
				case *types.Struct:
					p.handleStruct(cb, pkg, obj, ttt)
				}
			}
		}
	}
	return nil
}

func (p *loadConstructorsPass) handleStruct(cb core.ContainerBuilderWithPackages, pkg *packages.Package, obj types.Object, strct *types.Struct) {
	fmt.Printf("struct %s\n", obj.Name())
}

func (p *loadConstructorsPass) handleInterface(cb core.ContainerBuilderWithPackages, pkg *packages.Package, obj types.Object, intf *types.Interface) {
	fmt.Printf("interface %s\n", obj.Name())
}

func (p *loadConstructorsPass) handleFunction(cb core.ContainerBuilderWithPackages, pkg *packages.Package, obj types.Object, sig *types.Signature) {
	if !strings.HasPrefix(obj.Name(), "New") {
		return
	}
	if sig.Results().Len() == 0 || sig.Results().Len() > 2 {
		return
	}
	if sig.Results().Len() == 2 {
		if sig.Results().At(1).Type().String() != "error" {
			return
		}
	} else if sig.Results().At(0).Type().String() == "error" {
		return
	}

	fmt.Printf("function %s\n", obj.Name())

	result := sig.Results().At(0)
	id := result.Type().String()
	defn := cb.Get(id)
	if defn == nil {
		defn = &core.Definition{
			ForType: core.WrapType(core.ParseType(id)),
		}
	}
	defn.Constructor = core.WrapType(core.ParseType(fmt.Sprintf("%s.%s", pkg.PkgPath, obj.Name())))
	cb.Set(id, defn)
}
