package mdb

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/carmel/mdbook-go/internal/pathutil"
)

// Pack reads an MDB directory or fs.FS, validates its manifest and referenced files,
// and writes a compressed MDB archive to destination.
func Pack(source fs.FS, destination string, opts ...PackOption) error {
	if source == nil {
		return fmt.Errorf("source filesystem must not be nil")
	}
	if destination == "" {
		return fmt.Errorf("%w: destination path must not be empty", ErrInvalidPath)
	}

	cfg := defaultPackOptions()
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	manifestData, err := fs.ReadFile(source, ManifestFileName)
	if err != nil {
		return fmt.Errorf("%w: read %s: %v", ErrFileNotFound, ManifestFileName, err)
	}

	manifest, err := ParseManifestWithOptions(manifestData, cfg.Validation)
	if err != nil {
		return err
	}

	w, err := NewWriter(manifest)
	if err != nil {
		return err
	}

	err = fs.WalkDir(source, ".", func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if p == "." {
			return nil
		}
		if d.Type()&fs.ModeSymlink != 0 {
			return fmt.Errorf("%w: symbolic link %q is not allowed", ErrUnsafeArchive, p)
		}
		if d.IsDir() {
			return nil
		}

		clean, err := pathutil.ValidateEntryPath(p)
		if err != nil {
			return fmt.Errorf("%w: %v", ErrInvalidPath, err)
		}
		if clean == ManifestFileName || clean == ChecksumsFileName {
			return nil
		}

		data, err := fs.ReadFile(source, p)
		if err != nil {
			return fmt.Errorf("read %q: %w", p, err)
		}
		return w.AddFile(clean, data)
	})
	if err != nil {
		return err
	}

	destDir := filepath.Dir(destination)
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return fmt.Errorf("create destination directory: %w", err)
	}

	tmpFile, err := os.CreateTemp(destDir, ".mdb-pack-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	tmpPath := tmpFile.Name()
	cleanup := true
	defer func() {
		if cleanup {
			tmpFile.Close()
			os.Remove(tmpPath)
		}
	}()

	writeOpts := []WriteOption{
		WithCompression(cfg.Compression),
		WithChecksums(cfg.IncludeChecksums),
	}
	if err := w.WriteTo(tmpFile, writeOpts...); err != nil {
		return err
	}
	if err := tmpFile.Close(); err != nil {
		return fmt.Errorf("close temp file: %w", err)
	}
	if err := os.Rename(tmpPath, destination); err != nil {
		return fmt.Errorf("rename temp file to %q: %w", destination, err)
	}
	cleanup = false
	return nil
}
