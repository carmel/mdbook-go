package mdb

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/carmel/mdbook-go/internal/pathutil"
)

// Unpack opens an MDB archive at source, validates its entries, manifest, and optional
// checksums, and safely extracts all files into destination.
func Unpack(source string, destination string, opts ...UnpackOption) error {
	if source == "" {
		return fmt.Errorf("%w: source path must not be empty", ErrInvalidPath)
	}
	if destination == "" {
		return fmt.Errorf("%w: destination path must not be empty", ErrInvalidPath)
	}

	cfg := defaultUnpackOptions()
	cfg.VerifyChecksums = true
	cfg.Open.VerifyChecksums = true
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	openOpts := []OpenOption{
		WithMaxEntries(cfg.Open.MaxEntries),
		WithMaxFileSize(cfg.Open.MaxFileSize),
		WithMaxTotalSize(cfg.Open.MaxTotalSize),
		WithMaxManifestSize(cfg.Open.MaxManifestSize),
		WithMaxCompressionRatio(cfg.Open.MaxCompressionRatio),
		WithMaxCatalogDepth(cfg.Open.MaxCatalogDepth),
		WithMaxCatalogNodes(cfg.Open.MaxCatalogNodes),
		WithStrictUnknownFields(cfg.Open.StrictUnknownFields),
		WithVerifyChecksums(cfg.VerifyChecksums),
	}

	book, err := Open(source, openOpts...)
	if err != nil {
		return err
	}
	defer book.Close()

	absDest, err := filepath.Abs(destination)
	if err != nil {
		return fmt.Errorf("resolve destination path: %w", err)
	}
	if err := os.MkdirAll(absDest, 0o755); err != nil {
		return fmt.Errorf("create destination directory: %w", err)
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
	collectMD(book.Manifest.Frontmatter)
	collectMD(book.Manifest.Catalog)
	collectMD(book.Manifest.Backmatter)

	destPrefix := absDest + string(filepath.Separator)

	for _, entry := range book.archive.Entries() {
		clean, err := pathutil.ValidateEntryPath(entry)
		if err != nil {
			return fmt.Errorf("%w: %w: %v", ErrUnsafeArchive, ErrInvalidPath, err)
		}

		targetPath := filepath.Join(absDest, filepath.FromSlash(clean))
		if !strings.HasPrefix(targetPath, destPrefix) {
			return fmt.Errorf("%w: %w: %q escapes destination directory", ErrUnsafeArchive, ErrInvalidPath, clean)
		}

		if !cfg.Overwrite {
			if _, err := os.Lstat(targetPath); err == nil {
				return fmt.Errorf("destination file %q already exists", targetPath)
			}
		}

		data, err := book.ReadFile(clean)
		if err != nil {
			return err
		}

		if mdFiles[clean] && !utf8.Valid(data) {
			return fmt.Errorf("%w: content file %q is not valid UTF-8", ErrInvalidManifest, clean)
		}

		if err := os.MkdirAll(filepath.Dir(targetPath), 0o755); err != nil {
			return fmt.Errorf("create parent directory for %q: %w", targetPath, err)
		}
		if err := os.WriteFile(targetPath, data, 0o644); err != nil {
			return fmt.Errorf("write %q: %w", targetPath, err)
		}
	}

	return nil
}
