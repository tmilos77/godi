package compiler

import (
	"fmt"

	"github.com/tmilos/godi/internal/marker"
	"github.com/tmilos/godi/pkg/core"
)

type loadAnnotationsPass struct{}

var _ core.CompilerPass = (*loadAnnotationsPass)(nil)

func (p *loadAnnotationsPass) Process(cb core.ContainerBuilder) error {
	cbp, ok := cb.(core.ContainerBuilderWithPackages)
	if !ok {
		return ErrNotContainerBuilderWithPackages
	}

	return p.processInternal(cbp)
}

func (p *loadAnnotationsPass) processInternal(cb core.ContainerBuilderWithPackages) error {
	for _, pkg := range cb.Packages() {
		if len(pkg.Errors) > 0 {
			continue
		}

		loadedAnnotations := marker.LoadPackageAnnotations(pkg, "+godi:")
		if err := marker.ProcessAnnotations(cb, loadedAnnotations); err != nil {
			return fmt.Errorf("process annotations for package %s: %w", pkg.PkgPath, err)
		}
	}
	return nil
}
