package mdb_test

import (
	"archive/zip"
	"bytes"
	"errors"
	"io/fs"
	"os"
	"strings"
	"testing"

	mdb "github.com/carmel/mdbook-go"
)

func sampleManifest() *mdb.Manifest {
	return &mdb.Manifest{
		Version:  "1.0.0",
		Encoding: "UTF-8",
		Markdown: "GFM",
		Metadata: mdb.Metadata{
			ID:      "book-1",
			Title:   "Zstd Book",
			Author:  []string{"Tester"},
			Cover:   "assets/cover.jpg",
			Summary: "A test book with Zstandard Method 93.",
		},
		Catalog: []mdb.CatalogNode{
			{Title: "Chapter 1", File: "chapters/0001.md"},
		},
	}
}

func TestWriterAndReader_ZstdMethod93AndStored(t *testing.T) {
	m := sampleManifest()
	w, err := mdb.NewWriter(m)
	if err != nil {
		t.Fatalf("NewWriter: %v", err)
	}

	chapterData := []byte("# Chapter 1\n\n" + strings.Repeat("Hello MDB Zstd! ", 50))
	coverData := []byte{0xff, 0xd8, 0xff, 0xe0, 0x00, 0x10}

	if err := w.AddFile("chapters/0001.md", chapterData); err != nil {
		t.Fatalf("AddFile chapter: %v", err)
	}
	if err := w.AddFile("assets/cover.jpg", coverData); err != nil {
		t.Fatalf("AddFile cover: %v", err)
	}

	var buf bytes.Buffer
	if err := w.WriteTo(&buf, mdb.WithChecksums(true)); err != nil {
		t.Fatalf("WriteTo: %v", err)
	}

	// Verify actual ZIP headers use Method 93 for text/manifest and Method 0 (Stored) for .jpg.
	zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatalf("raw zip.NewReader: %v", err)
	}
	methods := make(map[string]uint16)
	for _, f := range zr.File {
		methods[f.Name] = f.Method
	}
	if methods["manifest.yaml"] != uint16(mdb.CompressionZstd) {
		t.Fatalf("expected manifest.yaml to use method 93, got %d", methods["manifest.yaml"])
	}
	if methods["chapters/0001.md"] != uint16(mdb.CompressionZstd) {
		t.Fatalf("expected chapters/0001.md to use method 93, got %d", methods["chapters/0001.md"])
	}
	if methods["assets/cover.jpg"] != uint16(mdb.CompressionStored) {
		t.Fatalf("expected assets/cover.jpg to use Stored (0), got %d", methods["assets/cover.jpg"])
	}

	// Read back via mdb.OpenReader with checksum verification.
	book, err := mdb.OpenReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()), mdb.WithVerifyChecksums(true))
	if err != nil {
		t.Fatalf("OpenReader: %v", err)
	}
	defer book.Close()

	gotCh, err := book.ReadFile("chapters/0001.md")
	if err != nil || !bytes.Equal(gotCh, chapterData) {
		t.Fatalf("ReadFile chapter mismatch: err=%v", err)
	}
	gotCover, err := fs.ReadFile(book.FS(), "assets/cover.jpg")
	if err != nil || !bytes.Equal(gotCover, coverData) {
		t.Fatalf("fs.ReadFile cover mismatch: err=%v", err)
	}
}

func TestWriter_Errors(t *testing.T) {
	m := sampleManifest()
	w, err := mdb.NewWriter(m)
	if err != nil {
		t.Fatalf("NewWriter: %v", err)
	}

	if err := w.AddFile("../escape.md", []byte("x")); !errors.Is(err, mdb.ErrInvalidPath) {
		t.Fatalf("expected ErrInvalidPath, got: %v", err)
	}
	if err := w.AddFile("manifest.yaml", []byte("x")); !errors.Is(err, mdb.ErrDuplicateEntry) {
		t.Fatalf("expected ErrDuplicateEntry for manifest.yaml, got: %v", err)
	}
	if err := w.AddFile("chapters/0001.md", []byte("ok")); err != nil {
		t.Fatalf("AddFile: %v", err)
	}
	if err := w.AddFile("chapters/0001.md", []byte("dup")); !errors.Is(err, mdb.ErrDuplicateEntry) {
		t.Fatalf("expected ErrDuplicateEntry, got: %v", err)
	}

	// Missing cover file should fail on WriteTo
	var buf bytes.Buffer
	if err := w.WriteTo(&buf); !errors.Is(err, mdb.ErrFileNotFound) {
		t.Fatalf("expected ErrFileNotFound for missing cover, got: %v", err)
	}
}

