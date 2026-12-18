# MDB Go Core API Design

**Module:** `github.com/carmel/mdbook-go`

**Version:** 1.0

---

## 1. Overview

### 1.1 Purpose

MDB Go Core 是 MDB 电子书格式的 Go 语言核心实现。

负责：

- Manifest 解析和序列化
- Manifest 结构及语义校验
- Catalog 树遍历
- MDB 文件读取
- MDB 文件写入
- ZIP 条目管理
- Zstandard Method 93 支持
- MDB 打包和解包
- 安全校验

核心库不负责：

- Markdown 渲染
- 阅读器 UI
- HTML 页面渲染
- 阅读进度管理
- 用户批注
- DRM 和加密

### 1.2 Module

```go
module github.com/carmel/mdbook-go
```

建议使用 Go 标准库优先的设计方式。

---

## 2. Project Structure

建议目录结构：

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
├── errors.go
├── options.go
├── internal/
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

---

## 3. Dependencies

建议依赖：

| Package                  | Purpose                                 |
| ------------------------ | --------------------------------------- |
| `gopkg.in/yaml.v3`       | YAML parsing                            |
| Zstandard implementation | ZIP Method 93 compression/decompression |
| Go standard library      | ZIP、文件系统、IO、哈希等               |

Zstandard 实现应通过明确的压缩接口封装。

不能假定标准库 `archive/zip` 原生支持 ZIP Method 93。

实现必须验证所选 ZIP 库或扩展层能够正确读取和写入 Method 93。

---

## 4. Data Model

### 4.1 Manifest

```go
package mdb

type Manifest struct {
    Version     string        `yaml:"version"`
    Encoding    string        `yaml:"encoding"`
    Markdown    string        `yaml:"markdown"`
    Metadata    Metadata      `yaml:"metadata"`
    Frontmatter []CatalogNode `yaml:"frontmatter,omitempty"`
    Catalog     []CatalogNode `yaml:"catalog"`
    Backmatter  []CatalogNode `yaml:"backmatter,omitempty"`
    Extensions  map[string]any `yaml:"extensions,omitempty"`
}
```

### 4.2 Metadata

```go
type Metadata struct {
    ID          string   `yaml:"id,omitempty"`
    Title       string   `yaml:"title"`
    Author      []string `yaml:"author,omitempty"`
    Translator  []string `yaml:"translator,omitempty"`
    Editor      []string `yaml:"editor,omitempty"`
    Publisher   string   `yaml:"publisher,omitempty"`
    Language    string   `yaml:"language,omitempty"`
    Category    string   `yaml:"category,omitempty"`
    Tags        []string `yaml:"tags,omitempty"`
    Cover       string   `yaml:"cover,omitempty"`
    Summary     string   `yaml:"summary"`
    PublishedAt string   `yaml:"published_at,omitempty"`
    UpdatedAt   string   `yaml:"updated_at,omitempty"`
    License     string   `yaml:"license,omitempty"`
    Rights      string   `yaml:"rights,omitempty"`
}
```

### 4.3 CatalogNode

```go
type CatalogNode struct {
    Title   string        `yaml:"title"`
    Summary string        `yaml:"summary,omitempty"`
    File    string        `yaml:"file,omitempty"`
    Catalog []CatalogNode `yaml:"catalog,omitempty"`
}
```

`CatalogNode` 同时用于：

- Front Matter
- Main Content
- Back Matter

不定义独立的 FrontmatterNode 或 BackmatterNode。

### 4.4 Data Model Notes

- `CatalogNode.File` 为空表示该节点没有自身正文。
- `CatalogNode.Catalog` 为空表示该节点没有子节点。
- 每个节点必须至少拥有 File 或 Catalog。
- File 和 Catalog 可以同时存在。
- 根级 Catalog 必须非空。
- Frontmatter 和 Backmatter 可以为空。

Go 结构体中的 `nil` 和空切片在序列化时应统一处理，确保输出符合规范。

---

## 5. Manifest API

### 5.1 ParseManifest

```go
func ParseManifest(data []byte) (*Manifest, error)
```

功能：

1. 解析 YAML 1.2。
2. 检测重复键。
3. 检查根节点为 Mapping。
4. 限制 YAML 使用受支持的数据类型。
5. 转换为 Manifest。
6. 执行结构和语义校验。

### 5.2 MarshalManifest

```go
func MarshalManifest(manifest *Manifest) ([]byte, error)
```

功能：

- 将 Manifest 序列化为 YAML。
- 使用合法 YAML 1.2 语法。
- 不输出自定义 Tag、Anchor 或 Alias。
- 不输出不符合 MDB 1.0 的数据结构。

