# MDB 1.0 Specification

**Markdown Book Format**

- Version: 1.0
- Status: Design Specification
- Manifest: YAML 1.2
- Container: ZIP
- Compression: Zstandard
- Markdown: CommonMark + GFM
- Encoding: UTF-8

---

## 1. Overview

### 1.1 Purpose

MDB (Markdown Book) is an open ebook file format based on Markdown.

Its design goals are:

- Use Markdown as the primary content format to keep content readable and editable.
- Use YAML to describe book metadata and content organization.
- Use ZIP as the file container, with support for Zstandard compression.
- Support hierarchical organization of chapters, sections, front matter, and back matter.
- Support images and other supplementary resources.
- Facilitate processing by cross-platform readers, editors, conversion tools, and automated applications.
- Be suitable for both human readers and AI systems to understand and process.

MDB is not tied to any specific reader, operating system, or commercial platform.

### 1.2 Design Principles

1. **Human-readable:** Both the manifest and the main content use human-readable text formats.
2. **Markdown-first:** Content is written in Markdown rather than proprietary document structures.
3. **Portable:** Uses the standard ZIP container format.
4. **Extensible:** Allows future metadata to be carried through extension fields.
5. **Simple:** Minimizes unnecessary format definitions.
6. **Safe:** Readers MUST perform security checks on paths, decompression, and content.
7. **Interoperable:** Different implementations MUST follow the same parsing and reading order.

### 1.3 File Extension

The standard file extension is:

`.mdb`

Recommended MIME type:

`application/vnd.markdown-book+zip`

### 1.4 Versioning

The manifest MUST contain the following field:

`version`

The version MUST follow the Semantic Versioning format.

MDB 1.0 uses semantic version strings, for example:

`1.0.0`

Compatibility rules for MDB 1.x:

- **Patch version:** Fixes specification descriptions or non-breaking issues.
- **Minor version:** Allows the addition of optional fields, optional files, and optional capabilities.
- **Major version:** Allows incompatible structural or semantic changes.

MDB 1.x may be extended as long as backward compatibility is maintained.

Incompatible structural or semantic changes MUST increment the major version number.

---

## 2. Container Format

### 2.1 ZIP Container

MDB uses ZIP as its container format.

A ZIP archive contains:

- `manifest.yaml`
- Markdown content files
- Images and other resource files
- An optional integrity verification file

### 2.2 Compression Methods

MDB 1.0 defines the following ZIP compression methods:

| Method ID | Name      | Requirement  |
| --------- | --------- | ------------ |
| 0         | Stored    | MUST support |
| 93        | Zstandard | MUST support |

Zstandard MUST use ZIP Compression Method 93.

The legacy Zstandard ZIP Method 20 MUST NOT be used.

MDB readers MUST be able to read both Stored and Zstandard entries.

MDB packaging tools SHOULD use Zstandard by default to compress text content and resources that are suitable for compression.

Already-compressed resources, such as images, audio, and video files, MAY use Stored to avoid redundant compression.

### 2.3 Suggested Directory Structure

```text
book.mdb
├── manifest.yaml
├── frontmatter/
│   ├── reader-note.md
│   └── guide.md
├── chapters/
│   ├── 0001.md
│   ├── 0002.md
│   └── 0003.md
├── backmatter/
│   ├── afterword.md
│   └── appendix.md
├── assets/
│   ├── cover.jpg
│   └── images/
│       └── figure-01.png
└── checksums.sha256
```

The directory structure above is recommended, not mandatory.

All file paths referenced in the manifest are relative to the root directory of the MDB package.

Files MAY be placed in any valid relative path within the package. However, organizing directories by content type is recommended.

### 2.4 Required Entries

An MDB 1.0 package MUST contain at least:

- `manifest.yaml`
- All content files referenced by the manifest

The cover, other resources, and checksum file are optional.

### 2.5 Entry Names

ZIP entry names:

