// Package magic detects file formats from their contents rather than file names.
package magic

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"encoding/csv"
	"errors"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/tiff"
	_ "golang.org/x/image/webp"
	"io"
	"path"

	"github.com/nwaples/rardecode/v2"
	"strings"
	"unicode/utf8"
)


type FileType string

const (
	FileTypeZIP FileType = "zip"
	FileTypeOLE2 FileType = "ole2"
	FileTypeRTF FileType = "rtf"
	FileTypeHTML FileType = "html"
	FileTypeMOBI FileType = "mobi"
	FileTypeAZW3 FileType = "azw3"
	FileTypePDF FileType = "pdf"
	FileTypeDjVu FileType = "djvu"
	FileTypeCBR FileType = "cbr"
	FileTypeEMF FileType = "emf"
	FileTypeWMF FileType = "wmf"
	FileTypeCHM FileType = "chm"
	FileTypeLIT FileType = "lit"
	FileTypeFB2 FileType = "fb2"
	FileTypeEPUB FileType = "epub"
	FileTypeODT FileType = "odt"
	FileTypeOFD FileType = "ofd"
	FileTypeCSV FileType = "csv"
	FileTypeMarkdown FileType = "markdown"
	FileTypeText FileType = "text"
	FileTypePDG FileType = "pdg"
	FileTypePDGPage FileType = "pdg-page"
	FileTypePDGArchive FileType = "pdg-archive"
	FileTypeDOCX FileType = "docx"
	FileTypePPTX FileType = "pptx"
	FileTypeXLSX FileType = "xlsx"
	FileTypeVSDX FileType = "vsdx"
	FileTypeVSTX FileType = "vstx"
	FileTypeVSSX FileType = "vssx"
	FileTypeVSD FileType = "vsd"
	FileTypeVST FileType = "vst"
	FileTypeVSS FileType = "vss"
)

// Is reports whether content matches fileType. Unknown types return false.
func Is(content []byte, fileType FileType) bool {
	if len(content) == 0 {
		return false
	}
	switch FileType(strings.ToLower(strings.TrimSpace(string(fileType)))) {
	case FileTypeZIP:
		return isZip(content)
	case FileTypeOLE2:
		return isOle2(content)
	case FileTypeRTF:
		return isRtf(content)
	case FileTypeHTML:
		return isHtml(content)
	case FileTypeMOBI:
		return isMobi(content)
	case FileTypeAZW3:
		return isAzw3(content)
	case FileTypePDF:
		return isPdf(content)
	case FileTypeDjVu:
		return isDjVu(content)
	case FileTypeCBR:
		return isCBR(content)
	case FileTypeEMF:
		return isEMF(content)
	case FileTypeWMF:
		return isWMF(content)
	case FileTypeCHM:
		return isChmData(content)
	case FileTypeLIT:
		return isLitData(content)
	case FileTypeFB2:
		return isFb2Data(content)
	case FileTypeEPUB:
		return isZipArchive(content, isEpub)
	case FileTypeODT:
		return isOdtData(content)
	case FileTypeOFD:
		return isOFDData(content)
	case FileTypeCSV:
		return isCsv(content)
	case FileTypeMarkdown:
		return isMarkdown(content)
	case FileTypeText:
		return isText(content)
	case FileTypePDG:
		return isPDGPage(content) || isPDGArchive(content)
	case FileTypePDGPage:
		return isPDGPage(content)
	case FileTypePDGArchive:
		return isPDGArchive(content)
	case FileTypeDOCX:
		return isZipArchive(content, isDocx)
	case FileTypePPTX:
		return isZipArchive(content, isPptx)
	case FileTypeXLSX:
		return isZipArchive(content, isXlsx)
	case FileTypeVSDX:
		return isVisioOOXML(content)
	case FileTypeVSTX:
		return isVisioSubtype(content, isVisioTemplate)
	case FileTypeVSSX:
		return isVisioSubtype(content, isVisioStencil)
	case FileTypeVSD:
		return isLegacyVisio(content)
	case FileTypeVST, FileTypeVSS:
		// Legacy Visio files are intentionally normalized to the VSD family.
		// Keep these historical checks as backward-compatible family aliases.
		return isLegacyVisio(content)
	default:
		return false
	}
}

