package core

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

func TestTag(t *testing.T) {

	t.Run("yaml unmarshal one tag", func(t *testing.T) {
		t.Run("yaml unmarshal from scalar", func(t *testing.T) {
			txt := "tag.name"
			tag := &Tag{}
			err := yaml.Unmarshal([]byte(txt), tag)
			assert.NoError(t, err)
			assert.Equal(t, tag.Name, "tag.name")
			assert.Nil(t, tag.Attributes)
		})
	})

	t.Run("yaml unmarshal tag array", func(t *testing.T) {

		t.Run("yaml unmarshal from scalar", func(t *testing.T) {
			txt := `
- tag.one
- tag.two
`
			var tags []Tag
			err := yaml.Unmarshal([]byte(txt), &tags)
			assert.NoError(t, err)
			assert.Len(t, tags, 2)
			assert.Equal(t, tags[0].Name, "tag.one")
			assert.Nil(t, tags[0].Attributes)
			assert.Equal(t, tags[1].Name, "tag.two")
			assert.Nil(t, tags[1].Attributes)
		})

		t.Run("yaml unmarshal from array of struct with one tag", func(t *testing.T) {
			txt := `
- name: first.tag
  x:
  a: aaa
  b: 123
  c:
- second.tag
`
			var tags []Tag
			err := yaml.Unmarshal([]byte(txt), &tags)
			assert.NoError(t, err)
			assert.Len(t, tags, 2)

			tag := tags[0]
			assert.Equal(t, tag.Name, "first.tag")
			assert.NotNil(t, tag.Attributes)
			assert.Len(t, tag.Attributes, 4)
			assert.Contains(t, tag.Attributes, "x")
			assert.Equal(t, tag.Attributes["x"], nil)
			assert.Contains(t, tag.Attributes, "a")
			assert.Equal(t, tag.Attributes["a"], "aaa")
			assert.Contains(t, tag.Attributes, "b")
			assert.Equal(t, tag.Attributes["b"], 123)
			assert.Contains(t, tag.Attributes, "c")
			assert.Equal(t, tag.Attributes["c"], nil)

			tag = tags[1]
			assert.Equal(t, tag.Name, "second.tag")
			assert.Nil(t, tag.Attributes)
		})
	})

	t.Run("yaml marshal", func(t *testing.T) {
		testCases := []struct {
			yaml     string
			expected Tag
		}{
			{`simple.tag`, Tag{Name: "simple.tag"}},
			{"name: complex.tag\na: a\nx: 1", Tag{Name: "complex.tag", Attributes: TagAttributes{"a": "a", "x": 1}}},
		}

		for _, tc := range testCases {
			t.Run(tc.yaml, func(t *testing.T) {
				tag := &Tag{}
				err := yaml.Unmarshal([]byte(tc.yaml), tag)
				require.NoError(t, err)
				assert.Equal(t, tc.expected, *tag)
			})
		}
	})
}
