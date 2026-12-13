package render

import (
	"bytes"
	"encoding/json"
	"html"
	"io/fs"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/lucasnevespereira/resb/internal/models"
	"github.com/lucasnevespereira/resb/ui"
)

func newTestRenderer(t *testing.T) *Renderer {
	t.Helper()
	r, err := New(ui.FS, nil)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func exampleResume(t *testing.T) models.Resume {
	t.Helper()
	data, err := os.ReadFile("../../examples/example.resume.json")
	if err != nil {
		t.Fatal(err)
	}
	var resume models.Resume
	if err := json.Unmarshal(data, &resume); err != nil {
		t.Fatal(err)
	}
	return resume
}

func TestEveryThemeRendersTheExample(t *testing.T) {
	r := newTestRenderer(t)
	themes, err := fs.ReadDir(ui.FS, "templates")
	if err != nil {
		t.Fatal(err)
	}

	for _, theme := range themes {
		for _, lang := range []string{"en", "fr"} {
			t.Run(theme.Name()+"/"+lang, func(t *testing.T) {
				resume := exampleResume(t)
				resume.Meta.Template = theme.Name()
				resume.Meta.Lang = lang

				html, err := r.HTML(resume)
				if err != nil {
					t.Fatal(err)
				}
				if !bytes.Contains(html, []byte("John Doe")) {
					t.Error("rendered page is missing the resume name")
				}
			})
		}
	}
}

func TestLabelsFollowTheResumeLanguage(t *testing.T) {
	r := newTestRenderer(t)
	resume := exampleResume(t)
	resume.Meta.Template = "stackoverflow"

	for lang, want := range map[string]string{"fr": "Formation", "fr_FR": "Formation", "fr-FR": "Formation", "de": "Education", "": "Education"} {
		resume.Meta.Lang = lang
		html, err := r.HTML(resume)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Contains(html, []byte(want)) {
			t.Errorf("lang %q: want label %q", lang, want)
		}
	}
}

func TestUnknownTemplateIsAnError(t *testing.T) {
	r := newTestRenderer(t)
	resume := exampleResume(t)

	for _, name := range []string{"nope", "..", "../locales", "classic/..", "*"} {
		resume.Meta.Template = name
		if _, err := r.HTML(resume); err == nil || !strings.Contains(err.Error(), "unknown template") {
			t.Errorf("template %q: want unknown template error, got %v", name, err)
		}
	}
}

func TestDatesFollowTheSameLanguageAsLabels(t *testing.T) {
	for _, lang := range []string{"fr", "fr_FR", "fr-FR"} {
		if got := formatDate("January 2006", "2020-01-15", lang); got != "janvier 2020" {
			t.Errorf("lang %q: got %q, want janvier 2020", lang, got)
		}
	}
}

var (
	hiddenBlocks = regexp.MustCompile(`(?s)<(head|style|script)\b.*?</(head|style|script)>`)
	inlineTags   = regexp.MustCompile(`</?(span|a|strong|b|em|small|i)\b[^>]*>`)
	blockTags    = regexp.MustCompile(`<[^>]+>`)
	spaces       = regexp.MustCompile(`\s+`)
	// A separator left at either end of a line means a field next to it was empty.
	danglingSeparator = regexp.MustCompile(`^[|,/-](\s|$)|\s[|,/-]$|^,|,$`)
)

// visibleLines returns the page text one block element per line.
func visibleLines(page []byte) []string {
	s := hiddenBlocks.ReplaceAllString(string(page), "")
	s = spaces.ReplaceAllString(inlineTags.ReplaceAllString(s, ""), " ")
	s = html.UnescapeString(blockTags.ReplaceAllString(s, "\n"))
	var lines []string
	for line := range strings.SplitSeq(s, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

func TestEveryThemeHandlesMissingFields(t *testing.T) {
	r := newTestRenderer(t)
	themes, err := fs.ReadDir(ui.FS, "templates")
	if err != nil {
		t.Fatal(err)
	}
	sparse := `{
		"basics": {"name": "Ada"},
		"work": [{"name": "Acme", "position": "Eng", "startDate": "2020-01"}, {"position": "Intern"}],
		"volunteer": [{"organization": "Red Cross"}],
		"projects": [{"name": "x"}],
		"education": [{"institution": "MIT"}, {"area": "Physics"}]
	}`

	for _, theme := range themes {
		t.Run(theme.Name()+"/empty", func(t *testing.T) {
			page, err := r.HTML(models.Resume{Meta: models.Meta{Template: theme.Name()}})
			if err != nil {
				t.Fatal(err)
			}
			if lines := visibleLines(page); len(lines) > 0 {
				t.Errorf("an empty resume shows %q", lines)
			}
		})
		t.Run(theme.Name()+"/sparse", func(t *testing.T) {
			var resume models.Resume
			if err := json.Unmarshal([]byte(sparse), &resume); err != nil {
				t.Fatal(err)
			}
			resume.Meta.Template = theme.Name()
			page, err := r.HTML(resume)
			if err != nil {
				t.Fatal(err)
			}
			for _, line := range visibleLines(page) {
				if danglingSeparator.MatchString(line) || line == "Since" || line == "- Current" {
					t.Errorf("dangling text %q", line)
				}
			}
		})
	}
}

func TestMissingLabelsFallBackToEnglish(t *testing.T) {
	fsys := fstest.MapFS{
		"locales/en.json":       {Data: []byte(`{"Education": "Education"}`)},
		"locales/de.json":       {Data: []byte(`{}`)},
		"templates/t/_t.gohtml": {Data: []byte(`{{.Labels.Education}}`)},
	}
	r, err := New(fsys, nil)
	if err != nil {
		t.Fatal(err)
	}
	page, err := r.HTML(models.Resume{Meta: models.Meta{Template: "t", Lang: "de"}})
	if err != nil || string(page) != "Education" {
		t.Errorf("got %q, %v", page, err)
	}
}

func TestHiddenListsDataTheTemplateDoesNotShow(t *testing.T) {
	r := newTestRenderer(t)
	resume := models.Resume{
		Basics:    models.Basics{Name: "Ada"},
		Work:      []models.Work{{Company: "Acme"}},
		Volunteer: []models.Volunteer{{Organization: "Red Cross"}},
		Meta:      models.Meta{Template: "figacy"},
	}
	hidden, err := r.Hidden(resume)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"volunteer"}; !slices.Equal(hidden, want) {
		t.Errorf("got %q, want %q", hidden, want)
	}
	if resume.Volunteer == nil {
		t.Error("Hidden changed the resume it was given")
	}
}