// DetectVisio identifies a Visio file and returns its normalized family and subtype.
 // Legacy OLE Visio files are normalized to (FileTypeVSD, FileTypeVSD), because
 // their shared VisioDocument stream does not reliably distinguish VSD, VST, and VSS.
 // OOXML Visio files return FileTypeVSDX as the family and their exact subtype.
 // Non-Visio content returns empty file types.
func DetectVisio(content []byte) (family, subtype FileType) {
	if len(content) == 0 {
		return "", ""
	}
	if isLegacyVisio(content) {
		return FileTypeVSD, FileTypeVSD
	}
	z, err := zip.NewReader(bytes.NewReader(content), int64(len(content)))
	if err != nil {
		return "", ""
	}
	switch {
	case isVisioDrawing(z):
		return FileTypeVSDX, FileTypeVSDX
	case isVisioTemplate(z):
		return FileTypeVSDX, FileTypeVSTX
	case isVisioStencil(z):
		return FileTypeVSDX, FileTypeVSSX
	default:
		return "", ""
	}
}

func isVisioOOXML(content []byte) bool {
	if len(content) == 0 {
		return false
	}
	z, err := zip.NewReader(bytes.NewReader(content), int64(len(content)))
	if err != nil {
		return false
	}
	return isVisioDrawing(z) || isVisioTemplate(z) || isVisioStencil(z)
}

func isVisioSubtype(content []byte, match func(*zip.Reader) bool) bool {
	if len(content) == 0 {
		return false
	}
	z, err := zip.NewReader(bytes.NewReader(content), int64(len(content)))
	return err == nil && match(z)
}

func isZipArchive(content []byte, match func(*zip.Reader) bool) bool {
	if !isZip(content) {
		return false
	}
	z, err := zip.NewReader(bytes.NewReader(content), int64(len(content)))
	return err == nil && match(z)
}


func isVisioContentType(z *zip.Reader, contentType string) bool {
	if z == nil {
		return false
	}
	for _, f := range z.File {
		if f.Name != "[Content_Types].xml" {
			continue
		}
		r, err := f.Open()
		if err != nil {
			return false
		}
		data, err := io.ReadAll(io.LimitReader(r, 1<<20))
		_ = r.Close()
		return err == nil && bytes.Contains(data, []byte(contentType))
	}
	return false
}

func isVisioDrawing(z *zip.Reader) bool {
	return isVisioContentType(z, "application/vnd.ms-visio.drawing.main+xml")
}

func isVisioTemplate(z *zip.Reader) bool {
	return isVisioContentType(z, "application/vnd.ms-visio.template.main+xml")
}

func isVisioStencil(z *zip.Reader) bool {
	return isVisioContentType(z, "application/vnd.ms-visio.stencil.main+xml")
}

// Legacy Visio files are OLE Compound File containers. The VisioDocument
// stream name is stored as UTF-16LE in the compound-file directory.
func isLegacyVisio(b []byte) bool {
	if !isOle2(b) {
		return false
	}
	return bytes.Contains(b, []byte("V\x00i\x00s\x00i\x00o\x00D\x00o\x00c\x00u\x00m\x00e\x00n\x00t\x00"))
}

