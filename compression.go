package mdb

import "fmt"

// CompressionMethod identifies a ZIP compression method supported by MDB 1.0.
type CompressionMethod uint16

const (
	// CompressionStored is ZIP compression method 0 (uncompressed).
	CompressionStored CompressionMethod = 0
	// CompressionZstd is ZIP compression method 93 (Zstandard).
	CompressionZstd CompressionMethod = 93
)

// String returns the human-readable name of the compression method.
func (m CompressionMethod) String() string {
	switch m {
	case CompressionStored:
		return "Stored (0)"
	case CompressionZstd:
		return "Zstandard (93)"
	default:
		return fmt.Sprintf("Unknown (%d)", uint16(m))
	}
}

// CompressionOptions configures ZIP entry compression.
type CompressionOptions struct {
	Method CompressionMethod
	Level  int
}