func TestReader_SecurityAndErrors(t *testing.T) {
	t.Run("duplicate zip entry", func(t *testing.T) {
		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		for i := 0; i < 2; i++ {
			fw, _ := zw.CreateHeader(&zip.FileHeader{Name: "manifest.yaml", Method: zip.Store})
			_, _ = fw.Write([]byte(validMinimalManifest))
		}
		zw.Close()

		_, err := mdb.OpenReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
		if !errors.Is(err, mdb.ErrDuplicateEntry) {
			t.Fatalf("expected ErrDuplicateEntry, got: %v", err)
		}
	})

	t.Run("zip slip entry", func(t *testing.T) {
		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		fw, _ := zw.Create("../evil.txt")
		_, _ = fw.Write([]byte("evil"))
		zw.Close()

		_, err := mdb.OpenReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
		if !errors.Is(err, mdb.ErrUnsafeArchive) || !errors.Is(err, mdb.ErrInvalidPath) {
			t.Fatalf("expected ErrUnsafeArchive + ErrInvalidPath, got: %v", err)
		}
	})

	t.Run("symlink entry rejected", func(t *testing.T) {
		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		hdr := &zip.FileHeader{Name: "link.md", Method: zip.Store}
		hdr.SetMode(os.ModeSymlink | 0o777)
		fw, _ := zw.CreateHeader(hdr)
		_, _ = fw.Write([]byte("/etc/passwd"))
		zw.Close()

		_, err := mdb.OpenReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
		if !errors.Is(err, mdb.ErrUnsafeArchive) {
			t.Fatalf("expected ErrUnsafeArchive for symlink, got: %v", err)
		}
	})

	t.Run("unsupported deflate method", func(t *testing.T) {
		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		fw, _ := zw.CreateHeader(&zip.FileHeader{Name: "manifest.yaml", Method: zip.Deflate})
		_, _ = fw.Write([]byte(validMinimalManifest))
		zw.Close()

		_, err := mdb.OpenReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
		if !errors.Is(err, mdb.ErrUnsupportedCompression) {
			t.Fatalf("expected ErrUnsupportedCompression, got: %v", err)
		}
	})

	t.Run("missing manifest", func(t *testing.T) {
		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		fw, _ := zw.CreateHeader(&zip.FileHeader{Name: "chapters/0001.md", Method: zip.Store})
		_, _ = fw.Write([]byte("# Hello"))
		zw.Close()

		_, err := mdb.OpenReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
		if !errors.Is(err, mdb.ErrFileNotFound) {
			t.Fatalf("expected ErrFileNotFound, got: %v", err)
		}
	})

	t.Run("missing referenced file", func(t *testing.T) {
		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		fw, _ := zw.CreateHeader(&zip.FileHeader{Name: "manifest.yaml", Method: zip.Store})
		_, _ = fw.Write([]byte(validMinimalManifest))
		zw.Close()

		_, err := mdb.OpenReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
		if !errors.Is(err, mdb.ErrFileNotFound) {
			t.Fatalf("expected ErrFileNotFound, got: %v", err)
		}
	})

	t.Run("zip bomb max file size", func(t *testing.T) {
		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		fw, _ := zw.CreateHeader(&zip.FileHeader{Name: "manifest.yaml", Method: zip.Store})
		_, _ = fw.Write([]byte(validMinimalManifest))
		ch, _ := zw.CreateHeader(&zip.FileHeader{Name: "chapters/0001.md", Method: zip.Store})
		_, _ = ch.Write([]byte(strings.Repeat("A", 2048)))
		zw.Close()

		_, err := mdb.OpenReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()), mdb.WithMaxFileSize(1024))
		if !errors.Is(err, mdb.ErrUnsafeArchive) {
			t.Fatalf("expected ErrUnsafeArchive for MaxFileSize, got: %v", err)
		}
	})

	t.Run("tampered checksum fails", func(t *testing.T) {
		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		fw, _ := zw.CreateHeader(&zip.FileHeader{Name: "manifest.yaml", Method: zip.Store})
		_, _ = fw.Write([]byte(validMinimalManifest))
		ch, _ := zw.CreateHeader(&zip.FileHeader{Name: "chapters/0001.md", Method: zip.Store})
		_, _ = ch.Write([]byte("# Chapter 1"))
		cs, _ := zw.CreateHeader(&zip.FileHeader{Name: "checksums.sha256", Method: zip.Store})
		_, _ = cs.Write([]byte(strings.Repeat("0", 64) + "  chapters/0001.md\n"))
		zw.Close()

		_, err := mdb.OpenReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()), mdb.WithVerifyChecksums(true))
		if !errors.Is(err, mdb.ErrIntegrityCheck) {
			t.Fatalf("expected ErrIntegrityCheck, got: %v", err)
		}
	})
}
