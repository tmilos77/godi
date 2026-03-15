package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestModule(t *testing.T) {

	t.Run("DirToPackage", func(t *testing.T) {
		m := NewModuleInfo("/path/to/module", "github.com/user/module")

		testData := map[string]string{
			"/path/to/module":               "github.com/user/module",
			"/path/to/module/subpkg":        "github.com/user/module/subpkg",
			"/path/to/module/subpkg/nested": "github.com/user/module/subpkg/nested",
			"/some/other/path":              "",
		}

		for dir, expectedPkg := range testData {
			t.Run(dir, func(t *testing.T) {
				pkg, ok := m.DirToPackage(dir)
				if expectedPkg == "" {
					assert.False(t, ok, "expected no package")
				} else {
					assert.True(t, ok, "expected package")
					assert.Equal(t, expectedPkg, pkg)
				}
			})
		}
	})

	t.Run("PackageToDir", func(t *testing.T) {
		m := NewModuleInfo("/path/to/module", "github.com/user/module")

		testData := map[string]string{
			"github.com/user/module":               "/path/to/module",
			"github.com/user/module/subpkg":        "/path/to/module/subpkg",
			"github.com/user/module/subpkg/nested": "/path/to/module/subpkg/nested",
			"github.com/other/module":              "",
		}

		for packagePath, expectedDir := range testData {
			t.Run(packagePath, func(t *testing.T) {
				dir, ok := m.PackageToDir(packagePath)
				if expectedDir == "" {
					assert.False(t, ok, "expected no directory")
				} else {
					assert.True(t, ok, "expected directory")
					assert.Equal(t, expectedDir, dir)
				}
			})
		}
	})

	t.Run("ContainsPackage", func(t *testing.T) {
		m := NewModuleInfo("/path/to/module", "github.com/user/module")

		testData := map[string]bool{
			"github.com/user/module":               true,
			"github.com/user/module/subpkg":        true,
			"github.com/user/module/subpkg/nested": true,
			"github.com/other/module":              false,
		}

		for packagePath, expectedContains := range testData {
			actualContains := m.ContainsPackage(packagePath)
			assert.Equal(t, expectedContains, actualContains)
		}
	})

	t.Run("FullPackageToRelative", func(t *testing.T) {
		m := NewModuleInfo("/path/to/module", "github.com/user/module")

		testData := map[string]string{
			"github.com/user/module":               "",
			"github.com/user/module/subpkg":        "subpkg",
			"github.com/user/module/subpkg/nested": "subpkg/nested",
			"github.com/other/module":              "",
		}

		for packagePath, expectedRelPath := range testData {
			relPath, ok := m.FullPackageToRelative(packagePath)
			if expectedRelPath == "" && packagePath != "github.com/user/module" {
				assert.False(t, ok, "expected no relative path")
			} else {
				assert.True(t, ok, "expected relative path")
				assert.Equal(t, expectedRelPath, relPath)
			}
		}
	})

	t.Run("RelativeToFullPackage", func(t *testing.T) {
		m := NewModuleInfo("/path/to/module", "github.com/user/module")

		testData := map[string]string{
			"":              "github.com/user/module",
			"subpkg":        "github.com/user/module/subpkg",
			"subpkg/nested": "github.com/user/module/subpkg/nested",
		}

		for relPath, expectedPackagePath := range testData {
			packagePath := m.RelativeToFullPackage(relPath)
			assert.Equal(t, expectedPackagePath, packagePath)
		}
	})
}
