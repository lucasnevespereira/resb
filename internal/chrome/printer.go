package chrome

import (
	"context"
	"fmt"
	"math"
	"net"
	"net/http"
	"time"

	"github.com/lucasnevespereira/resb/internal/utils/logger"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
)

const (
	htmlSelector       = "body"
	networkIdleTimeout = 15 * time.Second
	printTimeout       = time.Minute

	paperWidthInches  = 8.3
	paperHeightInches = 11.7
	cssPixelsPerInch  = 96
)

var (
	paperWidthPx  = int64(math.Round(paperWidthInches * cssPixelsPerInch))
	paperHeightPx = int64(math.Round(paperHeightInches * cssPixelsPerInch))
)

// Printer prints HTML to PDF in headless Chrome.
type Printer struct{}

func NewPrinter() *Printer {
	return &Printer{}
}

// Print loads html in a fresh Chrome and prints it to PDF.
func (p *Printer) Print(ctx context.Context, html []byte) ([]byte, error) {
	startedAt := time.Now()

	// The page is served over http rather than file://, so resume content
	// such as an iframe cannot pull local files into the PDF.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("print: listen: %w", err)
	}
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		// Hosts like imgur refuse images when the referrer is a local address.
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Write(html)
	})}
	go srv.Serve(ln)
	defer srv.Close()

	ctx, cancel := context.WithTimeout(ctx, printTimeout)
	defer cancel()
	chromeCtx, cancelCtx := chromedp.NewContext(ctx)
	defer cancelCtx()

	var pdfData []byte
	if err := chromedp.Run(chromeCtx, p.saveURLAsPDF("http://"+ln.Addr().String()+"/", &pdfData)); err != nil {
		return nil, fmt.Errorf("print: %w", err)
	}

	logger.Log.Infof("PDF generated in %f seconds", time.Since(startedAt).Seconds())

	return pdfData, nil
}

func (p *Printer) saveURLAsPDF(url string, pdf *[]byte) chromedp.Tasks {
	return chromedp.Tasks{
		chromedp.Navigate(url),
		chromedp.WaitVisible(htmlSelector, chromedp.ByQuery),
		chromedp.ActionFunc(func(ctx context.Context) error {
			if err := waitForNetworkIdle(ctx, networkIdleTimeout); err != nil {
				if ctx.Err() != nil {
					return err
				}
				logger.Log.Warn(err)
			}
			return nil
		}),
		// The template works out where the page breaks fall itself. That
		// measurement must run under output conditions: some widths depend on
		// vw units, hence on the paper size rather than on the window.
		emulation.SetDeviceMetricsOverride(paperWidthPx, paperHeightPx, 1, false),
		emulation.SetEmulatedMedia().WithMedia("print"),
		chromedp.ActionFunc(func(ctx context.Context) error {
			return chromedp.Evaluate("window.fitSidebar && window.fitSidebar()", nil).Do(ctx)
		}),
		chromedp.ActionFunc(func(ctx context.Context) error {
			data, _, err := page.
				PrintToPDF().
				WithMarginLeft(0).
				WithMarginTop(0).
				WithMarginRight(0).
				WithMarginBottom(0).
				WithPaperWidth(paperWidthInches).
				WithPaperHeight(paperHeightInches).
				WithPrintBackground(true).
				// Tagged PDFs keep the structure screen readers and ATS parsers read.
				WithGenerateTaggedPDF(true).
				Do(ctx)
			if err != nil {
				return fmt.Errorf("print to pdf: %w", err)
			}
			*pdf = data
			return nil
		}),
	}
}

// waitForNetworkIdle waits until the page has had no network activity for
// 500ms, so fonts and icons loaded late still make it into the PDF.
func waitForNetworkIdle(ctx context.Context, timeout time.Duration) error {
	mainFrame := cdp.FrameID(chromedp.FromContext(ctx).Target.TargetID)
	idle := make(chan struct{}, 1)

	chromedp.ListenTarget(ctx, func(ev interface{}) {
		// Iframes fire their own networkIdle, and Chrome can fire it more than
		// once. Only the main frame counts, and repeats are dropped.
		event, ok := ev.(*page.EventLifecycleEvent)
		if !ok || event.Name != "networkIdle" || event.FrameID != mainFrame {
			return
		}
		select {
		case idle <- struct{}{}:
		default:
		}
	})

	select {
	case <-idle:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(timeout):
		return fmt.Errorf("timeout %.0f seconds waiting for network idle", timeout.Seconds())
	}
}
