package mdb

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"sync"

	"github.com/carmel/mdbook-go/internal/pathutil"
	"github.com/google/jsonschema-go/jsonschema"
)

//go:embed manifest.schema.json
var manifestSchemaBytes []byte

var loadResolvedSchema = sync.OnceValues(func() (*jsonschema.Resolved, error) {
	var schema jsonschema.Schema
	if err := json.Unmarshal(manifestSchemaBytes, &schema); err != nil {
		return nil, fmt.Errorf("unmarshal embedded manifest.schema.json: %w", err)
	}
	resolved, err := schema.Resolve(nil)
	if err != nil {
		return nil, fmt.Errorf("resolve embedded manifest.schema.json: %w", err)
	}
	return resolved, nil
})

// validateManifestSchema validates a JSON-compatible manifest map against the embedded manifest.schema.json.
func validateManifestSchema(raw map[string]any) error {
	resolved, err := loadResolvedSchema()
	if err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidManifest, err)
	}
	if err := resolved.Validate(raw); err != nil {
		return fmt.Errorf("%w: schema validation: %v", ErrInvalidManifest, err)
	}
	return nil
}

var semverRegex = regexp.MustCompile(`^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)(?:-((?:0|[1-9]\d*|\d*[a-zA-Z-][0-9a-zA-Z-]*)(?:\.(?:0|[1-9]\d*|\d*[a-zA-Z-][0-9a-zA-Z-]*))*))?(?:\+([0-9a-zA-Z-]+(?:\.[0-9a-zA-Z-]+)*))?$`)

// ValidateManifest validates the structure and semantics of a Manifest using default options.
func ValidateManifest(manifest *Manifest) error {
	return ValidateManifestWithOptions(manifest, defaultValidationOptions())
}

// ValidateManifestWithOptions validates a Manifest using the provided ValidationOptions.
func ValidateManifestWithOptions(manifest *Manifest, opts ValidationOptions) error {
	if manifest == nil {
		return fmt.Errorf("%w: manifest is nil", ErrInvalidManifest)
	}

	if err := validateVersion(manifest.Version); err != nil {
		return err
	}

	if manifest.Encoding != SupportedEncoding {
		return fmt.Errorf("%w: unsupported encoding %q (must be %q)", ErrInvalidManifest, manifest.Encoding, SupportedEncoding)
	}

	if manifest.Markdown != SupportedMarkdown {
		return fmt.Errorf("%w: unsupported markdown dialect %q (must be %q)", ErrInvalidManifest, manifest.Markdown, SupportedMarkdown)
	}

	if strings.TrimSpace(manifest.Metadata.Title) == "" {
		return fmt.Errorf("%w: metadata.title is required and must be non-empty", ErrInvalidManifest)
	}

	if strings.TrimSpace(manifest.Metadata.Summary) == "" {
		return fmt.Errorf("%w: metadata.summary is required and must be non-empty", ErrInvalidManifest)
	}

	if manifest.Metadata.Cover != "" {
		if _, err := pathutil.ValidateEntryPath(manifest.Metadata.Cover); err != nil {
			return fmt.Errorf("%w: %w: metadata.cover: %v", ErrInvalidManifest, ErrInvalidPath, err)
		}
	}

	if len(manifest.Catalog) == 0 {
		return fmt.Errorf("%w: catalog is required and must be non-empty", ErrInvalidManifest)
	}

	if opts.MaxCatalogDepth <= 0 {
		opts.MaxCatalogDepth = DefaultMaxCatalogDepth
	}
	if opts.MaxCatalogNodes <= 0 {
		opts.MaxCatalogNodes = DefaultMaxCatalogNodes
	}

	nodeCount := 0
	if err := validateNodes(manifest.Frontmatter, "frontmatter", 1, &nodeCount, opts); err != nil {
		return err
	}
	if err := validateNodes(manifest.Catalog, "catalog", 1, &nodeCount, opts); err != nil {
		return err
	}
	if err := validateNodes(manifest.Backmatter, "backmatter", 1, &nodeCount, opts); err != nil {
		return err
	}

	return nil
}

func validateVersion(v string) error {
	if v == "" {
		return fmt.Errorf("%w: %w: version is required", ErrInvalidManifest, ErrInvalidVersion)
	}
	matches := semverRegex.FindStringSubmatch(v)
	if matches == nil {
		return fmt.Errorf("%w: %w: %q is not a valid semantic version", ErrInvalidManifest, ErrInvalidVersion, v)
	}
	if matches[1] != "1" {
		return fmt.Errorf("%w: %w: unsupported major version %q (expected 1.x)", ErrInvalidManifest, ErrInvalidVersion, v)
	}
	return nil
}

func validateNodes(nodes []CatalogNode, section string, depth int, nodeCount *int, opts ValidationOptions) error {
	if len(nodes) > 0 && depth > opts.MaxCatalogDepth {
		return fmt.Errorf("%w: %s exceeds maximum catalog depth %d", ErrInvalidManifest, section, opts.MaxCatalogDepth)
	}

	for i := range nodes {
		*nodeCount++
		if *nodeCount > opts.MaxCatalogNodes {
			return fmt.Errorf("%w: catalog exceeds maximum node count %d", ErrInvalidManifest, opts.MaxCatalogNodes)
		}

		node := &nodes[i]
		loc := fmt.Sprintf("%s[%d]", section, i)

		if strings.TrimSpace(node.Title) == "" {
			return fmt.Errorf("%w: %s.title is required and must be non-empty", ErrInvalidManifest, loc)
		}

		if node.File != "" {
			if _, err := pathutil.ValidateEntryPath(node.File); err != nil {
				return fmt.Errorf("%w: %w: %s.file: %v", ErrInvalidManifest, ErrInvalidPath, loc, err)
			}
		}

		// node.Catalog != nil && len(node.Catalog) == 0 indicates an explicitly empty slice.
		if node.Catalog != nil && len(node.Catalog) == 0 {
			return fmt.Errorf("%w: %s.catalog must be non-empty when present", ErrInvalidManifest, loc)
		}

		if node.File == "" && len(node.Catalog) == 0 {
			return fmt.Errorf("%w: %s must have at least one of file or catalog", ErrInvalidManifest, loc)
		}

		if len(node.Catalog) > 0 {
			if err := validateNodes(node.Catalog, loc+".catalog", depth+1, nodeCount, opts); err != nil {
				return err
			}
		}
	}

	return nil
}

// collectReferencedFiles returns all unique file paths referenced by the manifest
// (cover, frontmatter, catalog, backmatter).
func collectReferencedFiles(m *Manifest) []string {
	seen := make(map[string]struct{})
	var files []string
	add := func(p string) {
		if p == "" {
			return
		}
		if _, ok := seen[p]; !ok {
			seen[p] = struct{}{}
			files = append(files, p)
		}
	}

	add(m.Metadata.Cover)
	var walk func([]CatalogNode)
	walk = func(nodes []CatalogNode) {
		for i := range nodes {
			add(nodes[i].File)
			if len(nodes[i].Catalog) > 0 {
				walk(nodes[i].Catalog)
			}
		}
	}
	walk(m.Frontmatter)
	walk(m.Catalog)
	walk(m.Backmatter)
	return files
}
