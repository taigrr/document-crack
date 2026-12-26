package odt

import (
	"archive/zip"
	"bytes"
	_ "embed"
	"testing"
)

//go:embed testdata/demo.odt
var demoOdt []byte

func TestNew(t *testing.T) {
	r := bytes.NewReader(demoOdt)
	d := New(r, int64(len(demoOdt)))
	if d == nil {
		t.Fatal("New returned nil")
	}
	if d.Size != int64(len(demoOdt)) {
		t.Errorf("expected size %d, got %d", len(demoOdt), d.Size)
	}
}

func TestLoad(t *testing.T) {
	r := bytes.NewReader(demoOdt)
	d := New(r, int64(len(demoOdt)))

	if err := d.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if d.Text == "" {
		t.Error("expected non-empty text")
	}

	expected := "This is a word document.\n\nThis is a link."
	if d.Text != expected {
		t.Errorf("content mismatch:\nwant: %q\ngot:  %q", expected, d.Text)
	}
}

func TestLoadInvalidData(t *testing.T) {
	data := []byte("not a real odt file")
	r := bytes.NewReader(data)
	d := New(r, int64(len(data)))

	if err := d.Load(); err == nil {
		t.Error("expected error for invalid ODT data")
	}
}

func TestLoadTextWhitespace(t *testing.T) {
	for _, test := range []struct{ name, body, want string }{
		{"tab", "left<text:tab/>right", "left\tright"},
		{"line break", "first<text:line-break/>second", "first\nsecond"},
		{"combined", "a<text:tab/>b<text:line-break/><text:span>c</text:span>", "a\tb\nc"},
		{"foreign namespace", "a<other:tab/><other:line-break/>b", "ab"},
	} {
		t.Run(test.name, func(t *testing.T) {
			var archive bytes.Buffer
			writer := zip.NewWriter(&archive)
			content, err := writer.Create("content.xml")
			if err != nil {
				t.Fatal(err)
			}
			_, err = content.Write([]byte(`<office:document-content xmlns:office="urn:oasis:names:tc:opendocument:xmlns:office:1.0" xmlns:text="urn:oasis:names:tc:opendocument:xmlns:text:1.0" xmlns:other="urn:example:other"><text:p>` + test.body + `</text:p></office:document-content>`))
			if err != nil {
				t.Fatal(err)
			}
			if err := writer.Close(); err != nil {
				t.Fatal(err)
			}
			document := New(bytes.NewReader(archive.Bytes()), int64(archive.Len()))
			if err := document.Load(); err != nil {
				t.Fatal(err)
			}
			if document.Text != test.want {
				t.Fatalf("text = %q, want %q", document.Text, test.want)
			}
		})
	}
}
