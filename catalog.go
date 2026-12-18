package mdb

import (
	"fmt"
	"io/fs"
	"unicode/utf8"
)

// CatalogNode represents a unified node in Frontmatter, Catalog, or Backmatter.
type CatalogNode struct {
	Title   string        `yaml:"title"`
	Summary string        `yaml:"summary,omitempty"`
	File    string        `yaml:"file,omitempty"`
	Catalog []CatalogNode `yaml:"catalog,omitempty"`
}

// ContentSection identifies which top-level book region a node belongs to.
type ContentSection string

const (
	SectionFrontmatter ContentSection = "frontmatter"
	SectionCatalog     ContentSection = "catalog"
	SectionBackmatter  ContentSection = "backmatter"
)

// CatalogVisitor is called for each node during catalog tree traversal.
type CatalogVisitor func(node *CatalogNode, depth int) error

// ContentVisitor is called for each node that references a Markdown file.
type ContentVisitor func(node *CatalogNode, content []byte, depth int) error

// BookContentVisitor is called with section context for each node that references a Markdown file.
type BookContentVisitor func(section ContentSection, node *CatalogNode, content []byte, depth int) error

// WalkCatalog traverses nodes in depth-first, left-to-right order without reading files.
func WalkCatalog(nodes []CatalogNode, visitor CatalogVisitor) error {
	if visitor == nil {
		return fmt.Errorf("visitor must not be nil")
	}
	return walkCatalogDepth(nodes, 0, visitor)
}

func walkCatalogDepth(nodes []CatalogNode, depth int, visitor CatalogVisitor) error {
	for i := range nodes {
		node := &nodes[i]
		if err := visitor(node, depth); err != nil {
			return err
		}
		if len(node.Catalog) > 0 {
			if err := walkCatalogDepth(node.Catalog, depth+1, visitor); err != nil {
				return err
			}
		}
	}
	return nil
}

// WalkContent traverses nodes in depth-first, left-to-right order and reads each node's
// referenced Markdown file from fsys. Nodes without File are not passed to visitor,
// though their children are still traversed.
func WalkContent(fsys fs.FS, nodes []CatalogNode, visitor ContentVisitor) error {
	if fsys == nil {
		return fmt.Errorf("filesystem must not be nil")
	}
	if visitor == nil {
		return fmt.Errorf("visitor must not be nil")
	}
	return walkContentDepth(fsys, nodes, 0, visitor)
}

func walkContentDepth(fsys fs.FS, nodes []CatalogNode, depth int, visitor ContentVisitor) error {
	for i := range nodes {
		node := &nodes[i]
		if node.File != "" {
			data, err := fs.ReadFile(fsys, node.File)
			if err != nil {
				return fmt.Errorf("read %q: %w", node.File, err)
			}
			if !utf8.Valid(data) {
				return fmt.Errorf("%w: content file %q is not valid UTF-8", ErrInvalidManifest, node.File)
			}
			if err := visitor(node, data, depth); err != nil {
				return err
			}
		}
		if len(node.Catalog) > 0 {
			if err := walkContentDepth(fsys, node.Catalog, depth+1, visitor); err != nil {
				return err
			}
		}
	}
	return nil
}

// WalkBookContent traverses the entire book in standard reading order:
// Frontmatter, then Catalog, then Backmatter.
func WalkBookContent(fsys fs.FS, manifest *Manifest, visitor ContentVisitor) error {
	if manifest == nil {
		return fmt.Errorf("%w: manifest is nil", ErrInvalidManifest)
	}
	if visitor == nil {
		return fmt.Errorf("visitor must not be nil")
	}
	return WalkBookContentWithSection(fsys, manifest, func(_ ContentSection, node *CatalogNode, content []byte, depth int) error {
		return visitor(node, content, depth)
	})
}

// WalkBookContentWithSection traverses the entire book in standard reading order,
// passing the ContentSection for each visited node.
func WalkBookContentWithSection(fsys fs.FS, manifest *Manifest, visitor BookContentVisitor) error {
	if fsys == nil {
		return fmt.Errorf("filesystem must not be nil")
	}
	if manifest == nil {
		return fmt.Errorf("%w: manifest is nil", ErrInvalidManifest)
	}
	if visitor == nil {
		return fmt.Errorf("visitor must not be nil")
	}

	sections := []struct {
		name  ContentSection
		nodes []CatalogNode
	}{
		{SectionFrontmatter, manifest.Frontmatter},
		{SectionCatalog, manifest.Catalog},
		{SectionBackmatter, manifest.Backmatter},
	}

	for _, sec := range sections {
		if len(sec.nodes) == 0 {
			continue
		}
		if err := WalkContent(fsys, sec.nodes, func(node *CatalogNode, content []byte, depth int) error {
			return visitor(sec.name, node, content, depth)
		}); err != nil {
			return err
		}
	}
	return nil
}
