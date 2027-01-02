package docx

import (
	"archive/zip"
	"bytes"
	_ "embed"
	"io"
	"testing"
)

//go:embed testdata/demo.docx
var demoDocx []byte

//go:embed testdata/expected.xml
var expectedContent []byte

func TestNew(t *testing.T) {
	r := bytes.NewReader(demoDocx)
	d := New(r, int64(len(demoDocx)))
	if d == nil {
		t.Fatal("New returned nil")
	}
	if d.Size != int64(len(demoDocx)) {
		t.Errorf("expected size %d, got %d", len(demoDocx), d.Size)
	}
}

func TestLoad(t *testing.T) {
	r := bytes.NewReader(demoDocx)
	d := New(r, int64(len(demoDocx)))

	if err := d.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if d.Text == "" {
		t.Error("expected non-empty text")
	}
	if d.Text != string(expectedContent) {
		t.Errorf("content mismatch:\nwant: %q\ngot:  %q", string(expectedContent), d.Text)
	}
}

func TestLoadInvalidData(t *testing.T) {
	data := []byte("not a real docx")
	r := bytes.NewReader(data)
	d := New(r, int64(len(data)))

	if err := d.Load(); err == nil {
		t.Error("expected error for invalid DOCX data")
	}
}

func TestLoadTitleMetadata(t *testing.T) {
	const coreNamespace = "http://schemas.openxmlformats.org/package/2006/metadata/core-properties"
	const titleNamespace = "http://purl.org/dc/elements/1.1/"
	for _, test := range []struct{ name, path, namespace, want string }{
		{"standard title", "docProps/core.xml", titleNamespace, "Document title"},
		{"nested lookalike", "nested/docProps/core.xml", titleNamespace, ""},
		{"suffix lookalike", "otherdocProps/core.xml", titleNamespace, ""},
		{"foreign title", "docProps/core.xml", "urn:unrelated", ""},
		{"unqualified title", "docProps/core.xml", "", ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			var data bytes.Buffer
			writer := zip.NewWriter(&data)
			original, err := zip.NewReader(bytes.NewReader(demoDocx), int64(len(demoDocx)))
			if err != nil {
				t.Fatal(err)
			}
			for _, file := range original.File {
				if file.Name == "docProps/core.xml" {
					continue
				}
				if err := writer.Copy(file); err != nil {
					t.Fatal(err)
				}
			}
			metadata, err := writer.Create(test.path)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := io.WriteString(metadata, `<cp:coreProperties xmlns:cp="`+coreNamespace+`"><title xmlns="`+test.namespace+`">Document title</title></cp:coreProperties>`); err != nil {
				t.Fatal(err)
			}
			if err := writer.Close(); err != nil {
				t.Fatal(err)
			}
			document := New(bytes.NewReader(data.Bytes()), int64(data.Len()))
			if err := document.Load(); err != nil {
				t.Fatal(err)
			}
			if document.Title != test.want {
				t.Errorf("Title = %q, want %q", document.Title, test.want)
			}
			if document.Text != string(expectedContent) {
				t.Error("metadata changed document content")
			}
		})
	}
}
