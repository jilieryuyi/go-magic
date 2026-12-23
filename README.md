# go-magic

Content-based file-format detection helpers extracted from [penpilot-source](https://github.com/jilieryuyi/penpilot-source).

The package exposes small, dependency-light predicates. Check strong binary/container signatures before text heuristics, and preserve extension-based disambiguation for formats sharing the same container (for example DOCX/XLSX/PPTX/CBZ ZIP files).

## Detectors

Binary/container: ZIP, OLE2, RTF, PDF, DjVu, RAR/CBR, EMF, WMF, CHM, Microsoft LIT, MOBI, AZW3.

Structured/text: HTML, FB2, EPUB, ODT, OFD, CSV, Markdown, plain text.

Archive helpers: EPUB/OOXML/ODT/OFD and PDG ZIP package recognition. ReaderAt variants for ODT/OFD avoid loading the entire file into memory.

## Example

```go
if magic.IsPdf(head) {
    // handle PDF
}
if magic.IsOdtSource(file, size) {
    // handle ODT without reading the entire file into memory
}
```

These predicates are sniffers, not full validators. The format parser remains responsible for validating the complete document.
