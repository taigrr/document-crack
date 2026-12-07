package crack

import (
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestDetectFileTypeShortReads(t *testing.T) {
	tests := []struct {
		name string
		data string
		want FileType
	}{
		{"PDF", "%PDF-1.7", TypePDF},
		{"DOC", "\xd0\xcf\x11\xe0\xa1\xb1\x1a\xe1", TypeDOC},
		{"ZIP", "PK\x03\x04", typeZIP},
		{"text", "hello world", TypeTXT},
		{"short text", "hi", TypeTXT},
		{"truncated PDF", "%PDF", TypeTXT},
		{"truncated DOC", "\xd0\xcf\x11\xe0\xa1\xb1\x1a", TypeTXT},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			readers := map[string]io.Reader{
				"one byte":      iotest.OneByteReader(strings.NewReader(test.data)),
				"data with EOF": iotest.DataErrReader(strings.NewReader(test.data)),
			}
			for name, reader := range readers {
				t.Run(name, func(t *testing.T) {
					got, err := detectFileType(reader)
					if err != nil || got != test.want {
						t.Fatalf("detectFileType = %q, %v; want %q, nil", got, err, test.want)
					}
				})
			}
		})
	}
}

func TestDetectFileTypeHeaderErrors(t *testing.T) {
	for _, data := range []string{"", "x"} {
		_, err := detectFileType(iotest.OneByteReader(strings.NewReader(data)))
		if !errors.Is(err, ErrUnknownFormat) {
			t.Errorf("header %q: got %v; want ErrUnknownFormat", data, err)
		}
	}
	sentinel := errors.New("header read failed")
	for _, prefix := range []string{"", "%PDF-"} {
		reader := io.MultiReader(strings.NewReader(prefix), iotest.ErrReader(sentinel))
		_, err := detectFileType(reader)
		if !errors.Is(err, sentinel) {
			t.Errorf("prefix %q: got %v; want wrapped read error", prefix, err)
		}
	}
}
