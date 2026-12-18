package mdb

// Metadata describes book-level bibliographic and descriptive metadata in manifest.yaml.
type Metadata struct {
	ID          string   `yaml:"id,omitempty"`
	Title       string   `yaml:"title"`
	Author      []string `yaml:"author,omitempty"`
	Translator  []string `yaml:"translator,omitempty"`
	Editor      []string `yaml:"editor,omitempty"`
	Publisher   string   `yaml:"publisher,omitempty"`
	Language    string   `yaml:"language,omitempty"`
	Category    string   `yaml:"category,omitempty"`
	Tags        []string `yaml:"tags,omitempty"`
	Cover       string   `yaml:"cover,omitempty"`
	Summary     string   `yaml:"summary"`
	PublishedAt string   `yaml:"published_at,omitempty"`
	UpdatedAt   string   `yaml:"updated_at,omitempty"`
	License     string   `yaml:"license,omitempty"`
	Rights      string   `yaml:"rights,omitempty"`
}
