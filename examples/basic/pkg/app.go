package pkg

// A comment before imports

import (
	mysvc "github.com/tmilos/godi/examples/basic/pkg/svc"
)

// App is the main application interface. A comment at the beginning of the file below imports.

//+godi:noop above godi:factory related to App interface
// +godi:factory:*github.com/tmilos/godi/examples/basic/pkg.AppFactory,CreateApp

// App interface
// second line of App interface
//
// +godi:noop in the godoc of App interface
type App interface {
	Run(a, b int) int
}

// +godi:argument:1:config.something - related to NewApp function

func NewAppFactory(s mysvc.Service, _ string) *AppFactory {
	return &AppFactory{
		s: s,
	}
}

type AppFactory struct {
	s mysvc.Service
}

func (f *AppFactory) CreateApp() App {
	return newApp(f.s)
}

// newApp is the constructor for App interface. A comment before the NewApp function.
// +godi:noop before newApp function
func newApp(s mysvc.Service) App {
	return &app{
		svc: s,
	}
}

// app is the implementation of App interface. A comment before the app struct.
// +godi:noop before app struct
type app struct {
	svc mysvc.Service
}

func (a *app) Run(x, y int) int {
	return a.svc.Sum(x, y)
}