### 5.3 ValidateManifest

```go
func ValidateManifest(manifest *Manifest) error
```

校验内容：

- Version 非空且符合版本格式。
- Encoding 必须为 UTF-8。
- Markdown 必须为 GFM。
- Metadata.Title 非空。
- Metadata.Summary 非空。
- Catalog 必须非空。
- Frontmatter、Backmatter 的节点结构合法。
- 所有节点 Title 非空。
- Summary 如果存在，必须是字符串。
- File 路径合法。
- 节点必须至少包含 File 或 Catalog。
- 节点 Catalog 如果存在，必须非空。

### 5.4 Strict Validation

建议提供严格校验选项：

```go
type ValidationOptions struct {
    StrictUnknownFields bool
    MaxCatalogDepth      int
    MaxCatalogNodes      int
}
```

严格模式可以拒绝未知标准字段。

扩展字段应通过 `extensions` 承载。

---

## 6. Catalog Traversal

### 6.1 Visitor

```go
type CatalogVisitor func(
    node *CatalogNode,
    depth int,
) error
```

### 6.2 WalkCatalog

```go
func WalkCatalog(
    nodes []CatalogNode,
    visitor CatalogVisitor,
) error
```

只遍历传入的节点集合。

遍历规则：

1. 按数组顺序处理。
2. 先访问当前节点。
3. 再递归遍历子节点。
4. 深度优先、从左到右。

该函数只负责节点遍历，不自动读取文件内容。

### 6.3 WalkContent

```go
type ContentVisitor func(
    node *CatalogNode,
    content []byte,
    depth int,
) error

func WalkContent(
    fs fs.FS,
    nodes []CatalogNode,
    visitor ContentVisitor,
) error
```

功能：

- 遍历指定节点集合。
- 当节点存在 File 时读取文件。
- 先处理节点自身正文。
- 再递归处理子节点。
- 节点没有 File 时只遍历子节点。

### 6.4 WalkBookContent

```go
func WalkBookContent(
    fs fs.FS,
    manifest *Manifest,
    visitor ContentVisitor,
) error
```

该函数按照整本书的标准顺序遍历正文：

1. `manifest.Frontmatter`
2. `manifest.Catalog`
3. `manifest.Backmatter`

区域内部继续遵循深度优先、从左到右的规则。

### 6.5 Traversal Context

如果调用方需要区分内容所属区域，可以增加区域标识：

```go
type ContentSection string

const (
    SectionFrontmatter ContentSection = "frontmatter"
    SectionCatalog     ContentSection = "catalog"
    SectionBackmatter  ContentSection = "backmatter"
)

type BookContentVisitor func(
    section ContentSection,
    node *CatalogNode,
    content []byte,
    depth int,
) error
```

```go
func WalkBookContentWithSection(
    fs fs.FS,
    manifest *Manifest,
    visitor BookContentVisitor,
) error
```

建议将 `WalkBookContentWithSection` 作为需要完整阅读上下文时使用的 API。

---

## 7. Reader API

### 7.1 Reader

```go
type Reader struct {
    archive ArchiveReader
    manifest *Manifest
}
```

### 7.2 Open

```go
func Open(
    path string,
    opts ...OpenOption,
) (*Book, error)
```

### 7.3 OpenReader

```go
func OpenReader(
    r io.ReaderAt,
    size int64,
    opts ...OpenOption,
) (*Book, error)
```

支持从文件、内存或其他 `ReaderAt` 数据源读取 MDB。

### 7.4 Book

```go
type Book struct {
    Manifest *Manifest
    fs       fs.FS
    closer   io.Closer
}
```

### 7.5 Book Methods

```go
func (b *Book) ReadFile(name string) ([]byte, error)

func (b *Book) OpenFile(name string) (fs.File, error)

func (b *Book) WalkCatalog(
    visitor CatalogVisitor,
) error

func (b *Book) WalkContent(
    visitor ContentVisitor,
) error

func (b *Book) WalkBookContent(
    visitor ContentVisitor,
) error

func (b *Book) Close() error
```

`WalkCatalog` 只遍历正文 Catalog。

`WalkBookContent` 按 Front Matter、正文、Back Matter 的顺序遍历整本书。

### 7.6 fs.FS

Book 内部建议通过 `fs.FS` 暴露包内文件。

这样可以方便地与 Go 标准库的文件处理 API 集成。

---

## 8. Writer API

### 8.1 Writer

```go
type Writer struct {
    manifest *Manifest
    files    map[string][]byte
}
```

### 8.2 NewWriter