func isZip(b []byte) bool {
	return len(b) >= 4 && b[0] == 'P' && b[1] == 'K' &&
		((b[2] == 3 && b[3] == 4) || (b[2] == 5 && b[3] == 6) || (b[2] == 7 && b[3] == 8))
}
func isOle2(b []byte) bool { return len(b) >= 8 && bytes.Equal(b[:8], []byte{0xD0,0xCF,0x11,0xE0,0xA1,0xB1,0x1A,0xE1}) }
func isRtf(b []byte) bool { return len(b) >= 5 && bytes.Equal(b[:5], []byte(`{\rtf`)) }
func isHtml(b []byte) bool {
	if len(b)<3 { return false }
	p:=b; if len(p)>16 { p=bytes.ToLower(p[:16]) } else { p=bytes.ToLower(p) }
	for _, s:=range []string{"<!doctyp","<html","\n\r<html","\r\n<html","\r<html","\n<html","<head","<script","<iframe","<h1","<h2","<h3","<h4","<h5","<h6","<div","<font","<table","<a","<style","<title","<b","<body","<br","<p"} { if bytes.HasPrefix(p,[]byte(s)){return true} }
	return false
}
func isMobi(b []byte) bool { return isBookPDB(b) && !isKF8(b) }
func isAzw3(b []byte) bool { return isBookPDB(b) && isKF8(b) }
func isBookPDB(b []byte) bool {
	if len(b)<78{return false}; if string(b[60:64])=="BOOK" && string(b[64:68])=="MOBI"{return true}
	n:=int(binary.BigEndian.Uint16(b[76:78])); if n<1 || 78+8>len(b){return false}
	off:=int(binary.BigEndian.Uint32(b[78:82])); return off>=0 && off+20<=len(b) && string(b[off+16:off+20])=="MOBI"
}
func isKF8(b []byte) bool {
	n:=int(binary.BigEndian.Uint16(b[76:78])); if n<1 || 78+n*8>len(b){return false}
	off:=int(binary.BigEndian.Uint32(b[78:82])); end:=len(b); if n>1 {end=int(binary.BigEndian.Uint32(b[86:90]))}
	if off<0 || end<off || end>len(b){return false}; r:=b[off:end]
	if len(r)>=40 && string(r[16:20])=="MOBI" {
		if binary.BigEndian.Uint32(r[36:40])==8{return true}
		h:=int(binary.BigEndian.Uint32(r[20:24])); x:=16+h
		if x+12<=len(r) && string(r[x:x+4])=="EXTH" {
			count:=int(binary.BigEndian.Uint32(r[x+8:x+12])); pos:=x+12
			for i:=0;i<count && pos+8<=len(r);i++ { typ:=binary.BigEndian.Uint32(r[pos:pos+4]); size:=int(binary.BigEndian.Uint32(r[pos+4:pos+8])); if size<8 || pos+size>len(r){break}; if typ==121 && size>=12 && binary.BigEndian.Uint32(r[pos+8:pos+12])!=0xffffffff{return true}; pos+=size }
		}
	}
	return bytes.Contains(r,[]byte("BOUNDARY"))
}
func isPdf(b []byte) bool {
	if len(b)<32{return false}; p:=b[:32]
	for _,s:=range [][]byte{[]byte("%PDF-"),[]byte("\n%PDF-"),[]byte("\xef\xbb\xbf%PDF-")} {if bytes.HasPrefix(p,s){return true}}
	return false
}
func isDjVu(b []byte) bool { return len(b)>=16 && string(b[:4])=="AT&T" && string(b[4:8])=="FORM" && (string(b[12:16])=="DJVU" || string(b[12:16])=="DJVM") }
func isCBR(b []byte) bool { return len(b)>=7 && bytes.HasPrefix(b,[]byte("Rar!\x1a\x07")) }
func isEMF(b []byte) bool { return len(b)>=44 && b[40]==' ' && b[41]=='E' && b[42]=='M' && b[43]=='F' }
func isChmData(b []byte) bool { return bytes.HasPrefix(b,[]byte("ITSF")) }
func isLitData(b []byte) bool { return bytes.HasPrefix(b,[]byte("ITOLITLS")) }
func isFb2Data(b []byte) bool {
	if len(b)==0{return false}; if len(b)>4096 {b=b[:4096]}
	if hasTag(b,"FictionBook") || hasTag(b,"fictionbook"){return true}
	return bytes.Contains(b,[]byte("http://www.gribuser.ru/xml/fictionbook/2.0"))
}
func hasTag(b []byte, want string) bool {
	for i:=0;i<len(b);i++ {if b[i]!='<'{continue}; r:=b[i+1:]; if len(r)==0 || bytes.ContainsRune([]byte("?!/ \t\r\n"),rune(r[0])){continue}; n:=bytes.IndexAny(r," \t\r\n/>"); if n>0 {name:=string(r[:n]); if strings.EqualFold(name,want) || (strings.Contains(name,":") && strings.EqualFold(name[strings.LastIndex(name,":")+1:],want)){return true}}}
	return false
}
func isEpub(z *zip.Reader) bool {
	if z==nil{return false}; hasContainer:=false
	for _,f:=range z.File {if f.Name=="META-INF/container.xml"{hasContainer=true}; if f.Name=="mimetype" {r,e:=f.Open(); if e==nil {b,_:=io.ReadAll(io.LimitReader(r,128)); _=r.Close(); if strings.TrimSpace(string(b))=="application/epub+zip"{return true}}}}
	return hasContainer
}
func isOdtData(b []byte) bool {if !isZip(b){return false}; return isOdtSource(bytes.NewReader(b),int64(len(b)))}
func isOdtSource(ra io.ReaderAt,size int64) bool {
	if ra==nil || size<4{return false}; var h [4]byte; n,e:=ra.ReadAt(h[:],0); if n<4 || (e!=nil && e!=io.EOF){return false}; if !isZip(h[:]){return false}
	z,e:=zip.NewReader(ra,size); if e!=nil{return false}
	var content *zip.File
	for _,f:=range z.File {switch f.Name {case "mimetype": r,e:=f.Open(); if e==nil {b,_:=io.ReadAll(io.LimitReader(r,256)); _=r.Close(); if strings.HasPrefix(strings.TrimSpace(string(b)),"application/vnd.oasis.opendocument.text"){return true}}; case "content.xml": content=f}}
	if content==nil{return false}; r,e:=content.Open(); if e!=nil{return false}; b,_:=io.ReadAll(io.LimitReader(r,4096)); _=r.Close(); return bytes.Contains(b,[]byte("office:document-content"))
}
func isOFDData(b []byte) bool {if len(b)<4 || !isZip(b){return false}; z,e:=zip.NewReader(bytes.NewReader(b),int64(len(b))); return e==nil && looksLikeOFD(z)}
func isOFDSource(ra io.ReaderAt,size int64) bool {if ra==nil || size<4{return false}; var h [4]byte; n,e:=ra.ReadAt(h[:],0); if n<4 || (e!=nil && e!=io.EOF){return false}; if !isZip(h[:]){return false}; z,e:=zip.NewReader(ra,size); return e==nil && looksLikeOFD(z)}
func looksLikeOFD(z *zip.Reader) bool {
	if z==nil{return false}; entry,doc,oo:=false,false,false
	for _,f:=range z.File {n:=strings.Trim(strings.ReplaceAll(f.Name,"\\","/"),"/"); if n==""{continue}; base:=strings.ToLower(path.Base(n)); if base=="[content_types].xml"{oo=true}; if strings.EqualFold(n,"OFD.xml"){entry=true}; if base=="document.xml"{doc=true}}
	return !oo && (entry||doc)
}
func isCsv(b []byte) bool {r:=csv.NewReader(bytes.NewReader(b)); r.TrimLeadingSpace=true; r.LazyQuotes=true; r.Comment='#'; rows,e:=r.ReadAll(); return e==nil && r.FieldsPerRecord>=1 && len(rows)>1}
func isText(b []byte) bool {
	if len(b)==0{return true}; if bytes.HasPrefix(b,[]byte{0xff,0xfe})||bytes.HasPrefix(b,[]byte{0xfe,0xff}){return true}
	n:=len(b); if n>8192{n=8192}; if bytes.IndexByte(b[:n],0)>=0{return false}; if utf8.Valid(b){return true}
	p:=0; for _,c:=range b[:n]{if c=='\t'||c=='\n'||c=='\r'||(c>=0x20&&c!=0x7f){p++}}; return p*100>=n*85
}
func isMarkdown(b []byte) bool {
	if len(b)==0 || !isText(b) || isHtml(b){return false}; if len(b)>8192{b=b[:8192]}; b=bytes.TrimPrefix(b,[]byte{0xef,0xbb,0xbf})
	s:=strings.ReplaceAll(strings.ReplaceAll(string(b),"\r\n","\n"),"\r","\n"); lines:=strings.Split(s,"\n"); atx,fence,table,ref:=0,0,0,0
	for _,l:=range lines {t:=strings.TrimSpace(l); if t==""{continue}; if strings.HasPrefix(t,"#"){i:=0;for i<len(t)&&t[i]=='#'&&i<6{i++};if i>0&&i<len(t)&&t[i]==' '{atx++}}
		if strings.HasPrefix(t,"```")||strings.HasPrefix(t,"~~~"){fence++}
		if strings.Contains(t,"|")&&strings.Contains(t,"-"){c:=strings.NewReplacer("|","","-",""," ","",":","").Replace(t);if c==""&&strings.Count(t,"-")>=3{table++}}
		if strings.HasPrefix(t,"["){i:=strings.Index(t,"]:");if i>1&&strings.TrimSpace(t[i+2:])!=""{ref++}}
	}
	if fence>=2||table>=1||atx>=2||ref>=2{return true}; if atx>0{for _,l:=range lines{t:=strings.TrimSpace(l);if strings.HasPrefix(t,"- ")||strings.HasPrefix(t,"* ")||strings.HasPrefix(t,"> ")||strings.Contains(t,"**")||strings.Contains(t,"]("){return true}}}; return false
}

