package render

import "testing"

func TestNames(t *testing.T) {
	for name, want := range map[string][2]string{
		"John Doe Rust": {"John", "Doe Rust"},
		"Cher":          {"Cher", ""},
		" Ana Silva ":   {"Ana", "Silva"},
	} {
		if first, last := getFirstName(name), getLastName(name); first != want[0] || last != want[1] {
			t.Errorf("%q: got %q %q, want %q %q", name, first, last, want[0], want[1])
		}
	}
}

func TestTrimURLPrefix(t *testing.T) {
	for in, want := range map[string]string{
		"https://www.linkedin.com/in/x": "linkedin.com/in/x",
		"http://example.com":            "example.com",
		"www.example.com":               "example.com",
		"github.com/x":                  "github.com/x",
	} {
		if got := trimURLPrefix(in); got != want {
			t.Errorf("trimURLPrefix(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestParagraphLineFeedsEscapesText(t *testing.T) {
	if got := paragraphLineFeeds("a <b>\nc"); got != "a &lt;b&gt;</p>\n<p>c" {
		t.Errorf("got %q", got)
	}
}
