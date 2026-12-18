package mdb

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/carmel/mdbook-go/internal/pathutil"
	mdbzip "github.com/carmel/mdbook-go/internal/zip"
)

// ArchiveReader abstracts read access to an MDB container.
type ArchiveReader interface {
	ReadFile(name string) ([]byte, error)
	OpenFile(name string) (fs.File, error)
	Entries() []string
	FS() fs.FS
}

type zipArchive struct {
	zr        *zip.Reader
	files     map[string]*zip.File
	entries   []string
	opts      OpenOptions
	mu        sync.Mutex
	totalRead int64
}

func newZipArchive(r io.ReaderAt, size int64, opts OpenOptions) (*zipArchive, error) {
	zr, err := zip.NewReader(r, size)
	if err != nil {
		return nil, fmt.Errorf("%w: open zip: %v", ErrUnsafeArchive, err)
	}
	mdbzip.RegisterZstdDecompressor(zr)

	if opts.MaxEntries > 0 && len(zr.File) > opts.MaxEntries {
		return nil, fmt.Errorf("%w: entry count %d exceeds limit %d", ErrUnsafeArchive, len(zr.File), opts.MaxEntries)
	}

	files := make(map[string]*zip.File, len(zr.File))
	var entries []string

	for _, f := range zr.File {
		if f.Mode()&os.ModeSymlink != 0 {
			return nil, fmt.Errorf("%w: symbolic link entry %q is not allowed", ErrUnsafeArchive, f.Name)
		}

		clean, isDir, err := pathutil.ValidateDirOrFileEntry(f.Name)
		if err != nil {
			return nil, fmt.Errorf("%w: %w: %q: %v", ErrUnsafeArchive, ErrInvalidPath, f.Name, err)
		}

		if isDir {
			continue
		}

		if _, dup := files[clean]; dup {
			return nil, fmt.Errorf("%w: %w: %q", ErrUnsafeArchive, ErrDuplicateEntry, clean)
		}

		if CompressionMethod(f.Method) != CompressionStored && CompressionMethod(f.Method) != CompressionZstd {
			return nil, fmt.Errorf("%w: entry %q uses method %d", ErrUnsupportedCompression, clean, f.Method)
		}

		if opts.MaxFileSize > 0 && f.UncompressedSize64 > uint64(opts.MaxFileSize) {
			return nil, fmt.Errorf("%w: entry %q declared size %d exceeds max file size %d",
				ErrUnsafeArchive, clean, f.UncompressedSize64, opts.MaxFileSize)
		}

		if opts.MaxCompressionRatio > 0 && CompressionMethod(f.Method) != CompressionStored && f.UncompressedSize64 > 1024 {
			comp := f.CompressedSize64
			if comp == 0 {
				comp = 1
			}
			ratio := float64(f.UncompressedSize64) / float64(comp)
			if ratio > opts.MaxCompressionRatio {
				return nil, fmt.Errorf("%w: entry %q compression ratio %.1f exceeds limit %.1f",
					ErrUnsafeArchive, clean, ratio, opts.MaxCompressionRatio)
			}
		}

		files[clean] = f
		entries = append(entries, clean)
	}

	sort.Strings(entries)
	return &zipArchive{
		zr:      zr,
		files:   files,
		entries: entries,
		opts:    opts,
	}, nil
}

func (a *zipArchive) Entries() []string {
	out := make([]string, len(a.entries))
	copy(out, a.entries)
	return out
}

func (a *zipArchive) HasEntry(name string) bool {
	_, ok := a.files[name]
	return ok
}

func (a *zipArchive) ReadFile(name string) ([]byte, error) {
	clean, err := pathutil.ValidateEntryPath(name)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidPath, err)
	}

	f, ok := a.files[clean]
	if !ok {
		return nil, fmt.Errorf("%w: %q", ErrFileNotFound, clean)
	}

	maxSize := a.opts.MaxFileSize
	if clean == ManifestFileName && a.opts.MaxManifestSize > 0 && (maxSize == 0 || a.opts.MaxManifestSize < maxSize) {
		maxSize = a.opts.MaxManifestSize
	}

	rc, err := f.Open()
	if err != nil {
		return nil, fmt.Errorf("open zip entry %q: %w", clean, err)
	}
	defer rc.Close()

	var reader io.Reader = rc
	if maxSize > 0 {
		reader = io.LimitReader(rc, maxSize+1)
	}

	data, err := io.ReadAll(reader)
	if err != nil {
		return nil, fmt.Errorf("read zip entry %q: %w", clean, err)
	}

	if maxSize > 0 && int64(len(data)) > maxSize {
		return nil, fmt.Errorf("%w: entry %q decompressed size exceeds limit %d", ErrUnsafeArchive, clean, maxSize)
	}

	if a.opts.MaxCompressionRatio > 0 && CompressionMethod(f.Method) != CompressionStored && len(data) > 1024 {
		comp := f.CompressedSize64
		if comp == 0 {
			comp = 1
		}
		ratio := float64(len(data)) / float64(comp)
		if ratio > a.opts.MaxCompressionRatio {
			return nil, fmt.Errorf("%w: entry %q actual compression ratio %.1f exceeds limit %.1f",
				ErrUnsafeArchive, clean, ratio, a.opts.MaxCompressionRatio)
		}
	}

	a.mu.Lock()
	a.totalRead += int64(len(data))
	total := a.totalRead
	a.mu.Unlock()

	if a.opts.MaxTotalSize > 0 && total > a.opts.MaxTotalSize {
		return nil, fmt.Errorf("%w: total decompressed size %d exceeds limit %d", ErrUnsafeArchive, total, a.opts.MaxTotalSize)
	}

	return data, nil
}

