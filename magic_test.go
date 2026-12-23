package magic

import (
	"archive/zip"
	"bytes"
	"testing"
)

func TestBinarySignatures(t *testing.T) {
	cases:=[]struct{name string; data []byte; ok bool; fn func([]byte)bool}{
		{"pdf",[]byte("%PDF-1.7\n................................"),true,IsPdf},
		{"ole2",[]byte{0xd0,0xcf,0x11,0xe0,0xa1,0xb1,0x1a,0xe1},true,IsOle2},
		{"rar",[]byte("Rar!\x1a\x07\x00"),true,IsCBR},
		{"rtf",[]byte(`{\rtf1`),true,IsRtf},
		{"djvu",[]byte("AT&TFORM\x00\x00\x00\x00DJVU"),true,IsDjVu},
		{"emf",append(make([]byte,40),[]byte(" EMF")...),true,IsEMF},
	}
	for _,c:=range cases {t.Run(c.name,func(t *testing.T){if got:=c.fn(c.data);got!=c.ok{t.Fatalf("got %v, want %v",got,c.ok)}})}
}
func TestZipAndTextDetection(t *testing.T) {
	var b bytes.Buffer; w:=zip.NewWriter(&b); f,_:=w.Create("mimetype"); _,_=f.Write([]byte("application/vnd.oasis.opendocument.text")); _,_=w.Create("content.xml"); _=w.Close()
	data:=b.Bytes()
	if !IsZip(data)||!IsOdtData(data){t.Fatal("ODT ZIP not detected")}
	if IsOFDData(data){t.Fatal("ODT must not be detected as OFD")}
	if !IsMarkdown([]byte("# Title\n\n## Another")){t.Fatal("Markdown not detected")}
	if !IsText([]byte("hello world")){t.Fatal("text not detected")}
}

func TestPDGZipArchiveRecognition(t *testing.T) {
	var b bytes.Buffer
	w:=zip.NewWriter(&b)
	for name,body:=range map[string]string{"pages/001.pdg":"page","pages/002.jpg":"image","__MACOSX/._003.pdg":"ignored"} {
		f,err:=w.Create(name); if err!=nil {t.Fatal(err)}; if _,err=f.Write([]byte(body));err!=nil{t.Fatal(err)}
	}
	if err:=w.Close();err!=nil{t.Fatal(err)}
	if !IsPDGArchive(b.Bytes()){t.Fatal("PDG ZIP archive not detected")}
}