- MUST use `/` as the path separator.
- MUST be relative paths within the package.
- MUST NOT be absolute paths.
- MUST NOT contain `..` path traversal components.
- MUST NOT contain empty path segments or invalid paths.
- SHOULD use UTF-8 filenames.
- SHOULD NOT depend on operating-system-specific path separators.

---

## 3. Manifest

### 3.1 Manifest File

The manifest filename is fixed as:

`manifest.yaml`

YAML 1.2 is the only standard manifest format for MDB 1.0.

Implementations are not required to support JSON manifests or any other manifest format.

### 3.2 Manifest Structure

The top-level manifest structure is:

```yaml
version: "1.0.0"

encoding: UTF-8
markdown: GFM

metadata:
  id: "2041"
  title: Example Book
  author:
    - Example Author
  language: en
  category: Literature
  tags:
    - essay
    - collection
  cover: assets/cover.jpg
  summary: |
    A brief introduction to this book.

frontmatter:
  - title: A Note to Readers
    file: frontmatter/reader-note.md

  - title: How to Use This Book
    file: frontmatter/guide.md

catalog:
  - title: Part One
    catalog:
      - title: Chapter One
        file: chapters/0001.md

      - title: Chapter Two
        file: chapters/0002.md

  - title: Part Two
    catalog:
      - title: Chapter Three
        file: chapters/0003.md

backmatter:
  - title: Afterword
    file: backmatter/afterword.md

  - title: Appendix
    catalog:
      - title: Appendix One
        file: backmatter/appendix.md
```

### 3.3 Top-level Fields

| Field       | Type   | Required | Description                                       |
| ----------- | ------ | -------- | ------------------------------------------------- |
| version     | string | YES      | MDB format version                                |
| encoding    | string | YES      | Text encoding of content files                    |
| markdown    | string | YES      | Markdown dialect                                  |
| metadata    | object | YES      | Book metadata                                     |
| frontmatter | array  | NO       | Content preceding the main content (front matter) |
| catalog     | array  | YES      | Main content catalog                              |
| backmatter  | array  | NO       | Content following the main content (back matter)  |
| extensions  | object | NO       | Extension metadata                                |

### 3.4 Version

`version` specifies the MDB file format version.

MDB 1.0 MUST use a valid semantic version string.

For example:

```yaml
version: "1.0.0"
```

### 3.5 Encoding

`encoding` specifies the character encoding used by Markdown content files.

MDB 1.0 supports only:

```yaml
encoding: UTF-8
```

All Markdown content files MUST use UTF-8 encoding.

### 3.6 Markdown

`markdown` specifies the Markdown dialect used by the content.

The standard value for MDB 1.0 is:

```yaml
markdown: GFM
```

This represents GitHub Flavored Markdown, which is based on CommonMark.

Readers SHOULD support at least the commonly used syntax of CommonMark and GFM.

---

## 4. Book Metadata

### 4.1 Structure

`metadata` describes the metadata of the book itself.

Example:

```yaml
metadata:
  id: "2041"
  title: Example Book
  author:
    - Author One
    - Author Two
  translator:
    - Translator One
  editor:
    - Editor One
  publisher: Example Publisher
  language: en
  category: Literature
  tags:
    - essay
    - collection
  cover: assets/cover.jpg
  summary: |
    A brief introduction to this book.
  published_at: "2026-01-01"
  updated_at: "2026-06-01"
  license: CC-BY-4.0
  rights: Copyright information.
```

### 4.2 Fields

| Field        | Type         | Required    | Description                  |
| ------------ | ------------ | ----------- | ---------------------------- |
| id           | string       | RECOMMENDED | Unique book identifier       |
| title        | string       | YES         | Book title                   |
| author       | string array | NO          | Authors                      |
| translator   | string array | NO          | Translators                  |
| editor       | string array | NO          | Editors                      |
| publisher    | string       | NO          | Publishing organization      |
| language     | string       | NO          | Primary language of the book |
| category     | string       | NO          | Book category                |
| tags         | string array | NO          | Tags                         |
| cover        | string       | NO          | Cover image path             |
| summary      | string       | YES         | Book description             |
| published_at | string       | NO          | Publication date             |
| updated_at   | string       | NO          | Last update date             |
| license      | string       | NO          | License                      |
| rights       | string       | NO          | Copyright notice             |

