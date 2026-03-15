package compiler

import (
	"github.com/tmilos/godi/internal/builder"
	"github.com/tmilos/godi/pkg/core"
	"github.com/tmilos/godi/pkg/util"
)

var _ core.Compiler = (*compiler)(nil)

type compiler struct {
	passes *util.PriorityBag[core.CompilerPass]
}

func NewCompiler() core.Compiler {
	return &compiler{
		passes: util.NewPriorityBag[core.CompilerPass](),
	}
}

func NewCompilerWithStdPasses() core.Compiler {
	cmp := NewCompiler()

	cmp.AddPass(&loadPackagesPass{}, 10)

	cmp.AddPass(&loadAnnotationsPass{}, 100)
	cmp.AddPass(&loadConstructorsPass{}, 100)

	return cmp
}

func (c *compiler) AddPass(pass core.CompilerPass, priority int) {
	c.passes.Add(pass, priority)
}

func (c *compiler) Compile(cb core.ContainerBuilder) error {
	cb = builder.NewContainerBuilderWithPackages(cb)
	for pass := range c.passes.IterateAll() {
		if err := pass.Process(cb); err != nil {
			return err
		}
	}
	return nil
}
