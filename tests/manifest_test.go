package mdb_test

import (
	"errors"
	"strings"
	"testing"

	mdb "github.com/carmel/mdbook-go"
)

const validMinimalManifest = `version: "1.0.0"
encoding: UTF-8
markdown: GFM
metadata:
  title: Example Book
  summary: A simple example book.
catalog:
  - title: Chapter One
    file: chapters/0001.md
`

const validFullManifest = `version: "1.0.0"
encoding: UTF-8
markdown: GFM
metadata:
  id: "2041"
  title: Example Book
  author:
    - Author One
    - Author Two
  translator:
    - Translator One
  editor:
    - Editor One
  publisher: Example Publisher
  language: en
  category: Literature
  tags:
    - essay
    - collection
  cover: assets/cover.jpg
  summary: |
    A brief introduction to this book.
  published_at: "2026-01-01"
  updated_at: "2026-06-01"
  license: CC-BY-4.0
  rights: Copyright information.
frontmatter:
  - title: A Note to Readers
    file: frontmatter/reader-note.md
catalog:
  - title: Part One
    file: chapters/part-one.md
    catalog:
      - title: Chapter One
        file: chapters/0001.md
backmatter:
  - title: Afterword
    file: backmatter/afterword.md
extensions:
  com.example.reader:
    layout: paged
`

func TestParseManifest_Valid(t *testing.T) {
	m, err := mdb.ParseManifest([]byte(validMinimalManifest))
	if err != nil {
		t.Fatalf("unexpected error for minimal manifest: %v", err)
	}
	if m.Version != "1.0.0" || m.Metadata.Title != "Example Book" || len(m.Catalog) != 1 {
		t.Fatalf("unexpected parsed manifest: %+v", m)
	}

	full, err := mdb.ParseManifest([]byte(validFullManifest))
	if err != nil {
		t.Fatalf("unexpected error for full manifest: %v", err)
	}
	if len(full.Metadata.Author) != 2 || full.Metadata.Cover != "assets/cover.jpg" {
		t.Fatalf("unexpected full metadata: %+v", full.Metadata)
	}
	if len(full.Frontmatter) != 1 || len(full.Backmatter) != 1 {
		t.Fatalf("unexpected frontmatter/backmatter lengths")
	}
	if full.Extensions["com.example.reader"] == nil {
		t.Fatalf("expected extensions to be preserved")
	}
}

func TestParseManifest_MarshalRoundTrip(t *testing.T) {
	m, err := mdb.ParseManifest([]byte(validFullManifest))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	out, err := mdb.MarshalManifest(m)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	m2, err := mdb.ParseManifest(out)
	if err != nil {
		t.Fatalf("re-parse: %v\nyaml:\n%s", err, string(out))
	}
	if m2.Metadata.Title != m.Metadata.Title || m2.Catalog[0].Catalog[0].File != m.Catalog[0].Catalog[0].File {
		t.Fatalf("round-trip mismatch: got %+v, want %+v", m2, m)
	}
}