func (a *zipArchive) OpenFile(name string) (fs.File, error) {
	if name == "." {
		return &syntheticDirFile{name: ".", entries: a.listDir("")}, nil
	}

	clean, err := pathutil.ValidateEntryPath(name)
	if err != nil {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fmt.Errorf("%w: %v", ErrInvalidPath, err)}
	}

	if f, ok := a.files[clean]; ok {
		rc, err := f.Open()
		if err != nil {
			return nil, &fs.PathError{Op: "open", Path: name, Err: err}
		}
		return &archiveFile{
			name:   path.Base(clean),
			info:   f.FileInfo(),
			rc:     rc,
			limit:  a.opts.MaxFileSize,
			method: CompressionMethod(f.Method),
			compSz: f.CompressedSize64,
			ratio:  a.opts.MaxCompressionRatio,
		}, nil
	}

	if dirEntries := a.listDir(clean); len(dirEntries) > 0 {
		return &syntheticDirFile{name: path.Base(clean), entries: dirEntries}, nil
	}

	return nil, &fs.PathError{Op: "open", Path: name, Err: fmt.Errorf("%w: %q", ErrFileNotFound, clean)}
}

func (a *zipArchive) listDir(dir string) []fs.DirEntry {
	prefix := ""
	if dir != "" {
		prefix = dir + "/"
	}
	seen := make(map[string]bool)
	var out []fs.DirEntry

	for _, entry := range a.entries {
		if !strings.HasPrefix(entry, prefix) {
			continue
		}
		rest := strings.TrimPrefix(entry, prefix)
		if rest == "" {
			continue
		}
		if idx := strings.IndexByte(rest, '/'); idx >= 0 {
			sub := rest[:idx]
			if !seen[sub] {
				seen[sub] = true
				out = append(out, &syntheticDirEntry{name: sub, isDir: true})
			}
		} else {
			if !seen[rest] {
				seen[rest] = true
				out = append(out, &syntheticDirEntry{name: rest, info: a.files[entry].FileInfo()})
			}
		}
	}
	return out
}

func (a *zipArchive) FS() fs.FS {
	return &archiveFS{archive: a}
}

type archiveFS struct {
	archive *zipArchive
}

func (f *archiveFS) Open(name string) (fs.File, error) {
	if !fs.ValidPath(name) {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrInvalid}
	}
	return f.archive.OpenFile(name)
}

func (f *archiveFS) ReadFile(name string) ([]byte, error) {
	if !fs.ValidPath(name) {
		return nil, &fs.PathError{Op: "read", Path: name, Err: fs.ErrInvalid}
	}
	return f.archive.ReadFile(name)
}

type archiveFile struct {
	name   string
	info   fs.FileInfo
	rc     io.ReadCloser
	limit  int64
	read   int64
	method CompressionMethod
	compSz uint64
	ratio  float64
}

func (f *archiveFile) Stat() (fs.FileInfo, error) { return f.info, nil }
func (f *archiveFile) Close() error               { return f.rc.Close() }

func (f *archiveFile) Read(p []byte) (int, error) {
	n, err := f.rc.Read(p)
	f.read += int64(n)
	if f.limit > 0 && f.read > f.limit {
		return n, fmt.Errorf("%w: file %q exceeds max size %d", ErrUnsafeArchive, f.name, f.limit)
	}
	if f.ratio > 0 && f.method != CompressionStored && f.read > 1024 {
		comp := f.compSz
		if comp == 0 {
			comp = 1
		}
		if float64(f.read)/float64(comp) > f.ratio {
			return n, fmt.Errorf("%w: file %q exceeds max compression ratio %.1f", ErrUnsafeArchive, f.name, f.ratio)
		}
	}
	return n, err
}

