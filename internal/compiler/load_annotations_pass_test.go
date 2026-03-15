package compiler

import (
	"testing"
)

func TestLoadAnnotationsPass(t *testing.T) {
	s := newCompilerPackagesStdTestSuite([]compilerPackagesStdTestCase{
		{
			path: "../../examples/basic",
		},
	})
	s.AddPass(&loadPackagesPass{}, 100)
	s.AddPass(&loadAnnotationsPass{}, 200)
	s.Test(t)
}