func TestParseManifest_InvalidCases(t *testing.T) {
	tests := []struct {
		name    string
		yaml    string
		wantErr error
	}{
		{
			name:    "empty",
			yaml:    "",
			wantErr: mdb.ErrInvalidManifest,
		},
		{
			name: "missing title",
			yaml: `version: "1.0.0"
encoding: UTF-8
markdown: GFM
metadata:
  summary: A summary
catalog:
  - title: Ch1
    file: chapters/01.md
`,
			wantErr: mdb.ErrInvalidManifest,
		},
		{
			name: "missing summary",
			yaml: `version: "1.0.0"
encoding: UTF-8
markdown: GFM
metadata:
  title: Book
catalog:
  - title: Ch1
    file: chapters/01.md
`,
			wantErr: mdb.ErrInvalidManifest,
		},
		{
			name: "invalid version format",
			yaml: `version: "1.0"
encoding: UTF-8
markdown: GFM
metadata:
  title: Book
  summary: Sum
catalog:
  - title: Ch1
    file: chapters/01.md
`,
			wantErr: mdb.ErrInvalidVersion,
		},
		{
			name: "unsupported major version",
			yaml: `version: "2.0.0"
encoding: UTF-8
markdown: GFM
metadata:
  title: Book
  summary: Sum
catalog:
  - title: Ch1
    file: chapters/01.md
`,
			wantErr: mdb.ErrInvalidVersion,
		},
		{
			name: "invalid encoding",
			yaml: `version: "1.0.0"
encoding: UTF-16
markdown: GFM
metadata:
  title: Book
  summary: Sum
catalog:
  - title: Ch1
    file: chapters/01.md
`,
			wantErr: mdb.ErrInvalidManifest,
		},
		{
			name: "invalid markdown",
			yaml: `version: "1.0.0"
encoding: UTF-8
markdown: CommonMark
metadata:
  title: Book
  summary: Sum
catalog:
  - title: Ch1
    file: chapters/01.md
`,
			wantErr: mdb.ErrInvalidManifest,
		},
		{
			name: "empty catalog",
			yaml: `version: "1.0.0"
encoding: UTF-8
markdown: GFM
metadata:
  title: Book
  summary: Sum
catalog: []
`,
			wantErr: mdb.ErrInvalidManifest,
		},
		{
			name: "empty catalog node",
			yaml: `version: "1.0.0"
encoding: UTF-8
markdown: GFM
metadata:
  title: Book
  summary: Sum
catalog:
  - title: Empty Node
`,
			wantErr: mdb.ErrInvalidManifest,
		},
		{
			name: "node with empty sub-catalog",
			yaml: `version: "1.0.0"
encoding: UTF-8
markdown: GFM
metadata:
  title: Book
  summary: Sum
catalog:
  - title: Part One
    file: chapters/01.md
    catalog: []
`,
			wantErr: mdb.ErrInvalidManifest,
		},
		{
			name: "invalid frontmatter node",
			yaml: `version: "1.0.0"
encoding: UTF-8
markdown: GFM
metadata:
  title: Book
  summary: Sum
frontmatter:
  - title: Bad
catalog:
  - title: Ch1
    file: chapters/01.md
`,
			wantErr: mdb.ErrInvalidManifest,
		},
		{
			name: "invalid backmatter path traversal",
			yaml: `version: "1.0.0"
encoding: UTF-8
markdown: GFM
metadata:
  title: Book
  summary: Sum
catalog:
  - title: Ch1
    file: chapters/01.md
backmatter:
  - title: Escape
    file: ../secret.md
`,
			wantErr: mdb.ErrInvalidPath,
		},
		{
			name: "duplicate yaml keys",
			yaml: `version: "1.0.0"
encoding: UTF-8
markdown: GFM
metadata:
  title: First
  title: Second
  summary: Sum
catalog:
  - title: Ch1
    file: chapters/01.md
`,
			wantErr: mdb.ErrInvalidManifest,
		},
		{
			name: "yaml anchor and alias rejected",
			yaml: `version: "1.0.0"
encoding: UTF-8
markdown: GFM
metadata:
  title: &t Book
  summary: *t
catalog:
  - title: Ch1
    file: chapters/01.md
`,
			wantErr: mdb.ErrInvalidManifest,
		},
		{
			name:    "multiple yaml documents rejected",
			yaml:    validMinimalManifest + "---\nversion: \"1.0.0\"\n",
			wantErr: mdb.ErrInvalidManifest,
		},
		{
			name: "non-string mapping key rejected",
			yaml: `version: "1.0.0"
encoding: UTF-8
markdown: GFM
metadata:
  title: Book
  summary: Sum
extensions:
  123: bad
catalog:
  - title: Ch1
    file: chapters/01.md
`,
			wantErr: mdb.ErrInvalidManifest,
		},
		{
			name: "custom yaml tag rejected",
			yaml: `version: "1.0.0"
encoding: UTF-8
markdown: GFM
metadata:
  title: !custom Book
  summary: Sum
catalog:
  - title: Ch1
    file: chapters/01.md
`,
			wantErr: mdb.ErrInvalidManifest,
		},
		{
			name: "wrong field type integer instead of string",
			yaml: `version: "1.0.0"
encoding: UTF-8
markdown: GFM
metadata:
  title: 12345
  summary: Sum
catalog:
  - title: Ch1
    file: chapters/01.md
`,
			wantErr: mdb.ErrInvalidManifest,
		},
		{
			name: "schema rejects invalid published_at format",
			yaml: `version: "1.0.0"
encoding: UTF-8
markdown: GFM
metadata:
  title: Book
  summary: Sum
  published_at: "2026/01/01"
catalog:
  - title: Ch1
    file: chapters/01.md
`,
			wantErr: mdb.ErrInvalidManifest,
		},
		{
			name: "schema rejects non-markdown catalog file",
			yaml: `version: "1.0.0"
encoding: UTF-8
markdown: GFM
metadata:
  title: Book
  summary: Sum
catalog:
  - title: Ch1
    file: chapters/01.txt
`,
			wantErr: mdb.ErrInvalidManifest,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := mdb.ParseManifest([]byte(tc.yaml))
			if err == nil {
				t.Fatalf("expected error, got nil")
			}
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("expected error wrapping %v, got: %v", tc.wantErr, err)
			}
		})
	}
}

func TestParseManifest_StrictUnknownFieldsAndDepth(t *testing.T) {
	withUnknown := validMinimalManifest + "unknown_top: true\n"
	if _, err := mdb.ParseManifest([]byte(withUnknown)); err != nil {
		t.Fatalf("non-strict mode should allow unknown fields, got: %v", err)
	}
	if _, err := mdb.ParseManifestWithOptions([]byte(withUnknown), mdb.ValidationOptions{StrictUnknownFields: true}); !errors.Is(err, mdb.ErrInvalidManifest) {
		t.Fatalf("strict mode should reject unknown fields, got: %v", err)
	}

	deep := `version: "1.0.0"
encoding: UTF-8
markdown: GFM
metadata:
  title: Deep Book
  summary: Sum
catalog:
  - title: L1
    catalog:
      - title: L2
        catalog:
          - title: L3
            file: ch3.md
`
	if _, err := mdb.ParseManifestWithOptions([]byte(deep), mdb.ValidationOptions{MaxCatalogDepth: 2}); err == nil || !strings.Contains(err.Error(), "depth") {
		t.Fatalf("expected depth limit error, got: %v", err)
	}
	if _, err := mdb.ParseManifestWithOptions([]byte(deep), mdb.ValidationOptions{MaxCatalogDepth: 5, MaxCatalogNodes: 2}); err == nil || !strings.Contains(err.Error(), "node count") {
		t.Fatalf("expected node count limit error, got: %v", err)
	}
}
