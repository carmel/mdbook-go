# Contributing to MDB Go

Thank you for your interest in contributing to MDB Go!

MDB Go is the Go implementation of the [MDB (Markdown Book) format](https://github.com/carmel/mdbook). It provides libraries for reading, parsing, validating, and creating MDB books.

We welcome bug reports, feature requests, documentation improvements, tests, and code contributions.

This document explains how to contribute to the project.

## Table of Contents

- [Project Scope](#project-scope)
- [Before You Start](#before-you-start)
- [Development Environment](#development-environment)
- [Getting Started](#getting-started)
- [Project Structure](#project-structure)
- [Development Guidelines](#development-guidelines)
- [MDB Specification Compatibility](#mdb-specification-compatibility)
- [Testing](#testing)
- [Code Quality](#code-quality)
- [Commit Guidelines](#commit-guidelines)
- [Pull Request Process](#pull-request-process)
- [Reporting Issues](#reporting-issues)
- [Security Issues](#security-issues)
- [License](#license)

## Project Scope

MDB Go focuses on implementing the MDB format in Go.

The project's responsibilities include:

- Reading and writing MDB archives.
- Parsing and validating MDB manifests.
- Managing book metadata and content structures.
- Traversing hierarchical catalogs.
- Accessing Markdown documents and embedded assets.
- Supporting ZIP archive compression methods required by the MDB specification.
- Protecting applications against malformed or malicious MDB packages.

MDB Go is a library implementation, not an ebook reader, publishing platform, or command-line application.

Contributions should remain focused on the core format implementation and its public APIs.

## Before You Start

Before contributing, please:

1. Read the [MDB specification](https://github.com/carmel/mdbook).
2. Search existing [issues](https://github.com/carmel/mdbook-go/issues) and [pull requests](https://github.com/carmel/mdbook-go/pulls).
3. Open an issue before implementing a substantial feature or making significant API changes.

For small bug fixes, documentation updates, and test improvements, opening an issue first is not required.

## Development Environment

The project requires:

- Go 1.24 or later.
- Git.
- A compatible operating system supported by Go.

Check your Go installation:

```bash
go version
```

## Getting Started

### 1. Fork the repository

Fork the repository on GitHub:

https://github.com/carmel/mdbook-go

### 2. Clone your fork

```bash
git clone https://github.com/<your-username>/mdbook-go.git
cd mdbook-go
```

### 3. Add the upstream repository

```bash
git remote add upstream https://github.com/carmel/mdbook-go.git
```

### 4. Create a feature branch

Use a descriptive branch name:

```bash
git checkout -b feat/add-manifest-validation
```

Suggested branch prefixes:

| Prefix      | Purpose                      |
| ----------- | ---------------------------- |
| `feat/`     | New features                 |
| `fix/`      | Bug fixes                    |
| `docs/`     | Documentation                |
| `test/`     | Tests                        |
| `refactor/` | Code refactoring             |
| `perf/`     | Performance improvements     |
| `build/`    | Build and dependency changes |

### 5. Download dependencies

```bash
go mod download
```

### 6. Run the tests

```bash
go test ./...
```

## Project Structure

The project is organized by responsibility.

The structure may evolve as the implementation develops.

```text
mdbook-go/
├── archive/       # MDB archive reading and writing
├── manifest/      # Manifest models, parsing, and validation
├── book/          # Book structures and catalog traversal
├── internal/      # Internal implementation details
├── examples/      # Usage examples
├── testdata/      # Test fixtures
├── README.md
├── CONTRIBUTING.md
├── LICENSE
└── go.mod
```

Keep package responsibilities focused and avoid unnecessary dependencies between packages.

## Development Guidelines

### Go Style

Follow standard Go conventions.

- Format all Go source files with `gofmt`.
- Follow effective Go practices.
- Prefer simple, readable, and maintainable implementations.
- Use meaningful names for exported identifiers.
- Document exported types, functions, and constants.
- Return errors instead of silently ignoring failures.
- Wrap errors with contextual information where appropriate.
- Avoid unnecessary abstractions and dependencies.

### API Design

Public APIs are part of the library's long-term compatibility contract.

When designing or changing public APIs:

- Prefer small and composable interfaces.
- Avoid exposing internal implementation details.
- Use standard Go error handling conventions.
- Keep behavior predictable and documented.
- Avoid breaking changes unless they are necessary and explicitly discussed.
- Consider backward compatibility when introducing new functionality.

Do not expose archive-specific implementation details through unrelated packages.

### Error Handling

Errors should provide enough context for callers to understand what went wrong.

Prefer:

```go
return fmt.Errorf("parse manifest: %w", err)
```

Avoid:

```go
return errors.New("something went wrong")
```

Use sentinel errors or typed errors when callers need to distinguish failure categories programmatically.

### Dependencies

Keep external dependencies to a minimum.

Before introducing a new dependency:

1. Check whether the Go standard library already provides the required functionality.
2. Evaluate the dependency's maintenance status and license.
3. Consider its impact on cross-platform compatibility.
4. Explain why it is necessary in the pull request.

Avoid dependencies that duplicate existing project functionality.

## MDB Specification Compatibility

**The MDB specification is the source of truth.**

MDB Go must implement the published MDB specification rather than define its own interpretation of the format.

The format specification is maintained separately:

https://github.com/carmel/mdbook

### Compatibility Requirements

All contributions affecting MDB behavior must respect the following requirements:

- Manifest data must follow the published YAML 1.2 structure.
- Markdown content must follow the specified Markdown dialect.
- Archive structure and compression methods must comply with the specification.
- Catalog traversal must preserve the defined reading order.
- Optional fields must retain their specified semantics.
- Unknown extension fields must not unintentionally break compatible documents.
- Validation must distinguish structural errors from implementation-specific resource limits.

### Specification Changes

If a contribution requires changing the MDB format itself:

1. Open an issue in the MDB specification repository.
2. Discuss the proposed format change.
3. Update the specification and related schemas first.
4. Implement the corresponding Go changes after the format decision is established.

Do not introduce undocumented format extensions or incompatible behavior solely through implementation changes.

### Reading Order

The implementation must preserve the MDB content reading order:

1. Frontmatter.
2. Main catalog.
3. Backmatter.

Within each section, catalog nodes are traversed depth-first and from left to right. A node's own Markdown document is read before its child catalog entries.

Changes to traversal logic must include tests covering this behavior.

## Testing

Tests are required for new features and bug fixes.

### Unit Tests

Use Go's standard testing package.

```bash
go test ./...
```

Test files should use the `_test.go` suffix.

Prefer table-driven tests when testing multiple input variations.

Example:

```go
func TestValidateManifest(t *testing.T) {
    tests := []struct {
        name    string
        input   []byte
        wantErr bool
    }{
        {
            name:    "valid manifest",
            input:   validManifest,
            wantErr: false,
        },
        {
            name:    "missing catalog",
            input:   invalidManifest,
            wantErr: true,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            err := ValidateManifest(tt.input)

            if (err != nil) != tt.wantErr {
                t.Fatalf("ValidateManifest() error = %v, wantErr %v", err, tt.wantErr)
            }
        })
    }
}
```

The example illustrates the testing style. Adapt function names and arguments to the actual public API.

### Test Coverage

Tests should cover:

- Valid and invalid manifests.
- Missing required fields.
- Invalid metadata values.
- Nested catalog structures.
- Frontmatter and backmatter handling.
- Invalid and unsupported compression methods.
- Missing referenced files.
- Invalid package paths.
- Duplicate archive entries.
- Malformed ZIP archives.
- Resource limit enforcement.
- Cross-platform path handling.

### Archive Security Tests

Archive processing handles potentially untrusted input.

Security-related changes must include tests for relevant cases, such as:

- ZIP Slip and path traversal.
- Absolute paths and drive-prefixed paths.
- Duplicate archive entries.
- Symbolic links.
- Oversized files and decompression limits.
- Excessive compression ratios.
- Excessive catalog depth.
- Malformed archive metadata.

Never trust archive entry names, file sizes, or manifest paths without validation.

### Race Detection

Run:

```bash
go test -race ./...
```

### Coverage

Inspect test coverage with:

```bash
go test -cover ./...
```

### Cross-Platform Compatibility

Avoid platform-specific assumptions.

Where practical, test on:

- Linux
- macOS
- Windows

Pay particular attention to filesystem paths, archive handling, and file permissions.

## Code Quality

Before submitting a pull request, run the following checks:

```bash
# Format source files
gofmt -w .

# Run tests
go test ./...

# Run race detection
go test -race ./...

# Run static analysis
go vet ./...
```

All tests and static checks should pass before a contribution is submitted.

Do not include generated files, temporary files, local IDE settings, or unrelated changes.

## Commit Guidelines

Use clear and consistent commit messages.

We recommend the Conventional Commits format:

```text
<type>(<scope>): <description>
```

Examples:

```text
feat(manifest): add manifest parsing
fix(archive): prevent zip slip attacks
test(book): cover nested catalog traversal
docs(readme): improve usage examples
refactor(archive): simplify entry handling
perf(manifest): reduce validation allocations
```

Common types:

| Type       | Description                        |
| ---------- | ---------------------------------- |
| `feat`     | New feature                        |
| `fix`      | Bug fix                            |
| `docs`     | Documentation changes              |
| `test`     | Test changes                       |
| `refactor` | Code refactoring                   |
| `perf`     | Performance improvements           |
| `build`    | Build system or dependency changes |
| `ci`       | CI configuration changes           |
| `chore`    | Maintenance tasks                  |

Keep each commit focused on a logical change.

## Pull Request Process

Before opening a pull request:

1. Make sure your branch is up to date with the upstream `main` branch.
2. Run formatting, tests, and static analysis.
3. Add or update tests for your changes.
4. Update documentation if public behavior or APIs have changed.
5. Ensure your commits follow the project's commit guidelines.

### Pull Request Description

A good pull request should include:

- A concise summary of the changes.
- The motivation and relevant context.
- Related issue numbers, if applicable.
- Tests performed.
- Compatibility considerations, if applicable.
- Any breaking API changes.

### Review Process

Maintainers may request changes before merging.

A pull request may be rejected if it:

- Violates the MDB specification.
- Introduces undocumented format behavior.
- Adds unnecessary dependencies.
- Lacks appropriate tests.
- Introduces security or compatibility regressions.
- Expands the project's scope without prior discussion.

Please keep discussions constructive and focused on the technical merits of the changes.

## Reporting Issues

Use GitHub Issues:

https://github.com/carmel/mdbook-go/issues

When reporting a bug, include:

- Go version.
- Operating system and architecture.
- MDB Go version or commit.
- A minimal reproducible example.
- Expected behavior.
- Actual behavior.
- Relevant error messages or logs.

For invalid MDB files, provide a minimal sanitized test fixture whenever possible.

Do not upload confidential or sensitive documents.

## Security Issues

Please do not report security vulnerabilities through public GitHub issues.

For vulnerabilities involving archive extraction, path traversal, decompression, malformed manifests, or other security-sensitive behavior, contact the repository maintainers privately through the security contact mechanism configured for this repository.

Please include:

- A description of the vulnerability.
- Affected versions or commits.
- Steps to reproduce the issue.
- Potential impact.
- A suggested mitigation, if available.

Allow maintainers reasonable time to investigate and address the issue before public disclosure.

## License

By contributing to MDB Go, you agree that your contributions will be licensed under the same license as the project.

Please ensure that you have the right to submit the code and documentation you contribute.

---

Thank you for helping make MDB a reliable and accessible open ebook format.

**MDB Go — Read, validate, and write MDB books in Go.**
