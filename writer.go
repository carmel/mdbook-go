package mdb

import (
	"archive/zip"
	"fmt"
	"io"
	"path"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/carmel/mdbook-go/internal/pathutil"
	mdbzip "github.com/carmel/mdbook-go/internal/zip"
)

// Writer builds and writes an MDB archive from a Manifest and added files.
type Writer struct {
	manifest *Manifest
	files    map[string][]byte
	mdFiles  map[string]bool
}

// NewWriter creates a new Writer after validating the manifest.
func NewWriter(manifest *Manifest) (*Writer, error) {
	if err := ValidateManifest(manifest); err != nil {
		return nil, err
	}

	mdFiles := make(map[string]bool)
	var collectMD func([]CatalogNode)
	collectMD = func(nodes []CatalogNode) {
		for i := range nodes {
			if nodes[i].File != "" {
				mdFiles[nodes[i].File] = true
			}
			if len(nodes[i].Catalog) > 0 {
				collectMD(nodes[i].Catalog)
			}
		}
	}
	collectMD(manifest.Frontmatter)
	collectMD(manifest.Catalog)
	collectMD(manifest.Backmatter)

	return &Writer{
		manifest: manifest,
		files:    make(map[string][]byte),
		mdFiles:  mdFiles,
	}, nil
}

// AddFile adds a file to the archive at the package-relative path name.
func (w *Writer) AddFile(name string, content []byte) error {
	clean, err := pathutil.ValidateEntryPath(name)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidPath, err)
	}

	if clean == ManifestFileName {
		return fmt.Errorf("%w: cannot overwrite %s", ErrDuplicateEntry, ManifestFileName)
	}
	if clean == ChecksumsFileName {
		return fmt.Errorf("%w: %s is managed by writer", ErrDuplicateEntry, ChecksumsFileName)
	}
	if _, exists := w.files[clean]; exists {
		return fmt.Errorf("%w: %q", ErrDuplicateEntry, clean)
	}

	if w.mdFiles[clean] || strings.EqualFold(path.Ext(clean), ".md") {
		if !utf8.Valid(content) {
			return fmt.Errorf("%w: markdown file %q must be valid UTF-8", ErrInvalidManifest, clean)
		}
	}

	cp := make([]byte, len(content))
	copy(cp, content)
	w.files[clean] = cp
	return nil
}

// WriteTo serializes the manifest and writes all files into dst as a valid MDB ZIP archive.
func (w *Writer) WriteTo(dst io.Writer, opts ...WriteOption) error {
	if dst == nil {
		return fmt.Errorf("destination writer must not be nil")
	}

	cfg := defaultWriteOptions()
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	if cfg.Compression.Method != CompressionStored && cfg.Compression.Method != CompressionZstd {
		return fmt.Errorf("%w: %s", ErrUnsupportedCompression, cfg.Compression.Method)
	}

	for _, ref := range collectReferencedFiles(w.manifest) {
		if _, ok := w.files[ref]; !ok {
			return fmt.Errorf("%w: referenced file %q was not added", ErrFileNotFound, ref)
		}
	}

	manifestBytes, err := MarshalManifest(w.manifest)
	if err != nil {
		return err
	}

	allEntries := make(map[string][]byte, len(w.files)+2)
	allEntries[ManifestFileName] = manifestBytes
	for k, v := range w.files {
		allEntries[k] = v
	}
	if cfg.IncludeChecksums {
		allEntries[ChecksumsFileName] = formatChecksums(allEntries)
	}

	zw := zip.NewWriter(dst)
	mdbzip.RegisterZstdCompressor(zw, cfg.Compression.Level)

	names := make([]string, 0, len(allEntries))
	for name := range allEntries {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, name := range names {
		method := compressionMethodForEntry(name, cfg.Compression.Method)
		hdr := &zip.FileHeader{
			Name:   name,
			Method: uint16(method),
		}
		entryWriter, err := zw.CreateHeader(hdr)
		if err != nil {
			zw.Close()
			return fmt.Errorf("create zip entry %q: %w", name, err)
		}
		if _, err := entryWriter.Write(allEntries[name]); err != nil {
			zw.Close()
			return fmt.Errorf("write zip entry %q: %w", name, err)
		}
	}

	if err := zw.Close(); err != nil {
		return fmt.Errorf("close zip writer: %w", err)
	}
	return nil
}

func compressionMethodForEntry(name string, defaultMethod CompressionMethod) CompressionMethod {
	if defaultMethod == CompressionStored {
		return CompressionStored
	}
	switch strings.ToLower(path.Ext(name)) {
	case ".jpg", ".jpeg", ".png", ".webp", ".gif", ".avif", ".mp3", ".mp4", ".m4a", ".ogg", ".opus", ".zip", ".gz", ".zst":
		return CompressionStored
	default:
		return defaultMethod
	}
}