### 4.3 ID

`id` identifies a book.

Using a stable and unique identifier is recommended, but UUIDs are not mandatory.

The identifier MAY be any of the following:

- ISBN
- Library catalog number
- Publication number
- Internal project identifier
- Custom string

### 4.4 Title

`title` is the book title and MUST be a non-empty string.

### 4.5 Summary

`summary` is the book description and MUST be a non-empty string.

The description MUST be written directly in `manifest.yaml` rather than referenced through an external file.

This field contains plain text. Markdown syntax is not required.

### 4.6 Category and Tags

`category` is a single string representing the primary category to which the book belongs.

`tags` is an array of strings used to describe multiple topics or attributes of the book.

For example:

```yaml
category: Literature
tags:
  - essay
  - philosophy
  - history
```

### 4.7 Cover

`cover` is the relative path of the cover image within the MDB package.

For example:

```yaml
cover: assets/cover.jpg
```

The cover image is not required to be located in the `assets/` directory.

Readers SHOULD identify images based on their actual file formats rather than relying solely on file extensions.

---

## 5. Content Organization

MDB 1.0 divides a book's content into three sections:

1. Front Matter
2. Main Content
3. Back Matter

The corresponding manifest fields are:

- `frontmatter`
- `catalog`
- `backmatter`

All three sections use the same catalog node structure.

### 5.1 Front Matter

`frontmatter` contains content that appears before the main body of the book.

Common examples include:

- A note to readers
- Instructions on how to use the book
- Foreword
- Preface
- Publication notes
- Editor's note
- Translator's preface

Example:

```yaml
frontmatter:
  - title: A Note to Readers
    file: frontmatter/reader-note.md

  - title: How to Use This Book
    file: frontmatter/guide.md

  - title: Preface
    file: frontmatter/preface.md
```

`frontmatter` is an optional field.

If it is absent, it MUST be treated as an empty array.

### 5.2 Main Content Catalog

`catalog` describes the main body of the book.

This field is required and MUST be a non-empty array.

Example:

```yaml
catalog:
  - title: Part One
    catalog:
      - title: Chapter One
        file: chapters/0001.md

      - title: Chapter Two
        file: chapters/0002.md

  - title: Part Two
    catalog:
      - title: Chapter Three
        file: chapters/0003.md
```

### 5.3 Back Matter

`backmatter` contains supplementary content that follows the main body of the book.

Common examples include:

- Afterword
- Appendices
- Notes
- References
- Index
- Glossary
- Author biography

Example:

```yaml
backmatter:
  - title: Afterword
    file: backmatter/afterword.md

  - title: Appendices
    catalog:
      - title: Appendix One
        file: backmatter/appendix-01.md
```

`backmatter` is an optional field.

If it is absent, it MUST be treated as an empty array.

---

## 6. Catalog Node

### 6.1 Unified Node Structure

Nodes in Front Matter, Main Content, and Back Matter all use the same structure:

```yaml
- title: Chapter One
  summary: A brief description.
  file: chapters/0001.md
  catalog:
    - title: Section One
      file: chapters/0001-01.md
```

Field definitions:

| Field   | Type   | Required    | Description                       |
| ------- | ------ | ----------- | --------------------------------- |
| title   | string | YES         | Node title                        |
| summary | string | NO          | Node description                  |
| file    | string | CONDITIONAL | Path to the Markdown content file |
| catalog | array  | CONDITIONAL | List of child nodes               |

### 6.2 Node Requirements

Every node MUST satisfy the following requirements:

