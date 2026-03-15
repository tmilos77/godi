package compiler

import "github.com/tmilos/godi/pkg/core"

type detectCyclesPass struct{}

var _ core.CompilerPass = (*detectCyclesPass)(nil)

func (p *detectCyclesPass) Process(cb core.ContainerBuilder) error {
	// detect cycles in the dependency graph
	//TODO implement me
	panic("implement me")
}
