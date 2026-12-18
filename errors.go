package mdb

import "errors"

// Sentinel errors returned by the mdb package. Callers can inspect them with errors.Is.
var (
	ErrInvalidManifest        = errors.New("invalid manifest")
	ErrInvalidVersion         = errors.New("invalid version")
	ErrInvalidPath            = errors.New("invalid path")
	ErrFileNotFound           = errors.New("file not found")
	ErrDuplicateEntry         = errors.New("duplicate zip entry")
	ErrUnsupportedCompression = errors.New("unsupported compression")
	ErrIntegrityCheck         = errors.New("integrity check failed")
	ErrUnsafeArchive          = errors.New("unsafe archive")
)
