package local

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPdfPath(t *testing.T) {
	for _, c := range []struct{ file, name, want string }{
		{"dir/me.json", "", filepath.Join("output", "me.pdf")},
		{"me.json", "cv.pdf", filepath.Join("output", "cv.pdf")},
		{"me.json", "out/cv.pdf", "out/cv.pdf"},
		{"me.json", "/tmp/cv.pdf", "/tmp/cv.pdf"},
		{"me.json", "cv", filepath.Join("output", "cv.pdf")},
		{"me.json", "cv.html", filepath.Join("output", "cv.html.pdf")},
	} {
		if got := pdfPath(c.file, c.name); got != c.want {
			t.Errorf("pdfPath(%q, %q) = %q, want %q", c.file, c.name, got, c.want)
		}
	}
}

func TestInlineLocalImage(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "me.png"), []byte("\x89PNG\r\n\x1a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := inlineLocalImage("me.png", dir)
	if err != nil || !strings.HasPrefix(got, "data:image/png;base64,") {
		t.Errorf("got %q, %v", got, err)
	}
	for _, keep := range []string{"", "https://i.imgur.com/x.jpg", "data:image/png;base64,AA"} {
		if got, _ := inlineLocalImage(keep, dir); got != keep {
			t.Errorf("%q changed to %q", keep, got)
		}
	}
	if _, err := inlineLocalImage("missing.png", dir); err == nil {
		t.Error("want an error for a missing photo")
	}
}
