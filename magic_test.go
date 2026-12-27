package magic

import (
	"archive/zip"
	"bytes"
	"image"
	"image/png"
	"testing"
)

func zipFixture(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for name, body := range files {
		f, err := w.Create(name)
		if err != nil { t.Fatal(err) }
		if _, err := f.Write([]byte(body)); err != nil { t.Fatal(err) }
	}
	if err := w.Close(); err != nil { t.Fatal(err) }
	return buf.Bytes()
}

func TestIsBinaryFormats(t *testing.T) {
	tests := []struct {
		name string
		fileType FileType
		content []byte
	}{
		{"PDF", FileTypePDF, []byte("%PDF-1.7\n................................")},
		{"OLE2", FileTypeOLE2, []byte{0xd0,0xcf,0x11,0xe0,0xa1,0xb1,0x1a,0xe1}},
		{"RTF", FileTypeRTF, []byte(`{\rtf1 document}`)},
		{"DjVu", FileTypeDjVu, []byte("AT&TFORM\x00\x00\x00\x00DJVU")},
		{"RAR", FileTypeCBR, []byte("Rar!\x1a\x07\x00")},
		{"EMF", FileTypeEMF, append(make([]byte,40), []byte(" EMF")...)},
		{"WMF", FileTypeWMF, []byte{0xd7,0xcd,0xc6,0x9a}},
		{"CHM", FileTypeCHM, []byte("ITSF")},
		{"LIT", FileTypeLIT, []byte("ITOLITLS")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !Is(tt.content, tt.fileType) { t.Fatalf("Is(%q) = false, want true", tt.fileType) }
		})
	}
}

func TestIsBookFormats(t *testing.T) {
	mobi := make([]byte, 78)
	copy(mobi[60:64], "BOOK")
	copy(mobi[64:68], "MOBI")
	if !Is(mobi, FileTypeMOBI) { t.Fatal("MOBI was not detected") }

	azw3 := make([]byte, 98)
	copy(azw3[60:64], "BOOK")
	copy(azw3[64:68], "MOBI")
	azw3[77] = 1 // one Palm database record
	azw3[16], azw3[17], azw3[18], azw3[19] = 'M', 'O', 'B', 'I'
	azw3[39] = 8 // MOBI header identifies KF8
	if !Is(azw3, FileTypeAZW3) { t.Fatal("AZW3 was not detected") }
}

func TestIsNormalizesFileType(t *testing.T) {
	pdf := []byte("%PDF-1.7\n................................")
	if !Is(pdf, FileType(" PDF ")) { t.Fatal("file type should be trimmed and case-insensitive") }
	if Is([]byte("not a PDF"), FileTypePDF) { t.Fatal("plain text must not be detected as PDF") }
}

func TestIsTextFormats(t *testing.T) {
	tests := []struct { name string; fileType FileType; content []byte }{
		{"HTML", FileTypeHTML, []byte("<!doctype html><html></html>")},
		{"FB2", FileTypeFB2, []byte(`<?xml version="1.0"?><FictionBook></FictionBook>`)},
		{"CSV", FileTypeCSV, []byte("name,age\nAda,36\nGrace,40\n")},
		{"Markdown", FileTypeMarkdown, []byte("# Heading\n\n## Another heading\n")},
		{"Text", FileTypeText, []byte("plain UTF-8 text")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !Is(tt.content, tt.fileType) { t.Fatalf("Is(%q) = false, want true", tt.fileType) }
		})
	}
}

func TestIsZipContainerFormats(t *testing.T) {
	tests := []struct { name string; fileType FileType; files map[string]string }{
		{"EPUB", FileTypeEPUB, map[string]string{"META-INF/container.xml":"<container/>"}},
		{"ODT", FileTypeODT, map[string]string{"mimetype":"application/vnd.oasis.opendocument.text","content.xml":"<office:document-content/>"}},
		{"OFD", FileTypeOFD, map[string]string{"OFD.xml":"<OFD/>","Doc_0/Document.xml":"<Document/>"}},
		{"DOCX", FileTypeDOCX, map[string]string{"word/document.xml":"<w:document/>"}},
		{"PPTX", FileTypePPTX, map[string]string{"ppt/presentation.xml":"<p:presentation/>"}},
		{"XLSX", FileTypeXLSX, map[string]string{"xl/workbook.xml":"<workbook/>"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !Is(zipFixture(t, tt.files), tt.fileType) { t.Fatalf("%s was not detected", tt.name) }
		})
	}
}


