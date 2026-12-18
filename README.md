# MDB Go

**Go implementation of the MDB (Markdown Book) format.**

MDB Go is a Go library for working with MDB books — an open, portable, and extensible ebook format built on Markdown.

It provides the core functionality for reading, parsing, validating, and creating MDB files, making it easy to integrate MDB support into Go applications.

> **Status:** Under active development.

## About MDB

MDB (Markdown Book) is an open ebook format designed to make books easy to create, read, edit, distribute, and process.

Unlike traditional ebook formats, MDB uses Markdown as its primary content format and YAML as its metadata format. An MDB book is packaged as a ZIP archive, with support for Zstandard compression.

Key characteristics:

- **Markdown-based:** Book content is written in CommonMark and GitHub Flavored Markdown (GFM).
- **Human-readable metadata:** Book metadata and content structure are defined in YAML 1.2.
- **Portable packaging:** A single `.mdb` file contains metadata, Markdown documents, and associated assets.
- **Flexible structure:** Supports nested catalogs, frontmatter, main content, and backmatter.
- **Open and extensible:** Designed for interoperability across applications and platforms.

For the complete format specification, see the [MDB specification](https://github.com/carmel/mdbook).

## Features

The library is being developed around the following capabilities:

- [ ] Read and inspect MDB archives.
- [ ] Parse YAML manifests.
- [ ] Validate manifests against the MDB 1.0 specification.
- [ ] Validate archive entries and package structure.
- [ ] Traverse hierarchical book catalogs.
- [ ] Read Markdown content and associated assets.
- [ ] Create and write MDB archives.
- [ ] Support ZIP Stored and Zstandard compression.
- [ ] Enforce archive and resource safety limits.

The implementation prioritizes specification compliance, predictable behavior, and safe handling of untrusted MDB files.

## Installation

```bash
go get github.com/carmel/mdbook-go
```

## Usage

The public API is under development. Usage examples and API documentation will be added as the implementation stabilizes.

The intended API will provide a straightforward way to open, inspect, validate, and create MDB books.

## MDB Package Structure

An MDB file is a ZIP archive with the `.mdb` extension.

A typical package looks like this:

```text
example.mdb
├── manifest.yaml
├── assets/
│   └── cover.jpg
├── frontmatter/
│   └── preface.md
├── chapters/
│   ├── chapter-01.md
│   └── chapter-02.md
└── backmatter/
    └── appendix.md
```

The `manifest.yaml` file defines book metadata and its content structure.

A simplified example:

```yaml
version: "1.0.0"
encoding: UTF-8
markdown: GFM

metadata:
  id: "example-book"
  title: Example Book
  author:
    - John Doe
  language: en
  summary: A sample MDB book.

frontmatter:
  - title: Preface
    file: frontmatter/preface.md

catalog:
  - title: Chapter 1
    file: chapters/chapter-01.md
  - title: Chapter 2
    file: chapters/chapter-02.md

backmatter:
  - title: Appendix
    file: backmatter/appendix.md
```

See the [MDB specification](https://github.com/carmel/mdbook) for the complete manifest definition and packaging requirements.

## Architecture

MDB Go follows a single-package public API design.

The root package exposes the main data structures and operations, while implementation-specific functionality is encapsulated in the `internal` directory.

This approach provides a simple API for consumers while keeping internal implementation details independent and maintainable.

### Project Structure

```text
mdbook-go/
├── go.mod
├── manifest.go
├── metadata.go
├── catalog.go
├── parser.go
├── validator.go
├── reader.go
├── writer.go
├── archive.go
├── compression.go
├── pack.go
├── unpack.go
├── epub.go
├── errors.go
├── options.go
├── internal/
│   ├── epub/
│   ├── yaml/
│   ├── zip/
│   ├── pathutil/
│   └── validate/
└── tests/
    ├── fixtures/
    ├── manifest_test.go
    ├── catalog_test.go
    ├── reader_test.go
    ├── writer_test.go
    ├── pack_test.go
    └── unpack_test.go
```

### Core Components

| File             | Responsibility                              |
| ---------------- | ------------------------------------------- |
| `manifest.go`    | Manifest data model and top-level structure |
| `metadata.go`    | Book metadata definitions                   |
| `catalog.go`     | Hierarchical catalog nodes and traversal    |
| `parser.go`      | Manifest parsing                            |
| `validator.go`   | Manifest and semantic validation            |
| `reader.go`      | High-level MDB reading API                  |
| `writer.go`      | High-level MDB writing API                  |
| `archive.go`     | Archive access and management               |
| `compression.go` | Compression method definitions and handling |
| `pack.go`        | Packaging book content into MDB archives    |
| `unpack.go`      | Extracting MDB archive contents             |
| `errors.go`      | Shared error definitions                    |
| `options.go`     | Reader, writer, and operation options       |

### Internal Packages

Internal packages provide implementation details that are not part of the public API.

| Package             | Responsibility                                 |
| ------------------- | ---------------------------------------------- |
| `internal/yaml`     | Restricted YAML 1.2 parsing and decoding       |
| `internal/zip`      | ZIP archive operations and low-level handling  |
| `internal/pathutil` | Package path normalization and security checks |
| `internal/validate` | Shared validation utilities                    |

### Tests

The `tests` directory contains integration tests, test fixtures, and end-to-end scenarios.

Tests cover manifest parsing, catalog traversal, archive reading and writing, packaging, and extraction.

The implementation may also use package-level unit tests alongside these integration tests.

## Design Principles

MDB Go follows these principles:

1. **Specification first** — The MDB specification is the source of truth. The implementation must not introduce incompatible format behavior.
2. **Safe by default** — Archive processing must protect against path traversal, ZIP bombs, oversized entries, and other malformed input.
3. **Simple API** — Expose a small, composable Go API rather than forcing applications into a specific workflow.
4. **Portable** — Avoid unnecessary platform-specific dependencies.
5. **Extensible** — Preserve compatible extension fields and allow future format evolution.
6. **Encapsulated implementation** — Keep low-level parsing, archive, path, and validation details inside internal packages.

## Development

Clone the repository:

```bash
git clone https://github.com/carmel/mdbook-go.git
cd mdbook-go
```

Download dependencies:

```bash
go mod download
```

Run tests:

```bash
go test ./...
```

Run static analysis:

```bash
go vet ./...
```

## CLI Tools

```sh
# View book information
mdb info example.mdb

# Validate book
mdb validate example.mdb

# Unpack
mdb unpack example.mdb

# Create book from directory
mdb pack ./book

# Unpack EPUB
mdb unpack_epub example.epub

# View chapter table of contents
mdb toc example.mdb
```

## Related Projects

- [MDB Specification](https://github.com/carmel/mdbook) — Format specification, schemas, and design documents.
- [MDB Go](https://github.com/carmel/mdbook-go) — Go implementation.

## Contributing

Contributions, bug reports, and suggestions are welcome.

Please refer to the [MDB specification](https://github.com/carmel/mdbook) before proposing changes that affect format compatibility.

See [CONTRIBUTING.md](CONTRIBUTING.md) for details.

## License

Licensed under the Apache License, Version 2.0. See [LICENSE](LICENSE).
