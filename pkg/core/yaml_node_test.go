package core

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

func TestAnyToYamlNode(t *testing.T) {
	t.Run("string value", func(t *testing.T) {
		node, err := AnyToYamlNode("hello")
		require.NoError(t, err)
		assert.Equal(t, yaml.ScalarNode, node.Kind)
		assert.Equal(t, "hello", node.Value)
	})

	t.Run("integer value", func(t *testing.T) {
		node, err := AnyToYamlNode(42)
		require.NoError(t, err)
		assert.Equal(t, yaml.ScalarNode, node.Kind)
		assert.Equal(t, "42", node.Value)
	})

	t.Run("bool value", func(t *testing.T) {
		node, err := AnyToYamlNode(true)
		require.NoError(t, err)
		assert.Equal(t, yaml.ScalarNode, node.Kind)
		assert.Equal(t, "true", node.Value)
	})

	t.Run("nil value", func(t *testing.T) {
		node, err := AnyToYamlNode(nil)
		require.NoError(t, err)
		assert.Equal(t, yaml.ScalarNode, node.Kind)
		assert.Equal(t, "null", node.Value)
	})

	t.Run("map value", func(t *testing.T) {
		node, err := AnyToYamlNode(map[string]any{"a": 1})
		require.NoError(t, err)
		assert.Equal(t, yaml.MappingNode, node.Kind)
		assert.NotEmpty(t, node.Content)
	})

	t.Run("slice value", func(t *testing.T) {
		node, err := AnyToYamlNode([]any{"x", "y"})
		require.NoError(t, err)
		assert.Equal(t, yaml.SequenceNode, node.Kind)
		require.Len(t, node.Content, 2)
		assert.Equal(t, "x", node.Content[0].Value)
		assert.Equal(t, "y", node.Content[1].Value)
	})

	t.Run("result is not DocumentNode", func(t *testing.T) {
		node, err := AnyToYamlNode("any value")
		require.NoError(t, err)
		assert.NotEqual(t, yaml.DocumentNode, node.Kind)
	})
}

func TestAddAnyToYamlNode(t *testing.T) {
	t.Run("appends key-value pair to mapping node", func(t *testing.T) {
		parent := &yaml.Node{Kind: yaml.MappingNode}
		err := AddAnyToYamlNode(parent, "myKey", "hello")
		require.NoError(t, err)
		require.Len(t, parent.Content, 2)
		assert.Equal(t, yaml.ScalarNode, parent.Content[0].Kind)
		assert.Equal(t, "myKey", parent.Content[0].Value)
		assert.Equal(t, yaml.ScalarNode, parent.Content[1].Kind)
		assert.Equal(t, "hello", parent.Content[1].Value)
	})

	t.Run("appends multiple key-value pairs", func(t *testing.T) {
		parent := &yaml.Node{Kind: yaml.MappingNode}
		require.NoError(t, AddAnyToYamlNode(parent, "a", "first"))
		require.NoError(t, AddAnyToYamlNode(parent, "b", 2))
		require.NoError(t, AddAnyToYamlNode(parent, "c", true))
		require.Len(t, parent.Content, 6)
		assert.Equal(t, "a", parent.Content[0].Value)
		assert.Equal(t, "first", parent.Content[1].Value)
		assert.Equal(t, "b", parent.Content[2].Value)
		assert.Equal(t, "2", parent.Content[3].Value)
		assert.Equal(t, "c", parent.Content[4].Value)
		assert.Equal(t, "true", parent.Content[5].Value)
	})

	t.Run("appends map value", func(t *testing.T) {
		parent := &yaml.Node{Kind: yaml.MappingNode}
		err := AddAnyToYamlNode(parent, "nested", map[string]any{"k": "v"})
		require.NoError(t, err)
		require.Len(t, parent.Content, 2)
		assert.Equal(t, "nested", parent.Content[0].Value)
		assert.Equal(t, yaml.MappingNode, parent.Content[1].Kind)
	})

	t.Run("value node is not DocumentNode", func(t *testing.T) {
		parent := &yaml.Node{Kind: yaml.MappingNode}
		require.NoError(t, AddAnyToYamlNode(parent, "x", "val"))
		assert.NotEqual(t, yaml.DocumentNode, parent.Content[1].Kind)
	})
}
