package chrome

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// These tests start a real Chrome. They are skipped with -short or when Chrome is missing.
func TestPrintPageWithIframes(t *testing.T) {
	if testing.Short() {
		t.Skip("needs Chrome")
	}
	html := []byte(`<html><body><h1>Resume</h1>
<iframe srcdoc="<p>one</p>"></iframe><iframe srcdoc="<p>two</p>"></iframe>
</body></html>`)

	// Iframes fire their own networkIdle. This used to close a closed channel
	// and crash the process.
	pdf, err := NewPrinter().Print(context.Background(), html)
	if err != nil && strings.Contains(err.Error(), "executable file not found") {
		t.Skip("Chrome not installed")
	}
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(pdf, []byte("%PDF")) {
		t.Errorf("not a PDF (%d bytes)", len(pdf))
	}
}

// Icon kits and web fonts are often fetched by a script after the load
// event. The print has to wait for them, not just for the HTML.
func TestPrintWaitsForLateSlowAssets(t *testing.T) {
	if testing.Short() {
		t.Skip("needs Chrome")
	}
	const delay = 2 * time.Second
	var served atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(delay)
		w.Header().Set("Content-Type", "image/svg+xml")
		fmt.Fprint(w, `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10"/>`)
		served.Store(time.Now().UnixNano())
	}))
	defer srv.Close()

	html := fmt.Sprintf(`<html><body>x<script>
window.addEventListener("load", () => setTimeout(() => {
  const img = new Image(); img.src = %q; document.body.appendChild(img);
}, 100));
</script></body></html>`, srv.URL+"/icon.svg")

	if _, err := NewPrinter().Print(context.Background(), []byte(html)); err != nil {
		t.Fatal(err)
	}
	printed := time.Now().UnixNano()
	if served.Load() == 0 || served.Load() > printed {
		t.Error("printed before the late asset arrived")
	}
}

// Resume text can carry raw HTML. It must not be able to load local files.
func TestPrintCannotLoadLocalFiles(t *testing.T) {
	if testing.Short() {
		t.Skip("needs Chrome")
	}
	local := filepath.Join(t.TempDir(), "local.svg")
	if err := os.WriteFile(local, []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10"/>`), 0o644); err != nil {
		t.Fatal(err)
	}
	var leaked atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		leaked.Store(true)
	}))
	defer srv.Close()

	html := fmt.Sprintf(`<html><body><img src="file://%s" onload="fetch('%s')"></body></html>`, local, srv.URL)
	if _, err := NewPrinter().Print(context.Background(), []byte(html)); err != nil {
		t.Fatal(err)
	}
	if leaked.Load() {
		t.Error("the page loaded a local file")
	}
}

// Image hosts like imgur answer 403 when the referrer is a local address.
func TestPrintSendsNoReferrer(t *testing.T) {
	if testing.Short() {
		t.Skip("needs Chrome")
	}
	var referer atomic.Value
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		referer.Store(r.Referer())
		w.Header().Set("Content-Type", "image/svg+xml")
		fmt.Fprint(w, `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10"/>`)
	}))
	defer srv.Close()

	html := fmt.Sprintf(`<html><body><img src="%s/me.svg"></body></html>`, srv.URL)
	if _, err := NewPrinter().Print(context.Background(), []byte(html)); err != nil {
		t.Fatal(err)
	}
	if got, _ := referer.Load().(string); got != "" {
		t.Errorf("image request sent referrer %q", got)
	}
}

// A missing photo used to leave no trace: the PDF just came out without it.
func TestPrintWarnsAboutFailedAssets(t *testing.T) {
	if testing.Short() {
		t.Skip("needs Chrome")
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	defer srv.Close()

	var logs bytes.Buffer
	log.SetOutput(&logs)
	html := fmt.Sprintf(`<html><body><img src="%s/me.jpg"></body></html>`, srv.URL)
	_, err := NewPrinter().Print(context.Background(), []byte(html))
	log.SetOutput(os.Stderr)
	if err != nil {
		t.Fatal(err)
	}
	if want := srv.URL + "/me.jpg returned 403"; !strings.Contains(logs.String(), want) {
		t.Errorf("logs %q, want %q", logs.String(), want)
	}
}
