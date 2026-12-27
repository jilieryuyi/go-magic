# go-magic

[English](#english) | [简体中文](#简体中文)

## English

**go-magic** identifies file formats from file contents. It does not rely on file names or extensions.

### Quick start

```go
package main

import (
	"fmt"

	"github.com/jilieryuyi/go-magic"
)

func main() {
	content := []byte("%PDF-1.7 ...")
	fmt.Println(magic.Is(content, magic.FileTypePDF)) // true
}
```

### API

The only detection function is:

```go
type FileType string

func Is(content []byte, fileType FileType) bool
func DetectVisio(content []byte) (family, subtype FileType)
```

Pass the file bytes and one of the `FileType` constants below. Use `DetectVisio` when you want the normalized Visio family and, where available, its exact subtype. The function returns `false` for empty content, unknown file types, malformed containers, or content that does not match the requested format. File type names are case-insensitive and surrounding whitespace is ignored.

### Supported file types

| Constant | Value | Format |
|---|---|---|
| `FileTypeZIP` | `"zip"` | ZIP archive |
| `FileTypeOLE2` | `"ole2"` | OLE Compound File |
| `FileTypeRTF` | `"rtf"` | Rich Text Format |
| `FileTypeHTML` | `"html"` | HTML |
| `FileTypeMOBI` | `"mobi"` | MOBI e-book |
| `FileTypeAZW3` | `"azw3"` | Kindle AZW3 |
| `FileTypePDF` | `"pdf"` | PDF |
| `FileTypeDjVu` | `"djvu"` | DjVu |
| `FileTypeCBR` | `"cbr"` | RAR-based comic archive |
| `FileTypeEMF` | `"emf"` | Enhanced Metafile |
| `FileTypeWMF` | `"wmf"` | Windows Metafile |
| `FileTypeCHM` | `"chm"` | Compiled HTML Help |
| `FileTypeLIT` | `"lit"` | Microsoft Reader LIT |
| `FileTypeFB2` | `"fb2"` | FictionBook 2 |
| `FileTypeEPUB` | `"epub"` | EPUB |
| `FileTypeODT` | `"odt"` | OpenDocument Text |
| `FileTypeOFD` | `"ofd"` | Open Fixed-layout Document |
| `FileTypeCSV` | `"csv"` | CSV |
| `FileTypeMarkdown` | `"markdown"` | Markdown |
| `FileTypeText` | `"text"` | Plain text |
| `FileTypePDG` | `"pdg"` | PDG page image or PDG archive |
| `FileTypePDGPage` | `"pdg-page"` | PDG single-page image |
| `FileTypePDGArchive` | `"pdg-archive"` | ZIP/RAR archive containing PDG pages |
| `FileTypeDOCX` | `"docx"` | Microsoft Word OOXML |
| `FileTypePPTX` | `"pptx"` | Microsoft PowerPoint OOXML |
| `FileTypeXLSX` | `"xlsx"` | Microsoft Excel OOXML |
| `FileTypeVSDX` | `"vsdx"` | All Microsoft Visio OOXML files (drawing, template, stencil) |
| `FileTypeVSTX` | `"vstx"` | Microsoft Visio OOXML template (exact subtype) |
| `FileTypeVSSX` | `"vssx"` | Microsoft Visio OOXML stencil (exact subtype) |
| `FileTypeVSD` | `"vsd"` | All legacy Microsoft Visio OLE files (normalized family) |
| `FileTypeVST` | `"vst"` | Backward-compatible alias for the legacy Visio family |
| `FileTypeVSS` | `"vss"` | Backward-compatible alias for the legacy Visio family |

### Design notes

- The public surface is intentionally small: `FileType`, `Is`, and the typed file-format constants.
- Format-specific sniffers and archive inspection helpers are package-private.
- ZIP-based formats are inspected as archives instead of being identified by the ZIP signature alone.
- Detection is content sniffing, not full document validation. Use the relevant format parser to validate and process the complete file.
- `Is(data, FileTypeVSD)` matches the complete legacy Visio family; `Is(data, FileTypeVSDX)` matches the complete Visio OOXML family. The legacy `FileTypeVST` and `FileTypeVSS` checks remain backward-compatible aliases for the legacy family.
- `Is(data, FileTypeVSTX)` and `Is(data, FileTypeVSSX)` distinguish the exact OOXML template and stencil subtypes. `FileTypeVSDX` also matches those files as the unified OOXML family.
- `DetectVisio(data)` returns `(family, subtype)`. OOXML returns `(vsdx, vsdx)`, `(vsdx, vstx)`, or `(vsdx, vssx)`. Legacy OLE files return `(vsd, vsd)`: the shared `VisioDocument` stream does not reliably distinguish legacy VSD, VST, and VSS. Non-Visio content returns two empty values.
- A generic ZIP archive is not automatically classified as EPUB, ODT, OFD, DOCX, PPTX, or XLSX.

### Tests

Run the test suite with:

```sh
go test ./...
```

## 简体中文

**go-magic** 根据文件内容识别文件格式，不依赖文件名或扩展名。

### 快速开始

```go
package main

import (
	"fmt"

	"github.com/jilieryuyi/go-magic"
)

func main() {
	content := []byte("%PDF-1.7 ...")
	fmt.Println(magic.Is(content, magic.FileTypePDF)) // true
}
```

### API

对外只提供一个格式判断函数：

```go
func Is(content []byte, fileType FileType) bool
```

传入文件内容字节和对应的 `FileType` 类型常量。遇到空内容、未知格式、损坏的容器文件或不匹配的格式时，返回 `false`。格式名称不区分大小写，并会忽略首尾空白。

### 支持的文件格式

| 常量 | 字符串值 | 格式 |
|---|---|---|
| `FileTypeZIP` | `"zip"` | ZIP 压缩包 |
| `FileTypeOLE2` | `"ole2"` | OLE 复合文档 |
| `FileTypeRTF` | `"rtf"` | RTF 富文本 |
| `FileTypeHTML` | `"html"` | HTML 网页 |
| `FileTypeMOBI` | `"mobi"` | MOBI 电子书 |
| `FileTypeAZW3` | `"azw3"` | Kindle AZW3 电子书 |
| `FileTypePDF` | `"pdf"` | PDF 文档 |
| `FileTypeDjVu` | `"djvu"` | DjVu 文档 |
| `FileTypeCBR` | `"cbr"` | 基于 RAR 的漫画压缩包 |
| `FileTypeEMF` | `"emf"` | 增强型图元文件 |
| `FileTypeWMF` | `"wmf"` | Windows 图元文件 |
| `FileTypeCHM` | `"chm"` | 编译 HTML 帮助文件 |
| `FileTypeLIT` | `"lit"` | Microsoft Reader LIT 电子书 |
| `FileTypeFB2` | `"fb2"` | FictionBook 2 电子书 |
| `FileTypeEPUB` | `"epub"` | EPUB 电子书 |
| `FileTypeODT` | `"odt"` | OpenDocument 文本文档 |
| `FileTypeOFD` | `"ofd"` | 版式文档 OFD |
| `FileTypeCSV` | `"csv"` | CSV 表格文本 |
| `FileTypeMarkdown` | `"markdown"` | Markdown 文档 |
| `FileTypeText` | `"text"` | 纯文本 |
| `FileTypePDG` | `"pdg"` | PDG 页面图像或 PDG 书籍压缩包 |
| `FileTypePDGPage` | `"pdg-page"` | 单页 PDG 图像 |
| `FileTypePDGArchive` | `"pdg-archive"` | 包含 PDG 页的 ZIP/RAR 压缩包 |
| `FileTypeDOCX` | `"docx"` | Microsoft Word OOXML 文档 |
| `FileTypePPTX` | `"pptx"` | Microsoft PowerPoint OOXML 文档 |
| `FileTypeXLSX` | `"xlsx"` | Microsoft Excel OOXML 表格 |
| `FileTypeVSDX` | `"vsdx"` | 所有新版 Visio OOXML 文件（绘图、模板、模具） |
| `FileTypeVSTX` | `"vstx"` | 新版 Visio 模板（精确子类型） |
| `FileTypeVSSX` | `"vssx"` | 新版 Visio 模具（精确子类型） |
| `FileTypeVSD` | `"vsd"` | 所有旧版 Visio OLE 文件（统一家族） |
| `FileTypeVST` | `"vst"` | 旧版 Visio 家族的向后兼容别名 |
| `FileTypeVSS` | `"vss"` | 旧版 Visio 家族的向后兼容别名 |

### 设计说明

- 对外 API 保持精简：只公开 `FileType`、`Is` 和强类型文件格式常量。
- 各格式专用的魔数判断、容器检查和辅助方法均为包内私有实现。
- 对 ZIP 容器格式会进一步检查内部目录和文件内容，不会仅凭 ZIP 文件头误判为 EPUB、ODT、OFD、DOCX、PPTX 或 XLSX。
- 本库负责文件内容特征识别，不代替完整的文档解析与合法性校验；实际读取和处理文件时，仍应使用对应格式的解析器。
- `Is(data, FileTypeVSD)` 识别全部旧版 Visio；`Is(data, FileTypeVSDX)` 识别全部新版 Visio。旧版 `FileTypeVST`、`FileTypeVSS` 保留为旧版家族的向后兼容别名。
- `FileTypeVSTX`、`FileTypeVSSX` 可以分别精确识别新版模板和模具；`FileTypeVSDX` 同时匹配这两种格式，作为新版统一家族。
- `DetectVisio(data)` 返回 `(family, subtype)`。新版分别返回 `(vsdx, vsdx)`、`(vsdx, vstx)`、`(vsdx, vssx)`。旧版返回 `(vsd, vsd)`，因为旧版 OLE 文件共享 `VisioDocument` 流特征，无法仅凭该特征可靠区分 VSD、VST、VSS。非 Visio 内容返回两个空值。
- 普通 ZIP 压缩包不会自动被识别为上述具体文档格式。

### 运行测试

```sh
go test ./...
```
