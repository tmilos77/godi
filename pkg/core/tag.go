package core

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

type Tag struct {
	Name       string
	Attributes TagAttributes
}

type TagAttributes map[string]any

func (t *Tag) UnmarshalYAML(value *yaml.Node) error {
	if value.Kind == yaml.ScalarNode {
		t.Name = value.Value
		return nil
	}
	if value.Kind == yaml.MappingNode {
		data := map[string]interface{}{}
		if err := value.Decode(&data); err != nil {
			return err
		}
		for k, v := range data {
			if k == "name" {
				s, ok := v.(string)
				if !ok {
					return fmt.Errorf("tag name must be a string")
				}
				t.Name = s
			} else {
				if t.Attributes == nil {
					t.Attributes = TagAttributes{}
				}
				t.Attributes[k] = v
			}
		}
		return nil
	}
	return fmt.Errorf("yaml tag must be string scalar for tag name, or sequence with one mandatory element for tag name, and second optional for attributes, but got yaml kind %d", value.Kind)
}


func (t Tag) MarshalYAML() (interface{}, error) {
	if len(t.Attributes) == 0 {
		return t.Name, nil
	}

	node := &yaml.Node{
		Kind: yaml.MappingNode,
		Content: []*yaml.Node{
			{Kind: yaml.ScalarNode, Value: "name"},
			{Kind: yaml.ScalarNode, Value: t.Name},
		},
	}

	for k, v := range t.Attributes {
		if err := AddAnyToYamlNode(node, k, v); err != nil {
			return nil, err
		}
	}
	return node, nil
}