1. `title` MUST be present and MUST be a non-empty string.
2. `summary` is optional and, if present, MUST be a string.
3. `file` is optional and, if present, MUST be a valid relative path within the package.
4. `catalog` is optional and, if present, MUST be a non-empty array.
5. At least one of `file` or `catalog` MUST be present.
6. `file` and `catalog` MAY both be present.

Valid example:

```yaml
- title: Chapter One
  file: chapters/0001.md
```

```yaml
- title: Part One
  catalog:
    - title: Chapter One
      file: chapters/0001.md
```

```yaml
- title: Chapter One
  file: chapters/0001.md
  catalog:
    - title: Section One
      file: chapters/0001-01.md
```

Invalid example:

```yaml
- title: Empty Node
```

This node is invalid because it contains neither `file` nor `catalog`.

### 6.3 Recursive Structure

`catalog` is a recursive structure.

A node MAY contain child nodes at any nesting level.

MDB 1.0 does not define a fixed maximum nesting depth at the format level.

Readers and processing tools MAY impose reasonable security limits to prevent malicious or excessively deep manifests from exhausting system resources.

### 6.4 Traversal Order

The content traversal order is fixed:

1. Front Matter
2. Main Content Catalog
3. Back Matter

Within each section:

- Traverse nodes in their original array order.
- Use depth-first traversal.
- Process nodes from left to right.
- If a node contains both `file` and `catalog`, process its own `file` first, followed by its child nodes.

This allows readers to determine the reading order of the entire book through a single standard traversal.

### 6.5 Empty Catalog

The root-level `catalog` MUST be present and non-empty.

A node-level `catalog`, if present, MUST also be non-empty.

The optional `frontmatter` and `backmatter` fields MUST be treated as empty arrays when absent.

---

## 7. Markdown Content

### 7.1 Content Files

Main content is stored in separate Markdown files.

For example:

```text
chapters/0001.md
chapters/0002.md
frontmatter/preface.md
backmatter/afterword.md
```

Each content file corresponds to the `file` field of a Catalog Node.

### 7.2 Markdown Syntax

MDB 1.0 uses GFM.

Readers are RECOMMENDED to support the following syntax:

- Headings
- Paragraphs
- Emphasis
- Strong emphasis
- Blockquotes
- Ordered lists
- Unordered lists
- Task lists
- Tables
- Fenced code blocks
- Inline code
- Links
- Images
- Horizontal rules
- Strikethrough
- Autolinks

### 7.3 Relative Resource References

Image and other resource references in Markdown MUST use paths relative to the directory containing the current Markdown file.

For example:

```markdown
![Figure](../assets/images/figure-01.png)
```

Resource paths MUST refer to valid files within the MDB package.

Readers MUST resolve relative paths correctly and MUST NOT allow path traversal to access files outside the package.

### 7.4 HTML

MDB allows HTML to be embedded in Markdown. However, readers MUST process HTML according to their own security policies.

Untrusted HTML MUST NOT be executed directly as trusted content.

Readers SHOULD block dangerous scripts, event handlers, unsafe URL schemes, and other potentially harmful content.

---

## 8. Assets

MDB MAY contain resource files in addition to the main content.

Common resources include:

- Images
- SVG files
- Fonts
- Audio
- Video
- Other attachments

Resource files are referenced by the manifest or Markdown content.

MDB 1.0 does not require resources to be stored in the `assets/` directory.

The following structure is recommended:

```text
assets/
├── cover.jpg
├── images/
└── fonts/
```

Readers SHOULD restrict all resource access to safe paths within the MDB package.

---

## 9. Extensions

### 9.1 Extension Field

The manifest MAY contain an optional `extensions` object.

For example:

```yaml
extensions:
  com.example.reader:
    layout: paged
    theme: sepia
```

### 9.2 Rules

- Extension fields MUST NOT override the semantics of standard fields.
- Extension fields MUST use valid YAML data types.
- Readers that do not recognize an extension MAY ignore it.
- Extensions SHOULD NOT affect the standard content traversal order.
- Reverse-domain notation or another stable namespace is RECOMMENDED to avoid naming conflicts.