```go
func NewWriter(manifest *Manifest) (*Writer, error)
```

创建 Writer 时应校验 Manifest 的基本结构。

### 8.3 AddFile

```go
func (w *Writer) AddFile(
    name string,
    content []byte,
) error
```

要求：

- 路径必须合法。
- 不允许绝对路径。
- 不允许路径穿越。
- 不允许覆盖已有条目。
- 不允许覆盖 `manifest.yaml`。
- 文件必须符合对应内容要求。

### 8.4 WriteTo

```go
func (w *Writer) WriteTo(
    dst io.Writer,
    opts ...WriteOption,
) error
```

功能：

- 序列化 Manifest。
- 写入 ZIP。
- 根据配置使用 Stored 或 Zstandard。
- 保证 ZIP 条目合法。
- 确保 Manifest 引用的文件存在。

---

## 9. Compression

### 9.1 CompressionMethod

```go
type CompressionMethod uint16

const (
    CompressionStored  CompressionMethod = 0
    CompressionZstd    CompressionMethod = 93
)
```

### 9.2 Requirements

- Reader 必须支持 Stored。
- Reader 必须支持 Zstandard Method 93。
- Writer 默认推荐 Zstandard。
- 已压缩资源可以使用 Stored。

### 9.3 ZIP Method 93

ZIP Method 93 必须按照 Zstandard ZIP 规范处理。

不能使用旧 Method 20。

必须通过实际 ZIP 文件测试验证压缩和解压功能，不能仅验证独立 Zstandard 编解码功能。

### 9.4 Compression Options

```go
type CompressionOptions struct {
    Method CompressionMethod
    Level  int
}
```

---

## 10. Pack and Unpack

### 10.1 Pack

```go
func Pack(
    source fs.FS,
    destination string,
    opts ...PackOption,
) error
```

功能：

- 从目录或 `fs.FS` 读取文件。
- 解析并验证 Manifest。
- 检查所有引用文件。
- 生成 ZIP 容器。
- 根据配置执行压缩。
- 可选生成 SHA-256 校验文件。

### 10.2 Unpack

```go
func Unpack(
    source string,
    destination string,
    opts ...UnpackOption,
) error
```

功能：

- 读取 MDB。
- 验证 ZIP 条目。
- 解析 Manifest。
- 校验 Manifest 引用。
- 安全解压到指定目录。
- 可选验证 SHA-256。

### 10.3 Pack Validation

打包前必须检查：

- Manifest 是否有效。
- Catalog 节点是否合法。
- Front Matter 和 Back Matter 是否有效。
- 所有引用的 Markdown 文件是否存在。
- 封面和资源文件是否存在。
- 是否有重复路径。
- 是否存在非法文件路径。

### 10.4 Unpack Safety

解包必须防止：

- ZIP Slip
- Path Traversal
- Duplicate Entries
- Symbolic Link Escape
- ZIP Bomb
- 超大文件
- 超大解压总量

---

## 11. Options

### 11.1 Open Options

```go
type OpenOptions struct {
    MaxEntries          int
    MaxFileSize         int64
    MaxTotalSize        int64
    MaxManifestSize     int64
    MaxCompressionRatio float64
    MaxCatalogDepth     int
    MaxCatalogNodes     int
}
```

### 11.2 Functional Options

```go
type OpenOption func(*OpenOptions)

type WriteOption func(*WriteOptions)

type PackOption func(*PackOptions)

type UnpackOption func(*UnpackOptions)
```

示例：

```go
book, err := mdb.Open(
    "example.mdb",
    mdb.WithMaxEntries(10000),
    mdb.WithMaxTotalSize(512<<20),
)
```

具体默认值由实现定义，并应提供合理的安全默认值。

---

## 12. Errors

建议定义稳定错误类型：

```go
var (
    ErrInvalidManifest = errors.New("invalid manifest")
    ErrInvalidVersion  = errors.New("invalid version")
    ErrInvalidPath     = errors.New("invalid path")
    ErrFileNotFound    = errors.New("file not found")
    ErrDuplicateEntry  = errors.New("duplicate zip entry")
    ErrUnsupportedCompression = errors.New("unsupported compression")
    ErrIntegrityCheck  = errors.New("integrity check failed")
    ErrUnsafeArchive   = errors.New("unsafe archive")
)
```

调用方可以使用 `errors.Is` 判断错误类型。

具体错误信息应包含必要的文件路径或字段上下文。

---

## 13. YAML Parsing Strategy

建议使用 `gopkg.in/yaml.v3`。

解析流程：

