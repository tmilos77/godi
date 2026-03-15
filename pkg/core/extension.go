package core

type Extension interface {
	Alias() string
	DefaultConfig() any
	Load(config any, cb ContainerBuilder) error
}
