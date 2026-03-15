package core

type Module string

func NewModule(modulePath string) Module {
	return Module(modulePath)
}

func (m Module) ModulePath() string {
	return string(m)
}
