package core

import (
	"strings"

	"gopkg.in/yaml.v3"
)

type Definition struct {
	ForType *TypeWrapper `yaml:"-"`

	Constructor *TypeWrapper `yaml:"constructor,omitempty"`

	FactoryType   *TypeWrapper `yaml:"factory,omitempty"`
	FactoryMethod string       `yaml:"factoryMethod,omitempty"`

	Calls []map[string][]string `yaml:"calls,omitempty"`

	HasError  bool                `yaml:"hasError,omitempty"`
	Arguments DefinitionArguments `yaml:"arguments,omitempty"`

	Abstract bool   `yaml:"abstract,omitempty"`
	Parent   string `yaml:"parent,omitempty"`

	Tags []Tag `yaml:"tags,omitempty"`
}

func (t *Definition) MarshalYAML() (interface{}, error) {
	node := &yaml.Node{
		Kind:    yaml.MappingNode,
		Content: []*yaml.Node{},
	}

	if t.Constructor != nil {
		if err := AddAnyToYamlNode(node, "constructor", t.Constructor); err != nil {
			return nil, err
		}
	}
	if t.FactoryType != nil {
		if err := AddAnyToYamlNode(node, "factory", t.FactoryType); err != nil {
			return nil, err
		}
	}
	if t.FactoryMethod != "" {
		if err := AddAnyToYamlNode(node, "factoryMethod", t.FactoryMethod); err != nil {
			return nil, err
		}
	}
	if len(t.Calls) > 0 {
		if err := AddAnyToYamlNode(node, "calls", t.Calls); err != nil {
			return nil, err
		}
	}
	if t.HasError {
		if err := AddAnyToYamlNode(node, "hasError", t.HasError); err != nil {
			return nil, err
		}
	}
	if len(t.Arguments) > 0 {
		if err := AddAnyToYamlNode(node, "arguments", t.Arguments); err != nil {
			return nil, err
		}
	}
	if t.Abstract {
		if err := AddAnyToYamlNode(node, "abstract", t.Abstract); err != nil {
			return nil, err
		}
	}
	if len(t.Parent) > 0 {
		if err := AddAnyToYamlNode(node, "parent", t.Parent); err != nil {
			return nil, err
		}
	}
	if len(t.Tags) > 0 {
		if err := AddAnyToYamlNode(node, "tags", t.Tags); err != nil {
			return nil, err
		}
	}
	return node, nil
}

type DefinitionArguments []any

func (da *DefinitionArguments) UnmarshalYAML(value *yaml.Node) error {
	data := []any{}
	if err := value.Decode(&data); err != nil {
		return err
	}
	for i, arg := range data {
		if str, ok := arg.(string); ok {
			if strings.HasPrefix(str, "@") {
				ref := Reference(str[1:])
				data[i] = ref
			}
		}
	}
	*da = data
	return nil
}

func (da DefinitionArguments) MarshalYAML() (interface{}, error) {
	result := make([]any, 0, len(da))
	for _, arg := range da {
		if ref, ok := arg.(Reference); ok {
			result = append(result, "@"+ref)
		} else {
			result = append(result, arg)
		}
	}
	return result, nil
}
