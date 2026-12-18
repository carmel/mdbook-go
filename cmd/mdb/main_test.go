package main

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	mdb "github.com/carmel/mdbook-go"
)

type testZipWriter struct {
	zw *zip.Writer
	t  *testing.T
}

func newTestZip(f *os.File) *testZipWriter {
	return &testZipWriter{zw: zip.NewWriter(f)}
}

func (z *testZipWriter) add(name, content string) {
	fw, _ := z.zw.Create(name)
	_, _ = fw.Write([]byte(content))
}

func (z *testZipWriter) close() {
	_ = z.zw.Close()
}

func TestCLI_EndToEnd(t *testing.T) {
	tmp := t.TempDir()
	bookDir := filepath.Join(tmp, "book")
	mdbFile := filepath.Join(tmp, "example.mdb")
	unpackDir := filepath.Join(tmp, "unpacked")

	files := map[string]string{
		"manifest.yaml": `version: "1.0.0"
encoding: UTF-8
markdown: GFM
metadata:
  id: "cli-1"
  title: CLI Test Book
  author:
    - Jane Doe
  language: en
  summary: A book for testing the mdb CLI.
frontmatter:
  - title: Preface
    file: frontmatter/preface.md
catalog:
  - title: Part One
    catalog:
      - title: Chapter One
        file: chapters/0001.md
backmatter:
  - title: Afterword
    file: backmatter/afterword.md
`,
		"frontmatter/preface.md":  "# Preface\n",
		"chapters/0001.md":        "# Chapter One\n",
		"backmatter/afterword.md": "# Afterword\n",
	}

	for rel, content := range files {
		full := filepath.Join(bookDir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", rel, err)
		}
	}

	// 1. mdb pack
	var out, errBuf bytes.Buffer
	if code := run([]string{"pack", bookDir, mdbFile}, &out, &errBuf); code != 0 {
		t.Fatalf("pack failed (%d): %s", code, errBuf.String())
	}
	if _, err := os.Stat(mdbFile); err != nil {
		t.Fatalf("expected %s to exist: %v", mdbFile, err)
	}

	// 2. mdb info
	out.Reset()
	errBuf.Reset()
	if code := run([]string{"info", mdbFile}, &out, &errBuf); code != 0 {
		t.Fatalf("info failed (%d): %s", code, errBuf.String())
	}
	infoStr := out.String()
	for _, want := range []string{"CLI Test Book", "Jane Doe", "MDB 1.0.0", "frontmatter=1, catalog=2, backmatter=1"} {
		if !strings.Contains(infoStr, want) {
			t.Fatalf("info output missing %q:\n%s", want, infoStr)
		}
	}

	// 3. mdb validate
	out.Reset()
	errBuf.Reset()
	if code := run([]string{"validate", mdbFile}, &out, &errBuf); code != 0 {
		t.Fatalf("validate failed (%d): %s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "Valid MDB 1.0.0 archive") || !strings.Contains(out.String(), "3 content files verified") {
		t.Fatalf("unexpected validate output: %s", out.String())
	}

	// 4. mdb toc
	out.Reset()
	errBuf.Reset()
	if code := run([]string{"toc", mdbFile}, &out, &errBuf); code != 0 {
		t.Fatalf("toc failed (%d): %s", code, errBuf.String())
	}
	tocStr := out.String()
	for _, want := range []string{"Front Matter:", "Preface (frontmatter/preface.md)", "Catalog:", "- Part One", "    - Chapter One (chapters/0001.md)", "Back Matter:", "Afterword (backmatter/afterword.md)"} {
		if !strings.Contains(tocStr, want) {
			t.Fatalf("toc output missing %q:\n%s", want, tocStr)
		}
	}

	// 5. mdb unpack
	out.Reset()
	errBuf.Reset()
	if code := run([]string{"unpack", mdbFile, unpackDir}, &out, &errBuf); code != 0 {
		t.Fatalf("unpack failed (%d): %s", code, errBuf.String())
	}
	if _, err := os.Stat(filepath.Join(unpackDir, "chapters", "0001.md")); err != nil {
		t.Fatalf("expected unpacked chapter: %v", err)
	}

	// 6. Unknown command returns exit code 2
	out.Reset()
	errBuf.Reset()
	if code := run([]string{"unknown"}, &out, &errBuf); code != 2 {
		t.Fatalf("expected exit code 2 for unknown command, got %d", code)
	}
}

func TestCLI_UnpackEPUB(t *testing.T) {
	tmp := t.TempDir()
	epubPath := filepath.Join(tmp, "book.epub")
	outDir := filepath.Join(tmp, "book_mdb")

	// Minimal valid EPUB via UnpackEPUB test helper equivalent
	f, err := os.Create(epubPath)
	if err != nil {
		t.Fatalf("create epub: %v", err)
	}
	zw := newTestZip(f)
	zw.add("META-INF/container.xml", `<?xml version="1.0"?><container version="1.0" xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><rootfiles><rootfile full-path="content.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`)
	zw.add("content.opf", `<?xml version="1.0"?><package xmlns="http://www.idpf.org/2007/opf" version="2.0"><metadata xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:title>CLI EPUB</dc:title></metadata><manifest><item id="c1" href="ch1.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="c1"/></spine></package>`)
	zw.add("ch1.xhtml", `<html><body><h1>Hello CLI EPUB</h1><p>Body</p></body></html>`)
	zw.close()
	f.Close()

	var out, errBuf bytes.Buffer
	if code := run([]string{"unpack_epub", epubPath, outDir}, &out, &errBuf); code != 0 {
		t.Fatalf("unpack_epub failed (%d): %s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "Unpacked EPUB") {
		t.Fatalf("unexpected output: %s", out.String())
	}
	if _, err := os.Stat(filepath.Join(outDir, "manifest.yaml")); err != nil {
		t.Fatalf("expected manifest.yaml: %v", err)
	}
}

func TestUnpackEpub(t *testing.T) {
	if err := mdb.UnpackEPUB("伊索寓言.epub", "./伊索寓言"); err != nil {
		t.Fatalf("UnpackEPUB: %v", err)
	}
}

func TestPack(t *testing.T) {
	if err := mdb.Pack(os.DirFS("伊索寓言"), "伊索寓言.mdb"); err != nil {
		t.Fatalf("Pack: %v", err)
	}
}

func TestUnpack(t *testing.T) {
	if err := mdb.Unpack("伊索寓言.mdb", "out"); err != nil {
		t.Fatalf("Unpack: %v", err)
	}
}