1. 使用 YAML Node 解析原始文档。
2. 遍历 Mapping Node，检测重复键。
3. 拒绝不支持的 Tag、Anchor、Alias 和多文档。
4. 确保 Mapping Key 为字符串。
5. 转换为 JSON-compatible 数据结构。
6. 解码到 Manifest。
7. 执行结构校验。
8. 执行语义校验。

不能直接将 YAML 解析结果视为可信输入。

### 13.1 Duplicate Key Detection

必须检测同一 Mapping 中重复的 Key。

例如以下内容必须被拒绝：

```yaml
metadata:
  title: First
  title: Second
```

### 13.2 YAML Type Handling

应避免 Go 类型推断差异导致跨语言兼容性问题。

标准字段必须按照规范定义的类型解析。

---

## 14. Path Handling

所有 Manifest 文件路径均相对于 MDB 包根目录。

建议内部统一使用 `/` 分隔符。

必须拒绝：

- 绝对路径
- `..` 路径段
- 空路径
- 非法路径
- 指向包外的符号链接

在访问 ZIP 条目之前，应先完成路径规范化和校验。

Markdown 中资源引用则相对于当前 Markdown 文件所在目录解析，最终也必须限制在包根目录之内。

---

## 15. Testing

### 15.1 Manifest Tests

- Valid Manifest
- Missing Required Fields
- Invalid Version
- Invalid Encoding
- Invalid Markdown
- Empty Catalog
- Invalid Frontmatter
- Invalid Backmatter
- Empty Catalog Node
- Node With File Only
- Node With Catalog Only
- Node With Both File And Catalog
- Deep Nested Catalog
- Duplicate YAML Keys
- YAML Alias Rejection
- Unsupported YAML Type

### 15.2 Traversal Tests

- Frontmatter Before Catalog
- Catalog Before Backmatter
- Depth-first Traversal
- Left-to-right Traversal
- Parent File Before Children
- Node Without File
- Empty Optional Sections

### 15.3 Archive Tests

- Stored ZIP
- Zstandard Method 93
- Invalid ZIP
- Duplicate Entries
- ZIP Slip
- ZIP Bomb Limits
- Missing Manifest
- Missing Referenced Files
- Corrupted File
- Checksum Validation

### 15.4 Round-trip Tests

```text
Directory
   ↓ Pack
MDB
   ↓ Unpack
Directory
```

比较解包前后的：

- Manifest 语义
- 正文文件内容
- 资源文件内容
- 文件路径

不要求 ZIP 二进制字节完全一致。

---

## 16. Example

```go
package main

import (
    "fmt"
    "log"

    "github.com/carmel/mdbook-go"
)

func main() {
    book, err := mdb.Open("example.mdb")
    if err != nil {
        log.Fatal(err)
    }
    defer book.Close()

    fmt.Println(book.Manifest.Metadata.Title)

    err = book.WalkBookContent(
        func(node *mdb.CatalogNode, content []byte, depth int) error {
            fmt.Printf("%s: %s\n", node.Title, string(content))
            return nil
        },
    )
    if err != nil {
        log.Fatal(err)
    }
}
```

---

## 17. Implementation Priorities

建议按照以下顺序实现：

### Phase 1: Manifest

- Manifest 数据模型
- YAML 解析
- YAML 序列化
- 重复键检测
- Manifest 校验

### Phase 2: Catalog

- 递归节点
- WalkCatalog
- WalkContent
- WalkBookContent

### Phase 3: Reader

- ZIP Reader
- Method 93 解压
- fs.FS 集成
- 文件读取
- 安全校验

### Phase 4: Writer

- ZIP Writer
- Method 93 压缩
- 文件写入
- Manifest 输出

### Phase 5: Pack / Unpack

- 目录打包
- 安全解包
- Checksums
- 完整性验证

### Phase 6: Compatibility

- 跨语言测试样例
- Dart 兼容性测试
- 真实 ZIP Method 93 测试
- 边界和安全测试

---

## 18. API Design Principles

1. 使用 Go 标准库优先。
2. 核心数据结构保持简单。
3. Reader 和 Writer 与具体文件系统解耦。
4. 使用 `fs.FS` 支持多种文件来源。
5. 遍历逻辑与正文渲染逻辑分离。
6. Manifest 解析必须严格校验。
7. ZIP Method 93 必须真实可用。
8. 所有外部输入都必须经过安全检查。
9. Front Matter、正文、Back Matter 使用统一节点结构。
10. 提供整本书的标准内容遍历 API。

**Go Core 的职责是提供可靠、可移植的 MDB 解析、读写和打包能力，而不是实现一个完整的电子书阅读器。**
