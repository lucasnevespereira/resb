package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/lucasnevespereira/resb/internal/render"
	"github.com/lucasnevespereira/resb/ui"
)

type fakePrinter struct{}

func (fakePrinter) Print(context.Context, []byte) ([]byte, error) {
	return []byte("%PDF"), nil
}

func postPdf(t *testing.T, body string) *httptest.ResponseRecorder {
	t.Helper()
	renderer, err := render.New(ui.FS, fakePrinter{})
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	Handler(renderer).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/pdf", strings.NewReader(body)))
	return rec
}

func TestPdfReturnsThePdf(t *testing.T) {
	body, err := os.ReadFile("../../examples/example.resume.json")
	if err != nil {
		t.Fatal(err)
	}
	rec := postPdf(t, string(body))

	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "application/pdf" || rec.Body.String() != "%PDF" {
		t.Errorf("got %d %q %q", rec.Code, rec.Header().Get("Content-Type"), rec.Body.String())
	}
}

func TestPdfReportsRenderErrors(t *testing.T) {
	rec := postPdf(t, `{"meta": {"template": "nope"}}`)
	if rec.Code != http.StatusInternalServerError || !strings.Contains(rec.Body.String(), "unknown template") {
		t.Errorf("got %d %s", rec.Code, rec.Body.String())
	}
}

func TestPdfRejectsLargeBodies(t *testing.T) {
	rec := postPdf(t, `{"basics": {"summary": "`+strings.Repeat("a", maxBodyBytes)+`"}}`)
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("got %d %s", rec.Code, rec.Body.String())
	}
}
