package media

import (
	"archive/zip"
	"bytes"
	"testing"
)

func TestArchiveSafety(t *testing.T) {
	for _, name := range []string{"../word/document.xml", "/word/document.xml", "word/../word/document.xml"} {
		var b bytes.Buffer
		z := zip.NewWriter(&b)
		f, _ := z.Create(name)
		f.Write([]byte("x"))
		z.Close()
		if ValidateArchive(b.Bytes(), ".docx") == nil {
			t.Fatalf("unsafe path accepted %s", name)
		}
	}
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	f, _ := z.Create("word/document.xml")
	f.Write([]byte("<document/>"))
	z.Close()
	if e := ValidateArchive(b.Bytes(), ".docx"); e != nil {
		t.Fatal(e)
	}
	if ValidateArchive(b.Bytes(), ".epub") == nil {
		t.Fatal("DOCX accepted as EPUB")
	}
}

func TestArchiveRejectsOversizedExpansion(t *testing.T) {
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	f, _ := z.Create("word/document.xml")
	f.Write(bytes.Repeat([]byte("a"), 31<<20))
	z.Close()
	if ValidateArchive(b.Bytes(), ".docx") == nil {
		t.Fatal("archive expansion limit bypassed")
	}
}
