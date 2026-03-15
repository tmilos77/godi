package core

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"gopkg.in/yaml.v3"
)

func TestType(t *testing.T) {

	t.Run("UnmarshalYAML", func(t *testing.T) {
		testData := []struct {
			txt string
			tp  Type
		}{
			{"github.com/tmilos/godi.MyType", NewType(NewPackage("github.com/tmilos/godi"), "MyType")},
			{`"*github.com/tmilos/godi.MyType"`, NewPointerToType(NewType(NewPackage("github.com/tmilos/godi"), "MyType"))},
			{`"*MyType"`, NewPointerToType(NewType(NewPackage(""), "MyType"))},
			{"error", NewType(NewPackage(""), "error")},
			{`"**github.com/tmilos/godi.MyType"`, NewPointerToType(NewPointerToType(NewType(NewPackage("github.com/tmilos/godi"), "MyType")))},
		}

		for _, data := range testData {
			t.Run(data.txt, func(t *testing.T) {
				var tp Type
				tp = &TypeWrapper{}
				err := yaml.Unmarshal([]byte(data.txt), tp)
				assert.NoError(t, err)
				assert.NotEmpty(t, tp.String())
				assert.Equal(t, data.tp.String(), tp.String())
			})
		}
	})

	t.Run("PointerToType", func(t *testing.T) {

		t.Run("WithAlias", func(t *testing.T) {
			a := NewPointerToType(NewType(NewPackage("github.com/tmilos/godi"), "MyType"))
			b := a.WithAlias("alias")
			txt := b.String()
			assert.Equal(t, "*alias.MyType", txt)
		})

	})

	t.Run("ParseType", func(t *testing.T) {
		testData := []struct {
			input   string
			pkg     string
			tp      string
			pointer bool
		}{
			{"github.com/tmilos/godi", "", "", false},
			{"***********github.com/tmilos/godi.MyType", "", "", false},

			{"github.com/tmilos/godi.MyType", "github.com/tmilos/godi", "MyType", false},
			{"*github.com/tmilos/godi.MyType", "github.com/tmilos/godi", "MyType", true},
			{"*MyType", "", "MyType", true},
			{"error", "", "error", false},
		}

		for _, data := range testData {
			t.Run(data.input, func(t *testing.T) {
				tp := ParseType(data.input)
				if data.pkg == "" && data.tp == "" {
					assert.Nil(t, tp)
					return
				}
				assert.Equal(t, data.pkg, tp.Package().PackagePath())
				assert.Equal(t, data.tp, tp.TypeName())
				assert.Equal(t, data.pointer, tp.IsPointer())
			})
		}
	})

	t.Run("WithAlias", func(t *testing.T) {
		a := NewType(NewPackage("github.com/tmilos/godi"), "MyType")
		b := a.WithAlias("alias")
		txt := b.String()
		assert.Equal(t, "alias.MyType", txt)
	})

}
