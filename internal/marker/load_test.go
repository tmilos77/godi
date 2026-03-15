package marker

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"golang.org/x/tools/go/packages"
)

func TestLoadPackageAnnotations(t *testing.T) {
	testData := []struct {
		pkgPath             string
		expectedAnnotations map[string][]string
	}{
		{
			"github.com/tmilos/godi/examples/annotations/basic",
			map[string][]string{
				"github.com/tmilos/godi/examples/annotations/basic.SomeInterface": {
					"+godi:noop above SomeInterface godoc - related to SomeInterface",
					"+godi:noop in the godoc of SomeInterface interface",
				},
				"github.com/tmilos/godi/examples/annotations/basic.SomeStruct": {
					"+godi:noop above SomeStruct godoc - related to SomeStruct struct",
					"+godi:noop in the godoc of SomeStruct struct",
				},
				"github.com/tmilos/godi/examples/annotations/basic.NewSomeInterface": {
					"+godi:noop above NewSomeInterface godoc - related to NewSomeInterface function",
					"+godi:noop before NewSomeInterface function",
				},
			},
		},
	}

	for _, td := range testData {
		title := strings.TrimPrefix(strings.TrimPrefix(strings.TrimPrefix(td.pkgPath, "../"), "../"), "../")
		t.Run(title, func(t *testing.T) {
			cfg := &packages.Config{
				Mode: packages.NeedName |
					packages.NeedSyntax |
					packages.NeedTypes |
					packages.NeedTypesInfo |
					packages.NeedDeps |
					packages.NeedFiles,
			}
			pkgs, err := packages.Load(cfg, td.pkgPath+"/...")
			assert.NoError(t, err)
			for _, pkg := range pkgs {
				if pkg.Name != td.pkgPath {
					continue
				}
				if len(pkg.Errors) > 0 {
					assert.Failf(t, "package %s has errors: %v", pkg.PkgPath, pkg.Errors)
					continue
				}

				actualAnnotations := LoadPackageAnnotations(pkg, "+godi")
				assert.Equal(t, td.expectedAnnotations, actualAnnotations)
				return
			}
		})
	}
}
