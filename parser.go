package mdb

import (
	"fmt"

	mdbyaml "github.com/carmel/mdbook-go/internal/yaml"
)

var (
	knownManifestFields = map[string]bool{
		"version":     true,
		"encoding":    true,
		"markdown":    true,
		"metadata":    true,
		"frontmatter": true,
		"catalog":     true,
		"backmatter":  true,
		"extensions":  true,
	}

	knownMetadataFields = map[string]bool{
		"id":           true,
		"title":        true,
		"author":       true,
		"translator":   true,
		"editor":       true,
		"publisher":    true,
		"language":     true,
		"category":     true,
		"tags":         true,
		"cover":        true,
		"summary":      true,
		"published_at": true,
		"updated_at":   true,
		"license":      true,
		"rights":       true,
	}

	knownCatalogNodeFields = map[string]bool{
		"title":   true,
		"summary": true,
		"file":    true,
		"catalog": true,
	}
)

// ParseManifest parses YAML 1.2 manifest bytes, enforces the MDB 1.0 YAML subset,
// and validates the resulting Manifest structure and semantics.
func ParseManifest(data []byte) (*Manifest, error) {
	return ParseManifestWithOptions(data, defaultValidationOptions())
}

// ParseManifestWithOptions parses and validates manifest bytes using the given ValidationOptions.
func ParseManifestWithOptions(data []byte, opts ValidationOptions) (*Manifest, error) {
	raw, err := mdbyaml.ParseStrict(data)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidManifest, err)
	}

	m, err := decodeManifestMap(raw, opts)
	if err != nil {
		return nil, err
	}

	if err := ValidateManifestWithOptions(m, opts); err != nil {
		return nil, err
	}

	if err := validateManifestSchema(raw); err != nil {
		return nil, err
	}
	return m, nil
}

// MarshalManifest serializes a Manifest into YAML 1.2 bytes after validating it.
func MarshalManifest(manifest *Manifest) ([]byte, error) {
	if err := ValidateManifest(manifest); err != nil {
		return nil, err
	}
	data, err := mdbyaml.Marshal(manifest)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidManifest, err)
	}
	return data, nil
}

func decodeManifestMap(raw map[string]any, opts ValidationOptions) (*Manifest, error) {
	if opts.StrictUnknownFields {
		for k := range raw {
			if !knownManifestFields[k] {
				return nil, fmt.Errorf("%w: unknown manifest field %q", ErrInvalidManifest, k)
			}
		}
	}

	m := &Manifest{}

	if v, ok := raw["version"]; ok && v != nil {
		s, ok := v.(string)
		if !ok {
			return nil, fmt.Errorf("%w: version must be a string", ErrInvalidManifest)
		}
		m.Version = s
	}
	if v, ok := raw["encoding"]; ok && v != nil {
		s, ok := v.(string)
		if !ok {
			return nil, fmt.Errorf("%w: encoding must be a string", ErrInvalidManifest)
		}
		m.Encoding = s
	}
	if v, ok := raw["markdown"]; ok && v != nil {
		s, ok := v.(string)
		if !ok {
			return nil, fmt.Errorf("%w: markdown must be a string", ErrInvalidManifest)
		}
		m.Markdown = s
	}

	if v, ok := raw["metadata"]; ok && v != nil {
		metaMap, ok := v.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("%w: metadata must be a mapping", ErrInvalidManifest)
		}
		meta, err := decodeMetadataMap(metaMap, opts)
		if err != nil {
			return nil, err
		}
		m.Metadata = meta
	}

	if v, ok := raw["frontmatter"]; ok && v != nil {
		nodes, err := decodeCatalogSlice(v, "frontmatter", opts)
		if err != nil {
			return nil, err
		}
		m.Frontmatter = nodes
	}

	if v, ok := raw["catalog"]; ok && v != nil {
		nodes, err := decodeCatalogSlice(v, "catalog", opts)
		if err != nil {
			return nil, err
		}
		m.Catalog = nodes
	}

	if v, ok := raw["backmatter"]; ok && v != nil {
		nodes, err := decodeCatalogSlice(v, "backmatter", opts)
		if err != nil {
			return nil, err
		}
		m.Backmatter = nodes
	}

	if v, ok := raw["extensions"]; ok && v != nil {
		extMap, ok := v.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("%w: extensions must be a mapping", ErrInvalidManifest)
		}
		m.Extensions = extMap
	}

	return m, nil
}