---

## 10. Integrity

### 10.1 Optional Checksums

An MDB package MAY contain:

`checksums.sha256`

Example:

```text
<sha256>  manifest.yaml
<sha256>  chapters/0001.md
<sha256>  assets/cover.jpg
```

This file is used to verify the integrity of files within the package.

### 10.2 Rules

- The checksum file is optional.
- SHA-256 is the recommended checksum algorithm.
- The checksum file does not need to contain a checksum of itself.
- If checksum verification fails, readers SHOULD report a content integrity error.
- Checksums do not constitute a digital signature and cannot prove that a file comes from a trusted source.

MDB 1.0 does not define a digital signature mechanism.

---

## 11. YAML Requirements

### 11.1 YAML Version

The manifest MUST use YAML 1.2.

### 11.2 Supported Subset

To improve compatibility across implementations written in different programming languages, MDB 1.0 uses a restricted YAML subset.

The following are allowed:

- Mapping
- Sequence
- String
- Integer
- Float
- Boolean
- Null
- Comments
- Multiline strings

### 11.3 Forbidden Features

The following are not allowed:

- Duplicate keys
- Non-string mapping keys
- Custom tags
- Anchors
- Aliases
- Multiple YAML documents
- Language-specific object types
- Special data types that are not JSON-compatible

### 11.4 Parsing Requirements

A parser MUST:

1. Parse YAML 1.2.
2. Detect duplicate keys.
3. Verify that the root node is a Mapping.
4. Convert the parsed data into a JSON-compatible data model.
5. Perform structural validation.
6. Perform semantic validation.

A successfully parsed YAML document MUST NOT be considered a valid manifest solely because parsing succeeded.

---

## 12. Validation

### 12.1 Manifest Validation

The following MUST be checked:

- Whether `version` is present and valid.
- Whether `encoding` is UTF-8.
- Whether `markdown` is GFM.
- Whether `metadata` is present.
- Whether `metadata.title` is a non-empty string.
- Whether `metadata.summary` is a non-empty string.
- Whether `catalog` is present and non-empty.
- Whether `frontmatter` and `backmatter`, if present, are valid arrays.
- Whether all Catalog Nodes comply with the unified node requirements.
- Whether all file paths are valid.
- Whether all standard fields have the correct data types.

### 12.2 File Validation

The following MUST be checked:

- Whether all files referenced by the manifest exist.
- Whether content files contain valid UTF-8.
- Whether files are valid ZIP entries.
- Whether duplicate paths exist.
- Whether invalid path traversal is present.
- Whether decompressed files exceed security limits.

### 12.3 Semantic Validation

The following MUST be checked:

- At least one of `file` or `catalog` is present in every node.
- Node-level `catalog` arrays are non-empty.
- The root-level `catalog` is non-empty.
- Each `file` points to a valid file within the package.
- The cover path points to a valid resource.
- The manifest does not reference resources outside the package.

---

## 13. Security

MDB readers MUST treat MDB files as untrusted input.

### 13.1 ZIP Slip

Readers MUST prevent ZIP Slip and path traversal attacks.

The destination path of every extracted entry MUST remain within the MDB working directory.

### 13.2 Duplicate Entries

Readers MUST detect duplicate entry names in ZIP archives.

Duplicate entries MUST NOT be silently overwritten based on the default behavior of a ZIP library.

### 13.3 Symbolic Links

Access to files outside the package through ZIP symbolic links is not allowed by default.

Implementations SHOULD reject unsafe symbolic link entries.

### 13.4 ZIP Bomb

Readers MUST impose security limits, including:

- Maximum number of ZIP entries
- Maximum decompressed size per file
- Maximum total decompressed size
- Maximum compression ratio
- Maximum manifest size
- Maximum image pixel count
- Maximum directory nesting depth

Specific limits are determined by each implementation based on its runtime environment.

### 13.5 Resource Limits

