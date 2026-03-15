package builder

import (
	_ "embed"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tmilos/godi/pkg/core"
	"gopkg.in/yaml.v3"
)

//go:embed test_fixtures/container_builder.yaml
var yamlFixture string

func TestContainerBuilder(t *testing.T) {

	t.Run("load from yaml", func(t *testing.T) {
		cb := NewContainerBuilder(".")
		err := yaml.Unmarshal([]byte(yamlFixture), cb)
		require.NoError(t, err)

		assert.Len(t, cb.GetParameters(), 4)
		assert.Equal(t, "value_a", cb.GetParameters()["param_a"])
		assert.Equal(t, 123, cb.GetParameters()["param_c"])
		assert.Equal(t, false, cb.GetParameters()["param_d"])

		assert.Len(t, cb.GetServices(), 4)

		require.True(t, cb.Has("github.com/tmilos/godi.Config"))
		svcConfig := cb.Get("github.com/tmilos/godi.Config")
		assert.Equal(t, "github.com/tmilos/godi.Config", svcConfig.ForType.String())
		assert.Equal(t, "github.com/tmilos/godi.NewConfig", svcConfig.Constructor.String())
		assert.Len(t, svcConfig.Arguments, 0)
		assert.False(t, svcConfig.HasError)

		require.True(t, cb.Has("*github.com/tmilos/godi.SomeType"))
		svcSomeType := cb.Get("*github.com/tmilos/godi.SomeType")
		assert.Equal(t, "*github.com/tmilos/godi.SomeType", svcSomeType.ForType.String())
		assert.Equal(t, "github.com/tmilos/godi.NewSomeType", svcSomeType.Constructor.String())
		require.Len(t, svcSomeType.Arguments, 2)
		assert.Equal(t, core.Reference("github.com/tmilos/godi.Config"), svcSomeType.Arguments[0])
		assert.Equal(t, "%param_a%", svcSomeType.Arguments[1])
		assert.True(t, svcSomeType.HasError)
		require.Len(t, svcSomeType.Tags, 2)
		assert.Equal(t, "simple.tag", svcSomeType.Tags[0].Name)
		require.Len(t, svcSomeType.Tags[0].Attributes, 0)
		assert.Equal(t, "complex.tag", svcSomeType.Tags[1].Name)
		require.Len(t, svcSomeType.Tags[1].Attributes, 2)
		assert.Contains(t, svcSomeType.Tags[1].Attributes, "a")
		assert.Equal(t, "a", svcSomeType.Tags[1].Attributes["a"])
		assert.Contains(t, svcSomeType.Tags[1].Attributes, "x")
		assert.Equal(t, 1, svcSomeType.Tags[1].Attributes["x"])

		require.True(t, cb.Has("github.com/tmilos/godi.AnotherTypeFactory"))
		svcAnotherTypeFactory := cb.Get("github.com/tmilos/godi.AnotherTypeFactory")
		assert.Equal(t, "github.com/tmilos/godi.AnotherTypeFactory", svcAnotherTypeFactory.ForType.String())
		assert.Equal(t, "github.com/tmilos/godi.NewAnotherTypeFactory", svcAnotherTypeFactory.Constructor.String())
		require.Len(t, svcAnotherTypeFactory.Arguments, 1)
		assert.Equal(t, "%param_b%", svcAnotherTypeFactory.Arguments[0])

		require.True(t, cb.Has("*github.com/tmilos/godi.AnotherType"))
		svcAnotherType := cb.Get("*github.com/tmilos/godi.AnotherType")
		assert.Equal(t, "*github.com/tmilos/godi.AnotherType", svcAnotherType.ForType.String())
		assert.Equal(t, "github.com/tmilos/godi.AnotherTypeFactory", svcAnotherType.FactoryType.String())
		assert.Equal(t, "Create", svcAnotherType.FactoryMethod)
		require.Len(t, svcAnotherType.Arguments, 3)
		assert.Equal(t, core.Reference("*github.com/tmilos/godi.SomeType"), svcAnotherType.Arguments[0])
		assert.Equal(t, 42, svcAnotherType.Arguments[1])
		assert.Equal(t, true, svcAnotherType.Arguments[2])
	})

	t.Run("save to yaml", func(t *testing.T) {
		expected := map[string]interface{}{}
		err := yaml.Unmarshal([]byte(yamlFixture), expected)
		require.NoError(t, err)

		cb := NewContainerBuilder(".")
		err = yaml.Unmarshal([]byte(yamlFixture), cb)
		require.NoError(t, err)

		bb, err := yaml.Marshal(cb)
		require.NoError(t, err)
		actual := map[string]interface{}{}
		err = yaml.Unmarshal(bb, actual)
		require.NoError(t, err)

		assert.Equal(t, expected, actual)
	})
}
