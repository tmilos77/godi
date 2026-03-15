package core

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

func TestDefinition(t *testing.T) {

	t.Run("YamlUnmarshal", func(t *testing.T) {
		txt := `
factory: github.com/tmilos/godi.AnotherTypeFactory
factoryMethod: Create
arguments:
  - "@*github.com/tmilos/godi.SomeType"
  - 42
  - true
tags:
  - simple.tag
  - name: complex.tag
    a: a
    x: 1
`
		defn := &Definition{}
		err := yaml.Unmarshal([]byte(txt), defn)
		require.NoError(t, err)

		assert.Equal(t, "github.com/tmilos/godi.AnotherTypeFactory", defn.FactoryType.String())
		assert.Equal(t, "Create", defn.FactoryMethod)

		assert.Len(t, defn.Arguments, 3)
		assert.Equal(t, Reference("*github.com/tmilos/godi.SomeType"), defn.Arguments[0])
		assert.Equal(t, 42, defn.Arguments[1])
		assert.Equal(t, true, defn.Arguments[2])

		assert.Len(t, defn.Tags, 2)
		assert.Equal(t, "simple.tag", defn.Tags[0].Name)
		assert.Nil(t, defn.Tags[0].Attributes)
		assert.Equal(t, "complex.tag", defn.Tags[1].Name)
		assert.Len(t, defn.Tags[1].Attributes, 2)
		assert.Equal(t, "a", defn.Tags[1].Attributes["a"])
		assert.Equal(t, 1, defn.Tags[1].Attributes["x"])
	})

	t.Run("YamlMarshal", func(t *testing.T) {
		defn := &Definition{
			FactoryType:   WrapType(ParseType("github.com/tmilos/godi.AnotherTypeFactory")),
			FactoryMethod: "Create",
			Arguments: DefinitionArguments{
				Reference("*github.com/tmilos/godi.SomeType"),
				42,
				true,
			},
			Tags: []Tag{
				{Name: "simple.tag", Attributes: TagAttributes{}},
				{Name: "complex.tag", Attributes: TagAttributes{
					"a": "a",
					"x": 1,
				}},
			},
		}
		b, err := yaml.Marshal(defn)
		require.NoError(t, err)

		expected := strings.TrimSpace(`
factory: github.com/tmilos/godi.AnotherTypeFactory
factoryMethod: Create
arguments:
    - '@*github.com/tmilos/godi.SomeType'
    - 42
    - true
tags:
    - simple.tag
    - name: complex.tag
      a: a
      x: 1
`)

		assert.Equal(t, expected, strings.TrimSpace(string(b)))
	})
}
