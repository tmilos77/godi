package core

import "gopkg.in/yaml.v3"

// AnyToYamlNode converts any value to a *yaml.Node by marshaling and unmarshaling it.
// The DocumentNode wrapper that yaml.Unmarshal adds is automatically unwrapped.
func AnyToYamlNode(v any) (*yaml.Node, error) {
	node := &yaml.Node{}
	b, err := yaml.Marshal(v)
	if err != nil {
		return nil, err
	}
	if err := yaml.Unmarshal(b, node); err != nil {
		return nil, err
	}
	// yaml.Unmarshal wraps in a DocumentNode; unwrap it
	if node.Kind == yaml.DocumentNode && len(node.Content) == 1 {
		node = node.Content[0]
	}
	return node, nil
}

// AddAnyToYamlNode converts v to a *yaml.Node and appends the name/value pair to node.Content.
func AddAnyToYamlNode(node *yaml.Node, name string, v any) error {
	child, err := AnyToYamlNode(v)
	if err != nil {
		return err
	}
	node.Content = append(node.Content,
		&yaml.Node{Kind: yaml.ScalarNode, Value: name},
		child,
	)
	return nil
}