func TestIsVisioFormats(t *testing.T) {
	tests := []struct {
		name string
		fileType FileType
		contentType string
	}{
		{"VSDX", FileTypeVSDX, "application/vnd.ms-visio.drawing.main+xml"},
		{"VSTX", FileTypeVSTX, "application/vnd.ms-visio.template.main+xml"},
		{"VSSX", FileTypeVSSX, "application/vnd.ms-visio.stencil.main+xml"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := zipFixture(t, map[string]string{
				"[Content_Types].xml": `<?xml version="1.0"?><Types><Override ContentType="` + tt.contentType + `"/></Types>`,
				"visio/document.xml": "<VisioDocument/>",
			})
			if !Is(data, FileTypeVSDX) {
				t.Fatalf("%s was not detected as the unified VSDX family", tt.name)
			}
			if !Is(data, tt.fileType) {
				t.Fatalf("%s was not detected by its exact subtype", tt.name)
			}
			for _, other := range tests {
				if other.fileType != tt.fileType && Is(data, other.fileType) {
					t.Fatalf("%s was incorrectly detected as exact subtype %s", tt.name, other.name)
				}
			}
			family, subtype := DetectVisio(data)
			if family != FileTypeVSDX || subtype != tt.fileType {
				t.Fatalf("DetectVisio() = (%q, %q), want (%q, %q)", family, subtype, FileTypeVSDX, tt.fileType)
			}
		})
	}

	legacy := append([]byte{0xd0, 0xcf, 0x11, 0xe0, 0xa1, 0xb1, 0x1a, 0xe1}, []byte("V\x00i\x00s\x00i\x00o\x00D\x00o\x00c\x00u\x00m\x00e\x00n\x00t\x00")...)
	for _, fileType := range []FileType{FileTypeVSD, FileTypeVST, FileTypeVSS} {
		if !Is(legacy, fileType) {
			t.Errorf("legacy Visio family was not detected through %s", fileType)
		}
	}
	family, subtype := DetectVisio(legacy)
	if family != FileTypeVSD || subtype != FileTypeVSD {
		t.Fatalf("legacy DetectVisio() = (%q, %q), want (%q, %q)", family, subtype, FileTypeVSD, FileTypeVSD)
	}
	if Is([]byte{0xd0, 0xcf, 0x11, 0xe0, 0xa1, 0xb1, 0x1a, 0xe1}, FileTypeVSD) {
		t.Fatal("generic OLE2 content must not be detected as Visio")
	}
	if family, subtype := DetectVisio([]byte("not Visio")); family != "" || subtype != "" {
		t.Fatalf("non-Visio DetectVisio() = (%q, %q), want empty types", family, subtype)
	}
}

func TestIsPDGSpecificTypes(t *testing.T) {
	var imageBytes bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	if err := png.Encode(&imageBytes, img); err != nil {
		t.Fatal(err)
	}
	page := imageBytes.Bytes()
	if !Is(page, FileTypePDGPage) || !Is(page, FileTypePDG) {
		t.Fatal("PDG page should match the page-specific and generic types")
	}
	if Is(page, FileTypePDGArchive) {
		t.Fatal("PDG page must not match the archive-specific type")
	}

	archive := zipFixture(t, map[string]string{"pages/001.pdg": "page"})
	if !Is(archive, FileTypePDGArchive) || !Is(archive, FileTypePDG) {
		t.Fatal("PDG archive should match the archive-specific and generic types")
	}
	if Is(archive, FileTypePDGPage) {
		t.Fatal("PDG archive must not match the page-specific type")
	}
}

func TestIsPDGArchive(t *testing.T) {
	data := zipFixture(t, map[string]string{
		"pages/001.pdg":"page",
		"pages/002.jpg":"image",
		"__MACOSX/._003.pdg":"ignored",
	})
	if !Is(data, FileTypePDG) { t.Fatal("PDG archive was not detected") }
}

func TestIsRejectsUnknownAndMalformedInput(t *testing.T) {
	for _, fileType := range []FileType{"", "unknown", " PDF ", "not-a-format"} {
		if Is(nil, fileType) { t.Errorf("Is(nil, %q) = true, want false", fileType) }
	}
	if Is([]byte("ordinary bytes"), FileType("unknown")) { t.Fatal("unknown file type must return false") }
	if Is([]byte("PK\x03\x04broken"), FileTypeDOCX) { t.Fatal("malformed ZIP must not be detected as DOCX") }
}

func TestFileTypeConstantsUseDedicatedType(t *testing.T) {
	var fileType FileType = FileTypePDF
	if string(fileType) != "pdf" { t.Fatalf("FileTypePDF = %q", fileType) }
}
