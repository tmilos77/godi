package compiler

import (
	"testing"

	"github.com/tmilos/godi/pkg/core"
)

func TestLoadConstructorsPass(t *testing.T) {
	s := newCompilerPackagesStdTestSuite([]compilerPackagesStdTestCase{
		{
			"../../examples/basic",
			map[string]*core.Definition{
				"*github.com/tmilos/godi/examples/basic/pkg/config.Config": {
					Constructor: core.ParseTypeWrapped("github.com/tmilos/godi/examples/basic/pkg/svc.NewConfig"),
				},
				"github.com/tmilos/godi/examples/basic/pkg/svc.Service": {
					Constructor: core.ParseTypeWrapped("github.com/tmilos/godi/examples/basic/pkg/svc.NewService"),
				},
				"*github.com/tmilos/godi/examples/basic/pkg.AppFactory": {
					Constructor: core.ParseTypeWrapped("github.com/tmilos/godi/examples/basic/pkg.NewAppFactory"),
				},
			},
		},
	})
	s.AddPass(&loadPackagesPass{}, 100)
	s.AddPass(&loadConstructorsPass{}, 200)
	s.Test(t)
}
