package mdb

// ManifestFileName is the fixed name of the manifest file inside an MDB container.
const ManifestFileName = "manifest.yaml"

// ChecksumsFileName is the optional SHA-256 checksums file inside an MDB container.
const ChecksumsFileName = "checksums.sha256"

// SupportedEncoding is the only character encoding supported by MDB 1.0.
const SupportedEncoding = "UTF-8"

// SupportedMarkdown is the standard Markdown dialect for MDB 1.0.
const SupportedMarkdown = "GFM"

// Manifest represents the top-level structure of manifest.yaml in an MDB 1.0 package.
type Manifest struct {
	Version     string         `yaml:"version"`
	Encoding    string         `yaml:"encoding"`
	Markdown    string         `yaml:"markdown"`
	Metadata    Metadata       `yaml:"metadata"`
	Frontmatter []CatalogNode  `yaml:"frontmatter,omitempty"`
	Catalog     []CatalogNode  `yaml:"catalog"`
	Backmatter  []CatalogNode  `yaml:"backmatter,omitempty"`
	Extensions  map[string]any `yaml:"extensions,omitempty"`
}