func isWMF(b []byte) bool { return len(b)>=4 && bytes.Equal(b[:4],[]byte{0xd7,0xcd,0xc6,0x9a}) }
func isPDGPage(b []byte) bool { _, _, err := image.DecodeConfig(bytes.NewReader(b)); return err == nil }
func isPDGArchive(b []byte) bool {
	var names []string
	if isZip(b) {
		z,e:=zip.NewReader(bytes.NewReader(b),int64(len(b))); if e!=nil{return false}
		for _,f:=range z.File { if f.Name!="" { names=append(names,f.Name) } }
	} else if isCBR(b) {
		rr,e:=rardecode.NewReader(bytes.NewReader(b)); if e!=nil{return false}
		for { h,e:=rr.Next(); if errors.Is(e,io.EOF){break}; if e!=nil{return false}; if !h.IsDir {names=append(names,h.Name)} }
	} else { return false }
	pdg,other:=0,0
	for _,name:=range names {
		if isPDGMember(name) { pdg++ } else if isImageEntry(name) { other++ }
	}
	return pdg>0 && pdg>=other
}
func isPDGMember(name string) bool {
	if name=="" || strings.HasSuffix(name,"/") || strings.HasPrefix(name,"__MACOSX/") || strings.Contains(name,"/__MACOSX/") { return false }
	base:=path.Base(name); if base=="" || strings.HasPrefix(base,".") { return false }
	ext:=strings.ToLower(path.Ext(base)); return ext==".pdg" || ext==".pdz"
}
func isImageEntry(name string) bool {
	if name=="" || strings.HasSuffix(name,"/") || strings.HasPrefix(name,"__MACOSX/") || strings.Contains(name,"/__MACOSX/") { return false }
	base:=path.Base(name); if base=="" || strings.HasPrefix(base,".") { return false }
	switch strings.ToLower(path.Ext(base)) { case ".jpg",".jpeg",".jpe",".jfif",".png",".gif",".bmp",".tif",".tiff",".webp": return true }
	return false
}
func isDocx(z *zip.Reader) bool { if z==nil{return false}; for _,f:=range z.File {if strings.Contains(f.Name,"word/"){return true}}; return false }
func isPptx(z *zip.Reader) bool { if z==nil{return false}; for _,f:=range z.File {if strings.Contains(f.Name,"ppt/"){return true}}; return false }
func isXlsx(z *zip.Reader) bool { if z==nil{return false}; for _,f:=range z.File {if strings.Contains(f.Name,"xl/"){return true}}; return false }
