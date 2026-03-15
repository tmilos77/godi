package core

type Compiler interface {
	AddPass(pass CompilerPass, priority int)
	Compile(cb ContainerBuilder) error
}

type CompilerPass interface {
	Process(cb ContainerBuilder) error
}
