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
```

Pass the file bytes and one of the `FileType` constants below. The function returns `false` for empty content, unknown file types, malformed containers, or content that does not match the requested format. File type names are case-insensitive and surrounding whitespace is ignored.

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
| `FileTypeXLSX` | `"xlsx"` | Microsoft Excel OOXML |\n| `FileTypeVSDX` | `"vsdx"` | Microsoft Visio drawing (OOXML) |\n| `FileTypeVSTX` | `"vstx"` | Microsoft Visio template (OOXML) |\n| `FileTypeVSSX` | `"vssx"` | Microsoft Visio stencil (OOXML) |\n| `FileTypeVSD` | `"vsd"` | Microsoft Visio legacy OLE document |\n| `FileTypeVST` | `"vst"` | Microsoft Visio legacy OLE template |\n| `FileTypeVSS` | `"vss"` | Microsoft Visio legacy OLE stencil |

### Design notes

- The public surface is intentionally small: `FileType`, `Is`, and the typed file-format constants.
- Format-specific sniffers and archive inspection helpers are package-private.
- ZIP-based formats are inspected as archives instead of being identified by the ZIP signature alone.
- Detection is content sniffing, not full document validation. Use the relevant format parser to validate and process the complete file.\n- Visio OOXML files are distinguished by their package content types. Legacy Visio files share the OLE compound-file `VisioDocument` stream signature, so the legacy `vsd`, `vst`, and `vss` checks identify the legacy Visio family rather than reliably distinguishing its three subtypes.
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
| `FileTypeXLSX` | `"xlsx"` | Microsoft Excel OOXML 表格 |\n| `FileTypeVSDX` | `"vsdx"` | Microsoft Visio 新版绘图文件 |\n| `FileTypeVSTX` | `"vstx"` | Microsoft Visio 新版模板文件 |\n| `FileTypeVSSX` | `"vssx"` | Microsoft Visio 新版模具文件 |\n| `FileTypeVSD` | `"vsd"` | Microsoft Visio 旧版绘图文件 |\n| `FileTypeVST` | `"vst"` | Microsoft Visio 旧版模板文件 |\n| `FileTypeVSS` | `"vss"` | Microsoft Visio 旧版模具文件 |

### 设计说明

- 对外 API 保持精简：只公开 `FileType`、`Is` 和强类型文件格式常量。
- 各格式专用的魔数判断、容器检查和辅助方法均为包内私有实现。
- 对 ZIP 容器格式会进一步检查内部目录和文件内容，不会仅凭 ZIP 文件头误判为 EPUB、ODT、OFD、DOCX、PPTX 或 XLSX。
- 本库负责文件内容特征识别，不代替完整的文档解析与合法性校验；实际读取和处理文件时，仍应使用对应格式的解析器。\n- 新版 Visio 文件通过 OOXML 包中的内容类型区分绘图、模板和模具；旧版 Visio 文件共享 OLE 复合文档及 `VisioDocument` 流特征，因此旧版 `vsd`、`vst`、`vss` 判断识别的是 Visio 旧版文件家族，不能仅凭该特征可靠区分三种子类型。
- 普通 ZIP 压缩包不会自动被识别为上述具体文档格式。

### 运行测试

```sh
go test ./...
```
