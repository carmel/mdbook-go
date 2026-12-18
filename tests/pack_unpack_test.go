package mdb_test

import (
	"os"
	"path/filepath"
	"testing"

	mdb "github.com/carmel/mdbook-go"
)

func TestPackUnpack_RoundTrip(t *testing.T) {
	tmpDir := t.TempDir()
	srcDir := filepath.Join(tmpDir, "src")
	outMDB := filepath.Join(tmpDir, "book.mdb")
	unpackDir := filepath.Join(tmpDir, "unpacked")

	files := map[string]string{
		"manifest.yaml": `version: "1.0.0"
encoding: UTF-8
markdown: GFM
metadata:
  id: "roundtrip-1"
  title: Round Trip Book
  author:
    - Alice
  cover: assets/cover.png
  summary: End-to-end pack and unpack test.
frontmatter:
  - title: Preface
    file: frontmatter/preface.md
catalog:
  - title: Part 1
    file: chapters/part1.md
    catalog:
      - title: Chapter 1
        file: chapters/0001.md
backmatter:
  - title: Appendix
    file: backmatter/appendix.md
`,
		"frontmatter/preface.md": "# Preface\n\nWelcome.\n",
		"chapters/part1.md":      "# Part 1\n",
		"chapters/0001.md":       "# Chapter 1\n\n![img](../assets/cover.png)\n",
		"backmatter/appendix.md": "# Appendix\n",
		"assets/cover.png":       "fake-png-bytes",
	}

	for rel, content := range files {
		full := filepath.Join(srcDir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", rel, err)
		}
	}

	if err := mdb.Pack(os.DirFS(srcDir), outMDB, mdb.WithPackChecksums(true)); err != nil {
		t.Fatalf("Pack: %v", err)
	}

	if err := mdb.Unpack(outMDB, unpackDir); err != nil {
		t.Fatalf("Unpack: %v", err)
	}

	// Verify unpacked files match original content and manifest semantics.
	for rel, want := range files {
		gotBytes, err := os.ReadFile(filepath.Join(unpackDir, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatalf("read unpacked %s: %v", rel, err)
		}
		if rel == "manifest.yaml" {
			m1, err1 := mdb.ParseManifest([]byte(want))
			m2, err2 := mdb.ParseManifest(gotBytes)
			if err1 != nil || err2 != nil {
				t.Fatalf("parse manifests: %v / %v", err1, err2)
			}
			if m1.Metadata.Title != m2.Metadata.Title || len(m1.Catalog) != len(m2.Catalog) {
				t.Fatalf("unpacked manifest mismatch")
			}
			continue
		}
		if string(gotBytes) != want {
			t.Fatalf("unpacked %s content mismatch: got %q, want %q", rel, string(gotBytes), want)
		}
	}

	// Verify checksums.sha256 was also extracted.
	if _, err := os.Stat(filepath.Join(unpackDir, "checksums.sha256")); err != nil {
		t.Fatalf("expected checksums.sha256 in unpacked dir: %v", err)
	}

	// Unpack again without overwrite should fail.
	if err := mdb.Unpack(outMDB, unpackDir); err == nil {
		t.Fatalf("expected error when unpacking into existing directory without Overwrite")
	}

	// Unpack with overwrite should succeed.
	if err := mdb.Unpack(outMDB, unpackDir, mdb.WithUnpackOverwrite(true)); err != nil {
		t.Fatalf("Unpack with overwrite: %v", err)
	}
}