type syntheticDirFile struct {
	name    string
	entries []fs.DirEntry
	offset  int
}

func (d *syntheticDirFile) Stat() (fs.FileInfo, error) {
	return &syntheticDirInfo{name: d.name, isDir: true}, nil
}
func (d *syntheticDirFile) Read([]byte) (int, error) {
	return 0, &fs.PathError{Op: "read", Path: d.name, Err: fs.ErrInvalid}
}
func (d *syntheticDirFile) Close() error { return nil }
func (d *syntheticDirFile) ReadDir(n int) ([]fs.DirEntry, error) {
	if n <= 0 {
		out := d.entries[d.offset:]
		d.offset = len(d.entries)
		return out, nil
	}
	if d.offset >= len(d.entries) {
		return nil, io.EOF
	}
	end := d.offset + n
	if end > len(d.entries) {
		end = len(d.entries)
	}
	out := d.entries[d.offset:end]
	d.offset = end
	return out, nil
}

type syntheticDirEntry struct {
	name  string
	isDir bool
	info  fs.FileInfo
}

func (e *syntheticDirEntry) Name() string { return e.name }
func (e *syntheticDirEntry) IsDir() bool  { return e.isDir }
func (e *syntheticDirEntry) Type() fs.FileMode {
	if e.isDir {
		return fs.ModeDir
	}
	if e.info != nil {
		return e.info.Mode().Type()
	}
	return 0
}
func (e *syntheticDirEntry) Info() (fs.FileInfo, error) {
	if e.info != nil {
		return e.info, nil
	}
	return &syntheticDirInfo{name: e.name, isDir: e.isDir}, nil
}

type syntheticDirInfo struct {
	name  string
	isDir bool
}

func (i *syntheticDirInfo) Name() string       { return i.name }
func (i *syntheticDirInfo) Size() int64        { return 0 }
func (i *syntheticDirInfo) ModTime() time.Time { return time.Time{} }
func (i *syntheticDirInfo) IsDir() bool        { return i.isDir }
func (i *syntheticDirInfo) Sys() any           { return nil }
func (i *syntheticDirInfo) Mode() fs.FileMode {
	if i.isDir {
		return fs.ModeDir | 0o555
	}
	return 0o444
}

func verifyChecksums(a *zipArchive) error {
	raw, err := a.ReadFile(ChecksumsFileName)
	if err != nil {
		return err
	}
	expected, err := parseChecksums(raw)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrIntegrityCheck, err)
	}
	for name, wantHex := range expected {
		data, err := a.ReadFile(name)
		if err != nil {
			return fmt.Errorf("%w: missing checksummed file %q: %v", ErrIntegrityCheck, name, err)
		}
		sum := sha256.Sum256(data)
		gotHex := hex.EncodeToString(sum[:])
		if !strings.EqualFold(gotHex, wantHex) {
			return fmt.Errorf("%w: checksum mismatch for %q (got %s, want %s)", ErrIntegrityCheck, name, gotHex, wantHex)
		}
	}
	return nil
}

func parseChecksums(data []byte) (map[string]string, error) {
	out := make(map[string]string)
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	for idx, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.SplitN(line, "  ", 2)
		if len(fields) != 2 {
			// Fallback to single space or tab if formatted differently
			parts := strings.Fields(line)
			if len(parts) != 2 {
				return nil, fmt.Errorf("checksums.sha256 line %d: invalid format", idx+1)
			}
			fields = parts
		}
		hashHex := strings.TrimSpace(fields[0])
		filePath := strings.TrimSpace(fields[1])
		if len(hashHex) != 64 {
			return nil, fmt.Errorf("checksums.sha256 line %d: invalid SHA-256 hex length", idx+1)
		}
		if _, err := hex.DecodeString(hashHex); err != nil {
			return nil, fmt.Errorf("checksums.sha256 line %d: invalid hex: %v", idx+1, err)
		}
		clean, err := pathutil.ValidateEntryPath(filePath)
		if err != nil {
			return nil, fmt.Errorf("checksums.sha256 line %d: %w: %v", idx+1, ErrInvalidPath, err)
		}
		out[clean] = hashHex
	}
	return out, nil
}

func formatChecksums(files map[string][]byte) []byte {
	names := make([]string, 0, len(files))
	for name := range files {
		if name == ChecksumsFileName {
			continue
		}
		names = append(names, name)
	}
	sort.Strings(names)

	var buf bytes.Buffer
	for _, name := range names {
		sum := sha256.Sum256(files[name])
		fmt.Fprintf(&buf, "%s  %s\n", hex.EncodeToString(sum[:]), name)
	}
	return buf.Bytes()
}
