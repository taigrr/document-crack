package pptx

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
)

func TestXMLToText(t *testing.T) {
	tests := []struct {
		name      string
		xml       string
		want      string
		wantError bool
	}{
		{name: "nested skipped elements", xml: `<root>before<script>hidden<script>nested</script>hidden</script>after<instrText>field</instrText>end</root>`, want: "beforeafterend"},
		{name: "namespaced breaks and entities", xml: `<a:p xmlns:a="urn:test"><a:t>A &amp; B</a:t><a:br/><a:t>C</a:t><a:tab/><a:t>D</a:t></a:p>`, want: "\nA & B\nC\nD"},
		{name: "malformed content", xml: `<root>partial<text></root>`, wantError: true},
		{name: "unterminated skipped element", xml: `<root>partial<script>hidden`, wantError: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := xmlToText(strings.NewReader(test.xml), []string{"br", "p", "tab"}, []string{"instrText", "script"}, true)
			if (err != nil) != test.wantError {
				t.Fatalf("xmlToText error = %v, want error %v", err, test.wantError)
			}
			if got != test.want {
				t.Fatalf("text = %q, want %q", got, test.want)
			}
		})
	}
}

type failingReader struct{ err error }

func (reader failingReader) Read([]byte) (int, error) { return 0, reader.err }

func TestXMLToTextReadError(t *testing.T) {
	readError := errors.New("slide read failure")
	reader := io.MultiReader(strings.NewReader(`<root>partial`), failingReader{err: readError})
	got, err := xmlToText(reader, nil, nil, true)
	if !errors.Is(err, readError) {
		t.Fatalf("error = %v, want %v", err, readError)
	}
	if got != "" {
		t.Fatalf("returned partial text on failure: %q", got)
	}
}

func TestLoadContentTypeOrder(t *testing.T) {
	var archive bytes.Buffer
	writer := zip.NewWriter(&archive)
	// ZIP order deliberately differs from the content-type declaration order.
	entries := []struct{ name, body string }{
		{"ppt/slides/slide1.xml", `<p><t>First</t></p>`},
		{"ppt/slides/slide2.xml", `<p><t>Second</t></p>`},
		{"ppt/diagrams/data1.xml", `<p><t>Diagram</t></p>`},
		{"ppt/theme/theme1.xml", `<p><t>Not slide text</t></p>`},
		{"[Content_Types].xml", `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
<Override PartName="/ppt/slides/slide2.xml" ContentType="application/vnd.openxmlformats-officedocument.presentationml.slide+xml"/>
<Override PartName="/ppt/slides/missing.xml" ContentType="application/vnd.openxmlformats-officedocument.presentationml.slide+xml"/>
<Override PartName="/ppt/theme/theme1.xml" ContentType="application/vnd.openxmlformats-officedocument.theme+xml"/>
<Override PartName="ppt/slides/slide1.xml" ContentType="application/vnd.openxmlformats-officedocument.presentationml.slide+xml"/>
<Override PartName="/ppt/diagrams/data1.xml" ContentType="application/vnd.openxmlformats-officedocument.drawingml.diagramData+xml"/>
</Types>`},
	}
	for _, entry := range entries {
		file, err := writer.Create(entry.name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(file, entry.body); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	document := New(bytes.NewReader(archive.Bytes()), int64(archive.Len()))
	if err := document.Load(); err != nil {
		t.Fatal(err)
	}
	const want = "Second\n\nFirst\n\nDiagram"
	if document.Text != want {
		t.Fatalf("text = %q, want %q", document.Text, want)
	}
}