func decodeMetadataMap(raw map[string]any, opts ValidationOptions) (Metadata, error) {
	if opts.StrictUnknownFields {
		for k := range raw {
			if !knownMetadataFields[k] {
				return Metadata{}, fmt.Errorf("%w: unknown metadata field %q", ErrInvalidManifest, k)
			}
		}
	}

	var meta Metadata
	var err error

	if meta.ID, err = getOptionalString(raw, "metadata.id", "id"); err != nil {
		return Metadata{}, err
	}
	if meta.Title, err = getOptionalString(raw, "metadata.title", "title"); err != nil {
		return Metadata{}, err
	}
	if meta.Author, err = getOptionalStringSlice(raw, "metadata.author", "author"); err != nil {
		return Metadata{}, err
	}
	if meta.Translator, err = getOptionalStringSlice(raw, "metadata.translator", "translator"); err != nil {
		return Metadata{}, err
	}
	if meta.Editor, err = getOptionalStringSlice(raw, "metadata.editor", "editor"); err != nil {
		return Metadata{}, err
	}
	if meta.Publisher, err = getOptionalString(raw, "metadata.publisher", "publisher"); err != nil {
		return Metadata{}, err
	}
	if meta.Language, err = getOptionalString(raw, "metadata.language", "language"); err != nil {
		return Metadata{}, err
	}
	if meta.Category, err = getOptionalString(raw, "metadata.category", "category"); err != nil {
		return Metadata{}, err
	}
	if meta.Tags, err = getOptionalStringSlice(raw, "metadata.tags", "tags"); err != nil {
		return Metadata{}, err
	}
	if meta.Cover, err = getOptionalString(raw, "metadata.cover", "cover"); err != nil {
		return Metadata{}, err
	}
	if meta.Summary, err = getOptionalString(raw, "metadata.summary", "summary"); err != nil {
		return Metadata{}, err
	}
	if meta.PublishedAt, err = getOptionalString(raw, "metadata.published_at", "published_at"); err != nil {
		return Metadata{}, err
	}
	if meta.UpdatedAt, err = getOptionalString(raw, "metadata.updated_at", "updated_at"); err != nil {
		return Metadata{}, err
	}
	if meta.License, err = getOptionalString(raw, "metadata.license", "license"); err != nil {
		return Metadata{}, err
	}
	if meta.Rights, err = getOptionalString(raw, "metadata.rights", "rights"); err != nil {
		return Metadata{}, err
	}

	return meta, nil
}

func decodeCatalogSlice(v any, fieldPath string, opts ValidationOptions) ([]CatalogNode, error) {
	arr, ok := v.([]any)
	if !ok {
		return nil, fmt.Errorf("%w: %s must be an array", ErrInvalidManifest, fieldPath)
	}
	nodes := make([]CatalogNode, len(arr))
	for i, item := range arr {
		itemMap, ok := item.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("%w: %s[%d] must be a mapping", ErrInvalidManifest, fieldPath, i)
		}
		node, err := decodeCatalogNode(itemMap, fmt.Sprintf("%s[%d]", fieldPath, i), opts)
		if err != nil {
			return nil, err
		}
		nodes[i] = node
	}
	return nodes, nil
}

func decodeCatalogNode(raw map[string]any, fieldPath string, opts ValidationOptions) (CatalogNode, error) {
	if opts.StrictUnknownFields {
		for k := range raw {
			if !knownCatalogNodeFields[k] {
				return CatalogNode{}, fmt.Errorf("%w: unknown field %q in %s", ErrInvalidManifest, k, fieldPath)
			}
		}
	}

	var node CatalogNode
	var err error

	if node.Title, err = getOptionalString(raw, fieldPath+".title", "title"); err != nil {
		return CatalogNode{}, err
	}
	if node.Summary, err = getOptionalString(raw, fieldPath+".summary", "summary"); err != nil {
		return CatalogNode{}, err
	}
	if node.File, err = getOptionalString(raw, fieldPath+".file", "file"); err != nil {
		return CatalogNode{}, err
	}

	if v, exists := raw["catalog"]; exists && v != nil {
		children, err := decodeCatalogSlice(v, fieldPath+".catalog", opts)
		if err != nil {
			return CatalogNode{}, err
		}
		if len(children) == 0 {
			return CatalogNode{}, fmt.Errorf("%w: %s.catalog must be non-empty when present", ErrInvalidManifest, fieldPath)
		}
		node.Catalog = children
	} else if exists && v == nil {
		return CatalogNode{}, fmt.Errorf("%w: %s.catalog must be a non-empty array", ErrInvalidManifest, fieldPath)
	}

	return node, nil
}

func getOptionalString(m map[string]any, fullKey, key string) (string, error) {
	v, ok := m[key]
	if !ok || v == nil {
		return "", nil
	}
	s, ok := v.(string)
	if !ok {
		return "", fmt.Errorf("%w: %s must be a string", ErrInvalidManifest, fullKey)
	}
	return s, nil
}

func getOptionalStringSlice(m map[string]any, fullKey, key string) ([]string, error) {
	v, ok := m[key]
	if !ok || v == nil {
		return nil, nil
	}
	arr, ok := v.([]any)
	if !ok {
		return nil, fmt.Errorf("%w: %s must be a string array", ErrInvalidManifest, fullKey)
	}
	out := make([]string, len(arr))
	for i, elem := range arr {
		s, ok := elem.(string)
		if !ok {
			return nil, fmt.Errorf("%w: %s[%d] must be a string", ErrInvalidManifest, fullKey, i)
		}
		out[i] = s
	}
	return out, nil
}
