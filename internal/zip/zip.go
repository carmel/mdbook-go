package mdbzip

import (
	"archive/zip"
	"fmt"
	"io"

	"github.com/klauspost/compress/zstd"
)

// MethodStored is ZIP compression method 0.
const MethodStored uint16 = zip.Store

// MethodZstd is ZIP compression method 93 (Zstandard).
const MethodZstd uint16 = 93

type zstdReadCloser struct {
	*zstd.Decoder
}

func (z *zstdReadCloser) Close() error {
	z.Decoder.Close()
	return nil
}

// RegisterZstdDecompressor registers the Zstandard (Method 93) decompressor on zr.
func RegisterZstdDecompressor(zr *zip.Reader) {
	zr.RegisterDecompressor(MethodZstd, func(r io.Reader) io.ReadCloser {
		dec, err := zstd.NewReader(r)
		if err != nil {
			return &errReadCloser{err: fmt.Errorf("init zstd decoder: %w", err)}
		}
		return &zstdReadCloser{Decoder: dec}
	})
}

// RegisterZstdCompressor registers the Zstandard (Method 93) compressor on zw.
func RegisterZstdCompressor(zw *zip.Writer, level int) {
	zw.RegisterCompressor(MethodZstd, func(w io.Writer) (io.WriteCloser, error) {
		var opts []zstd.EOption
		if level != 0 {
			opts = append(opts, zstd.WithEncoderLevel(zstd.EncoderLevelFromZstd(level)))
		}
		enc, err := zstd.NewWriter(w, opts...)
		if err != nil {
			return nil, fmt.Errorf("init zstd encoder: %w", err)
		}
		return enc, nil
	})
}

type errReadCloser struct {
	err error
}

func (e *errReadCloser) Read([]byte) (int, error) {
	return 0, e.err
}

func (e *errReadCloser) Close() error {
	return nil
}
