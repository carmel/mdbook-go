package mdb

// Default security limits applied when opening or unpacking an MDB archive.
const (
	DefaultMaxEntries          = 10000
	DefaultMaxFileSize         = 64 << 20  // 64 MiB
	DefaultMaxTotalSize        = 512 << 20 // 512 MiB
	DefaultMaxManifestSize     = 10 << 20  // 10 MiB
	DefaultMaxCompressionRatio = 100.0
	DefaultMaxCatalogDepth     = 64
	DefaultMaxCatalogNodes     = 100000
)

// ValidationOptions configures strictness and structural limits during manifest validation.
type ValidationOptions struct {
	StrictUnknownFields bool
	MaxCatalogDepth     int
	MaxCatalogNodes     int
}

func defaultValidationOptions() ValidationOptions {
	return ValidationOptions{
		MaxCatalogDepth: DefaultMaxCatalogDepth,
		MaxCatalogNodes: DefaultMaxCatalogNodes,
	}
}

// OpenOptions configures resource limits and validation behavior when opening an MDB archive.
type OpenOptions struct {
	MaxEntries          int
	MaxFileSize         int64
	MaxTotalSize        int64
	MaxManifestSize     int64
	MaxCompressionRatio float64
	MaxCatalogDepth     int
	MaxCatalogNodes     int
	StrictUnknownFields bool
	VerifyChecksums     bool
}

func defaultOpenOptions() OpenOptions {
	return OpenOptions{
		MaxEntries:          DefaultMaxEntries,
		MaxFileSize:         DefaultMaxFileSize,
		MaxTotalSize:        DefaultMaxTotalSize,
		MaxManifestSize:     DefaultMaxManifestSize,
		MaxCompressionRatio: DefaultMaxCompressionRatio,
		MaxCatalogDepth:     DefaultMaxCatalogDepth,
		MaxCatalogNodes:     DefaultMaxCatalogNodes,
	}
}

// OpenOption mutates OpenOptions.
type OpenOption func(*OpenOptions)

// WithMaxEntries sets the maximum number of ZIP entries allowed in an archive.
func WithMaxEntries(n int) OpenOption {
	return func(o *OpenOptions) { o.MaxEntries = n }
}

// WithMaxFileSize sets the maximum uncompressed size in bytes for a single entry.
func WithMaxFileSize(n int64) OpenOption {
	return func(o *OpenOptions) { o.MaxFileSize = n }
}

// WithMaxTotalSize sets the maximum total uncompressed size in bytes across all entries.
func WithMaxTotalSize(n int64) OpenOption {
	return func(o *OpenOptions) { o.MaxTotalSize = n }
}

// WithMaxManifestSize sets the maximum uncompressed size in bytes for manifest.yaml.
func WithMaxManifestSize(n int64) OpenOption {
	return func(o *OpenOptions) { o.MaxManifestSize = n }
}

// WithMaxCompressionRatio sets the maximum allowed uncompressed-to-compressed ratio.
func WithMaxCompressionRatio(r float64) OpenOption {
	return func(o *OpenOptions) { o.MaxCompressionRatio = r }
}

// WithMaxCatalogDepth sets the maximum allowed catalog nesting depth.
func WithMaxCatalogDepth(d int) OpenOption {
	return func(o *OpenOptions) { o.MaxCatalogDepth = d }
}

// WithMaxCatalogNodes sets the maximum total number of catalog nodes across all sections.
func WithMaxCatalogNodes(n int) OpenOption {
	return func(o *OpenOptions) { o.MaxCatalogNodes = n }
}

// WithStrictUnknownFields rejects unknown fields in standard manifest objects when true.
func WithStrictUnknownFields(strict bool) OpenOption {
	return func(o *OpenOptions) { o.StrictUnknownFields = strict }
}

// WithVerifyChecksums enables verification of checksums.sha256 if present when opening.
func WithVerifyChecksums(verify bool) OpenOption {
	return func(o *OpenOptions) { o.VerifyChecksums = verify }
}

// WriteOptions configures archive writing behavior.
type WriteOptions struct {
	Compression      CompressionOptions
	IncludeChecksums bool
}

func defaultWriteOptions() WriteOptions {
	return WriteOptions{
		Compression: CompressionOptions{
			Method: CompressionZstd,
		},
	}
}

// WriteOption mutates WriteOptions.
type WriteOption func(*WriteOptions)

// WithCompressionMethod sets the default ZIP compression method for written entries.
func WithCompressionMethod(method CompressionMethod) WriteOption {
	return func(o *WriteOptions) { o.Compression.Method = method }
}

// WithCompressionLevel sets the compression level for written entries.
func WithCompressionLevel(level int) WriteOption {
	return func(o *WriteOptions) { o.Compression.Level = level }
}

// WithCompression sets the compression options for written entries.
func WithCompression(opts CompressionOptions) WriteOption {
	return func(o *WriteOptions) { o.Compression = opts }
}

// WithChecksums controls whether checksums.sha256 is generated and written to the archive.
func WithChecksums(include bool) WriteOption {
	return func(o *WriteOptions) { o.IncludeChecksums = include }
}

// PackOptions configures directory/FS packing behavior.
type PackOptions struct {
	Compression      CompressionOptions
	IncludeChecksums bool
	Validation       ValidationOptions
}

func defaultPackOptions() PackOptions {
	return PackOptions{
		Compression: CompressionOptions{
			Method: CompressionZstd,
		},
		Validation: defaultValidationOptions(),
	}
}

// PackOption mutates PackOptions.
type PackOption func(*PackOptions)

// WithPackCompression sets the compression options used when packing an MDB archive.
func WithPackCompression(opts CompressionOptions) PackOption {
	return func(o *PackOptions) { o.Compression = opts }
}

// WithPackChecksums controls whether checksums.sha256 is generated when packing.
func WithPackChecksums(include bool) PackOption {
	return func(o *PackOptions) { o.IncludeChecksums = include }
}

// WithPackValidation sets the manifest validation options used when packing.
func WithPackValidation(opts ValidationOptions) PackOption {
	return func(o *PackOptions) { o.Validation = opts }
}

// UnpackOptions configures archive unpacking behavior.
type UnpackOptions struct {
	Open            OpenOptions
	VerifyChecksums bool
	Overwrite       bool
}

func defaultUnpackOptions() UnpackOptions {
	return UnpackOptions{
		Open: defaultOpenOptions(),
	}
}

// UnpackOption mutates UnpackOptions.
type UnpackOption func(*UnpackOptions)

// WithUnpackOpenOptions applies OpenOptions when reading the archive to unpack.
func WithUnpackOpenOptions(opts ...OpenOption) UnpackOption {
	return func(o *UnpackOptions) {
		for _, opt := range opts {
			opt(&o.Open)
		}
	}
}

// WithUnpackVerifyChecksums requires checksums.sha256 verification when present (or fails if missing? No, verifies if present, or if VerifyChecksums is true).
func WithUnpackVerifyChecksums(verify bool) UnpackOption {
	return func(o *UnpackOptions) {
		o.VerifyChecksums = verify
		o.Open.VerifyChecksums = verify
	}
}

// WithUnpackOverwrite allows overwriting existing files in the destination directory.
func WithUnpackOverwrite(overwrite bool) UnpackOption {
	return func(o *UnpackOptions) { o.Overwrite = overwrite }
}
