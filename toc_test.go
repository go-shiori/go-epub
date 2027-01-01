package epub

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"io/fs"
	"testing"
)

func TestNCXIdentifier(t *testing.T) {
	previous := filesystem
	t.Cleanup(func() { filesystem = previous })
	if err := Use(OsFS); err != nil {
		t.Fatal(err)
	}

	e, err := NewEpub(testEpubTitle)
	if err != nil {
		t.Fatal(err)
	}
	e.SetIdentifier(testEpubIdentifier)
	if _, err := e.AddSection(testSectionBody, testSectionTitle, "", ""); err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	if _, err := e.WriteTo(&buf); err != nil {
		t.Fatal(err)
	}
	book, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatal(err)
	}
	readXML := func(name string, dst any) {
		t.Helper()
		data, err := fs.ReadFile(book, name)
		if err != nil {
			t.Fatal(err)
		}
		if err := xml.Unmarshal(data, dst); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}

	var opf struct {
		Identifier string `xml:"metadata>identifier"`
	}
	var ncx struct {
		Meta []tocNcxMeta `xml:"head>meta"`
	}
	readXML("EPUB/package.opf", &opf)
	readXML("EPUB/toc.ncx", &ncx)
	if opf.Identifier != testEpubIdentifier {
		t.Fatalf("package identifier = %q, want %q", opf.Identifier, testEpubIdentifier)
	}
	var uids []string
	for _, meta := range ncx.Meta {
		if meta.Name == "dtb:uid" {
			uids = append(uids, meta.Content)
		}
	}
	if len(uids) != 1 || uids[0] != opf.Identifier {
		t.Errorf("NCX metadata = %+v, want one dtb:uid matching %q", ncx.Meta, opf.Identifier)
	}
}
