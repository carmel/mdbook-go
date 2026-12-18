package mdbyaml

import (
	"bytes"
	"fmt"
	"io"

	"gopkg.in/yaml.v3"
)

var allowedTags = map[string]bool{
	"":        true,
	"!!map":   true,
	"!!seq":   true,
	"!!str":   true,
	"!!int":   true,
	"!!float": true,
	"!!bool":  true,
	"!!null":  true,
}

// ParseStrict parses a single YAML 1.2 document into a JSON-compatible map[string]any.
// It rejects empty input, multiple documents, anchors, aliases, custom or non-JSON-compatible
// tags, non-string mapping keys, duplicate keys, and non-mapping root nodes.
func ParseStrict(data []byte) (map[string]any, error) {
	dec := yaml.NewDecoder(bytes.NewReader(data))

	var doc yaml.Node
	if err := dec.Decode(&doc); err != nil {
		if err == io.EOF {
			return nil, fmt.Errorf("empty YAML document")
		}
		return nil, fmt.Errorf("decode YAML: %w", err)
	}

	var extra yaml.Node
	if err := dec.Decode(&extra); err != io.EOF {
		if err == nil {
			return nil, fmt.Errorf("multiple YAML documents are not allowed")
		}
		return nil, fmt.Errorf("unexpected trailing YAML content: %w", err)
	}

	if doc.Kind != yaml.DocumentNode || len(doc.Content) != 1 {
		return nil, fmt.Errorf("invalid YAML document structure")
	}

	root := doc.Content[0]
	if root.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("manifest root must be a YAML mapping")
	}

	val, err := nodeToValue(root)
	if err != nil {
		return nil, err
	}

	m, ok := val.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("manifest root must be a YAML mapping")
	}
	return m, nil
}

func nodeToValue(n *yaml.Node) (any, error) {
	if n.Anchor != "" {
		return nil, fmt.Errorf("line %d: YAML anchors are not allowed", n.Line)
	}
	if n.Kind == yaml.AliasNode {
		return nil, fmt.Errorf("line %d: YAML aliases are not allowed", n.Line)
	}
	if !allowedTags[n.Tag] {
		return nil, fmt.Errorf("line %d: unsupported YAML tag %q", n.Line, n.Tag)
	}

	switch n.Kind {
	case yaml.MappingNode:
		if len(n.Content)%2 != 0 {
			return nil, fmt.Errorf("line %d: malformed YAML mapping", n.Line)
		}
		out := make(map[string]any, len(n.Content)/2)
		for i := 0; i < len(n.Content); i += 2 {
			kNode := n.Content[i]
			vNode := n.Content[i+1]

			if kNode.Anchor != "" {
				return nil, fmt.Errorf("line %d: YAML anchors are not allowed", kNode.Line)
			}
			if kNode.Kind != yaml.ScalarNode || kNode.Tag != "!!str" {
				return nil, fmt.Errorf("line %d: mapping keys must be strings (got %s)", kNode.Line, kNode.Tag)
			}
			key := kNode.Value
			if _, exists := out[key]; exists {
				return nil, fmt.Errorf("line %d: duplicate mapping key %q", kNode.Line, key)
			}

			val, err := nodeToValue(vNode)
			if err != nil {
				return nil, err
			}
			out[key] = val
		}
		return out, nil

	case yaml.SequenceNode:
		out := make([]any, len(n.Content))
		for i, elem := range n.Content {
			val, err := nodeToValue(elem)
			if err != nil {
				return nil, err
			}
			out[i] = val
		}
		return out, nil

	case yaml.ScalarNode:
		var v any
		if err := n.Decode(&v); err != nil {
			return nil, fmt.Errorf("line %d: decode scalar: %w", n.Line, err)
		}
		return v, nil

	default:
		return nil, fmt.Errorf("line %d: unsupported YAML node kind %d", n.Line, n.Kind)
	}
}

// Marshal encodes v into a canonical YAML 1.2 byte slice without anchors or custom tags.
func Marshal(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(v); err != nil {
		return nil, fmt.Errorf("encode YAML: %w", err)
	}
	if err := enc.Close(); err != nil {
		return nil, fmt.Errorf("close YAML encoder: %w", err)
	}
	return buf.Bytes(), nil
}