Readers SHOULD support configurable security limits.

Implementations MUST NOT rely solely on the sizes declared in archive metadata and MUST account for the actual amount of data produced during decompression.

### 13.6 HTML and URLs

Readers MUST filter dangerous HTML and unsafe URL schemes.

---

## 14. Compatibility

### 14.1 Reader Requirements

An MDB 1.0-compliant reader MUST:

- Recognize `.mdb` files.
- Read the ZIP container.
- Support Stored.
- Support Zstandard Method 93.
- Parse YAML 1.2 manifests.
- Support the restricted YAML subset.
- Parse GFM Markdown.
- Support recursive Catalog Nodes.
- Read Front Matter, Main Content, and Back Matter in the specified order.
- Support references to resources within the package.
- Perform basic security checks.

### 14.2 Writer Requirements

An MDB 1.0-compliant writer MUST:

- Generate valid ZIP archives.
- Generate `manifest.yaml`.
- Use valid YAML 1.2.
- Generate valid Catalog Nodes.
- Ensure that all files referenced by the manifest exist.
- Encode content files using UTF-8.
- Avoid generating entries containing path traversal.

Writers are RECOMMENDED to use Zstandard Method 93 by default.

### 14.3 Unknown Fields

For unknown fields outside the standard fields:

- Implementations MUST NOT silently change the semantics of standard fields.
- Implementations MAY preserve or ignore unknown fields in extension-compatible mode.
- Strict validation mode MAY report unknown fields.

---

## 15. Minimal Valid Manifest

The following is a minimal valid manifest:

```yaml
version: "1.0.0"

encoding: UTF-8
markdown: GFM

metadata:
  title: Example Book
  summary: A simple example book.

catalog:
  - title: Chapter One
    file: chapters/0001.md
```

The corresponding package structure is:

```text
example.mdb
├── manifest.yaml
└── chapters/
    └── 0001.md
```

---

## 16. Reading Order Example

Example:

```yaml
frontmatter:
  - title: Reader Note
    file: frontmatter/reader-note.md

catalog:
  - title: Part One
    file: chapters/part-one-intro.md
    catalog:
      - title: Chapter One
        file: chapters/0001.md
      - title: Chapter Two
        file: chapters/0002.md

backmatter:
  - title: Afterword
    file: backmatter/afterword.md
```

The standard reading order is:

1. Reader Note
2. Part One
3. Chapter One
4. Chapter Two
5. Afterword

Note: Part One has its own content file. Therefore, its content MUST be read before its child nodes.

---

## 17. Out of Scope

MDB 1.0 does not define:

- DRM
- Content encryption
- Digital rights authorization
- Online distribution protocols
- Reader UI
- Reading progress synchronization
- User annotations and bookmarks
- Font typesetting standards
- Fixed-page layouts
- Audio and video playback protocols
- Digital signatures

These capabilities MAY be considered in future versions or extension specifications.

---

## 18. Final Decisions

| Item              | Decision                         |
| ----------------- | -------------------------------- |
| File Extension    | `.mdb`                           |
| Container         | ZIP                              |
| Compression       | Zstandard                        |
| Zstandard Method  | 93                               |
| Stored            | MUST support                     |
| Manifest          | `manifest.yaml`                  |
| Manifest Format   | YAML 1.2                         |
| Markdown          | CommonMark + GFM                 |
| Encoding          | UTF-8                            |
| Main Content      | `catalog`                        |
| Front Matter      | `frontmatter`                    |
| Back Matter       | `backmatter`                     |
| Catalog Structure | Recursive Tree                   |
| Node Structure    | Unified CatalogNode              |
| Chapter Count     | Not defined; derive by traversal |
| Encryption        | Not supported                    |
| DRM               | Not supported                    |
| Checksums         | Optional SHA-256                 |

**The core principle of MDB 1.0: Store content in Markdown, describe book structure in YAML, and provide a portable ebook container using ZIP + Zstandard.**
