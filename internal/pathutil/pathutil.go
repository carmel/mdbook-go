package pathutil

import (
	"fmt"
	"path"
	"strings"
	"unicode/utf8"
)

// ValidateEntryPath validates that p is a safe, relative, slash-separated MDB package path.
// It rejects empty paths, NUL bytes, non-UTF-8 strings, backslashes, leading/trailing slashes,
// Windows drive prefixes, empty path segments, and "." or ".." segments.
func ValidateEntryPath(p string) (string, error) {
	if p == "" {
		return "", fmt.Errorf("empty path")
	}
	if !utf8.ValidString(p) {
		return "", fmt.Errorf("path %q is not valid UTF-8", p)
	}
	if strings.ContainsRune(p, 0) {
		return "", fmt.Errorf("path %q contains NUL byte", p)
	}
	if strings.ContainsRune(p, '\\') {
		return "", fmt.Errorf("path %q contains backslash", p)
	}
	if strings.HasPrefix(p, "/") {
		return "", fmt.Errorf("path %q must be relative, not absolute", p)
	}
	if strings.HasSuffix(p, "/") {
		return "", fmt.Errorf("path %q must not end with '/'", p)
	}
	if len(p) >= 2 && isASCIIAlpha(p[0]) && p[1] == ':' {
		return "", fmt.Errorf("path %q contains drive letter", p)
	}

	segments := strings.Split(p, "/")
	for _, seg := range segments {
		if seg == "" {
			return "", fmt.Errorf("path %q contains empty segment", p)
		}
		if seg == "." || seg == ".." {
			return "", fmt.Errorf("path %q contains disallowed segment %q", p, seg)
		}
	}

	return p, nil
}

// ValidateDirOrFileEntry validates a raw ZIP entry name (which may be a directory ending with '/').
// Returns the cleaned relative path and whether it represents a directory entry.
func ValidateDirOrFileEntry(p string) (string, bool, error) {
	if p == "" {
		return "", false, fmt.Errorf("empty zip entry name")
	}
	isDir := strings.HasSuffix(p, "/")
	trimmed := strings.TrimSuffix(p, "/")
	if trimmed == "" {
		return "", false, fmt.Errorf("invalid zip entry name %q", p)
	}
	clean, err := ValidateEntryPath(trimmed)
	if err != nil {
		return "", false, err
	}
	return clean, isDir, nil
}

// ResolveRelative resolves a resource reference found inside baseFile (a package-relative file path)
// and ensures the resolved target stays strictly within the MDB package root.
func ResolveRelative(baseFile, ref string) (string, error) {
	if ref == "" {
		return "", fmt.Errorf("empty resource reference")
	}
	if strings.ContainsRune(ref, '\\') {
		return "", fmt.Errorf("resource reference %q contains backslash", ref)
	}
	if strings.HasPrefix(ref, "/") {
		return "", fmt.Errorf("resource reference %q must be relative", ref)
	}
	if len(ref) >= 2 && isASCIIAlpha(ref[0]) && ref[1] == ':' {
		return "", fmt.Errorf("resource reference %q contains drive letter", ref)
	}
	if _, err := ValidateEntryPath(baseFile); err != nil {
		return "", fmt.Errorf("invalid base file %q: %w", baseFile, err)
	}

	dir := path.Dir(baseFile)
	var joined string
	if dir == "." {
		joined = path.Clean(ref)
	} else {
		joined = path.Clean(dir + "/" + ref)
	}

	if joined == "." || joined == ".." || strings.HasPrefix(joined, "../") {
		return "", fmt.Errorf("resource reference %q escapes package root from %q", ref, baseFile)
	}

	return ValidateEntryPath(joined)
}

func isASCIIAlpha(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}
