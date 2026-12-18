package mdb

import (
	"fmt"
	"io"
	"io/fs"
	"os"
)

// Book represents an opened MDB archive ready for reading and catalog traversal.
type Book struct {
	Manifest *Manifest
	fs       fs.FS
	archive  *zipArchive
	closer   io.Closer
}

// Open opens an MDB file from disk and validates its container and manifest.
func Open(path string, opts ...OpenOption) (*Book, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open %q: %w", path, err)
	}

	info, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, fmt.Errorf("stat %q: %w", path, err)
	}

	book, err := OpenReader(f, info.Size(), opts...)
	if err != nil {
		f.Close()
		return nil, err
	}
	book.closer = f
	return book, nil
}

// OpenReader opens an MDB archive from an io.ReaderAt with the given byte size.
func OpenReader(r io.ReaderAt, size int64, opts ...OpenOption) (*Book, error) {
	if r == nil {
		return nil, fmt.Errorf("reader must not be nil")
	}

	cfg := defaultOpenOptions()
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	archive, err := newZipArchive(r, size, cfg)
	if err != nil {
		return nil, err
	}

	if !archive.HasEntry(ManifestFileName) {
		return nil, fmt.Errorf("%w: missing %s", ErrFileNotFound, ManifestFileName)
	}

	manifestData, err := archive.ReadFile(ManifestFileName)
	if err != nil {
		return nil, err
	}

	valOpts := ValidationOptions{
		StrictUnknownFields: cfg.StrictUnknownFields,
		MaxCatalogDepth:     cfg.MaxCatalogDepth,
		MaxCatalogNodes:     cfg.MaxCatalogNodes,
	}

	manifest, err := ParseManifestWithOptions(manifestData, valOpts)
	if err != nil {
		return nil, err
	}

	for _, ref := range collectReferencedFiles(manifest) {
		if !archive.HasEntry(ref) {
			return nil, fmt.Errorf("%w: referenced file %q not found in archive", ErrFileNotFound, ref)
		}
	}

	if cfg.VerifyChecksums && archive.HasEntry(ChecksumsFileName) {
		if err := verifyChecksums(archive); err != nil {
			return nil, err
		}
	}

	return &Book{
		Manifest: manifest,
		fs:       archive.FS(),
		archive:  archive,
	}, nil
}

// ReadFile reads a file from the MDB package by its package-relative path.
func (b *Book) ReadFile(name string) ([]byte, error) {
	return b.archive.ReadFile(name)
}

// OpenFile opens a file from the MDB package as an fs.File.
func (b *Book) OpenFile(name string) (fs.File, error) {
	return b.archive.OpenFile(name)
}

// FS returns an fs.FS view over the MDB package contents.
func (b *Book) FS() fs.FS {
	return b.fs
}

// WalkCatalog traverses the main content catalog (Manifest.Catalog).
func (b *Book) WalkCatalog(visitor CatalogVisitor) error {
	return WalkCatalog(b.Manifest.Catalog, visitor)
}

// WalkContent traverses the main content catalog and reads each referenced file.
func (b *Book) WalkContent(visitor ContentVisitor) error {
	return WalkContent(b.fs, b.Manifest.Catalog, visitor)
}

// WalkBookContent traverses Frontmatter, Catalog, and Backmatter in standard reading order.
func (b *Book) WalkBookContent(visitor ContentVisitor) error {
	return WalkBookContent(b.fs, b.Manifest, visitor)
}

// WalkBookContentWithSection traverses Frontmatter, Catalog, and Backmatter with section context.
func (b *Book) WalkBookContentWithSection(visitor BookContentVisitor) error {
	return WalkBookContentWithSection(b.fs, b.Manifest, visitor)
}

// VerifyChecksums verifies checksums.sha256 if present in the archive.
// Returns nil if checksums.sha256 is not present or all checksums match.
func (b *Book) VerifyChecksums() error {
	if !b.archive.HasEntry(ChecksumsFileName) {
		return nil
	}
	return verifyChecksums(b.archive)
}

// Close releases any underlying file handle opened by Open.
func (b *Book) Close() error {
	if b.closer != nil {
		return b.closer.Close()
	}
	return nil
}
