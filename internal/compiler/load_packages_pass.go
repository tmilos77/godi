package compiler

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/tmilos/godi/pkg/core"
	"github.com/tmilos/godi/pkg/util"
	"golang.org/x/mod/modfile"
	"golang.org/x/tools/go/packages"
)

var _ core.CompilerPass = (*loadPackagesPass)(nil)

var ErrNotContainerBuilderWithPackages = fmt.Errorf("container builder does not implement ContainerBuilderWithPackages")

type loadPackagesPass struct{}

func (p *loadPackagesPass) Process(cb core.ContainerBuilder) error {
	cbp, ok := cb.(core.ContainerBuilderWithPackages)
	if !ok {
		return ErrNotContainerBuilderWithPackages
	}

	return p.processInternal(cbp)
}

func (p *loadPackagesPass) processInternal(cb core.ContainerBuilderWithPackages) error {
	if err := p.scanModule(cb); err != nil {
		return fmt.Errorf("error reading go.mod: %w", err)
	}

	cfg := &packages.Config{
		Mode: packages.NeedName |
			packages.NeedSyntax |
			packages.NeedTypes |
			packages.NeedTypesInfo |
			packages.NeedDeps |
			packages.NeedFiles,
		Dir: cb.ModuleDir(),
	}
	pkgs, err := packages.Load(cfg, cb.Module().ModulePath()+"/...")
	if err != nil {
		return fmt.Errorf("failed to load packages: %w", err)
	}
	diPkgPath := path.Join(cb.Module().ModulePath(), "internal", "di")
	pkgs = util.FilterNot(pkgs, func(pkg *packages.Package) bool {
		return strings.HasPrefix(pkg.PkgPath, diPkgPath)
	})

	cb.SetPackages(pkgs)

	return nil
}

func (s *loadPackagesPass) scanModule(cb core.ContainerBuilderWithPackages) error {
	dd, err := filepath.Abs(cb.ModuleDir())
	if err != nil {
		return err
	}
	dir := filepath.Clean(dd)
	fi, err := os.Stat(dir)
	if err != nil {
		return err
	}
	if !fi.IsDir() {
		return fmt.Errorf("not a directory %s", dir)
	}
	b, err := os.ReadFile(path.Join(dir, "go.mod"))
	if err != nil {
		return err
	}

	f, err := modfile.Parse("go.mod", b, nil)
	if err != nil {
		return fmt.Errorf("error parsing go.mod: %w", err)
	}

	m := core.NewModule(f.Module.Mod.Path)
	cb.SetModule(m)
	cb.SetModuleDir(dir)

	return nil
}
