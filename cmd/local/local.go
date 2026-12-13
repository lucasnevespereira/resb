package local

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	iofs "io/fs"
	"log"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/lucasnevespereira/resb/internal/chrome"
	"github.com/lucasnevespereira/resb/internal/models"
	"github.com/lucasnevespereira/resb/internal/render"
	"github.com/lucasnevespereira/resb/ui"
)

const outputDir = "output"

var (
	resumeFile, uiDir, outputName, template, lang string
	watch                                         bool
)

func init() {
	f := localCmd.Flags()
	f.StringVarP(&resumeFile, "file", "f", "", "Resume data file")
	f.StringVarP(&outputName, "name", "n", "", "Output PDF name, or a path like ~/cv.pdf (default: output/<file>.pdf)")
	f.StringVarP(&uiDir, "ui", "u", "", "Directory with your own templates/ and locales/ (default: built in)")
	f.StringVarP(&template, "template", "t", "", "Template to use, overrides meta.template")
	f.StringVarP(&lang, "lang", "l", "", "Language of the labels, overrides meta.lang")
	f.BoolVarP(&watch, "watch", "w", false, "Rebuild when the resume or the --ui folder changes")
	if err := localCmd.MarkFlagRequired("file"); err != nil {
		panic(err)
	}
}

var localCmd = &cobra.Command{
	Use:   "local",
	Short: "Generates output locally",
	RunE: func(cmd *cobra.Command, args []string) error {
		if uiDir != "" {
			if info, err := os.Stat(uiDir); err != nil || !info.IsDir() {
				return fmt.Errorf("--ui %s is not a directory", uiDir)
			}
		}
		pdfPath := pdfPath(resumeFile, outputName)
		printer := chrome.NewPrinter()

		if err := build(cmd.Context(), printer, pdfPath); err != nil && !watch {
			return err
		} else if err != nil {
			log.Printf("error: %v", err)
		}
		if !watch {
			return nil
		}

		log.Print("Watching for changes, Ctrl+C to stop")
		last := lastChange(resumeFile, uiDir)
		for range time.Tick(500 * time.Millisecond) {
			if changed := lastChange(resumeFile, uiDir); changed.After(last) {
				last = changed
				if err := build(cmd.Context(), printer, pdfPath); err != nil {
					log.Printf("error: %v", err)
				}
			}
		}
		return nil
	},
}

func Cmd() *cobra.Command {
	return localCmd
}

// pdfPath keeps a name with a directory as given and puts a bare name in output/.
// It always ends in .pdf, so the HTML written next to it never has the same name.
func pdfPath(resumeFile, name string) string {
	if name == "" {
		base := strings.TrimSuffix(filepath.Base(resumeFile), filepath.Ext(resumeFile))
		return filepath.Join(outputDir, base+".pdf")
	}
	if !strings.EqualFold(filepath.Ext(name), ".pdf") {
		name += ".pdf"
	}
	if filepath.Dir(name) == "." {
		return filepath.Join(outputDir, name)
	}
	return name
}

func build(ctx context.Context, printer *chrome.Printer, pdfPath string) error {
	start := time.Now()
	data, err := os.ReadFile(resumeFile)
	if err != nil {
		return err
	}
	unknown, err := models.UnknownKeys(data)
	if err != nil {
		return fmt.Errorf("%s: %w", resumeFile, err)
	}
	for _, key := range unknown {
		log.Printf("warning: ignoring %s", key)
	}

	var resume models.Resume
	if err := json.Unmarshal(data, &resume); err != nil {
		return fmt.Errorf("%s: %w", resumeFile, err)
	}
	if template != "" {
		resume.Meta.Template = template
	}
	if lang != "" {
		resume.Meta.Lang = lang
	}
	resume.Basics.Image, err = inlineLocalImage(resume.Basics.Image, filepath.Dir(resumeFile))
	if err != nil {
		return err
	}

	var uiFS iofs.FS = ui.FS
	if uiDir != "" {
		uiFS = os.DirFS(uiDir)
	}
	// A new renderer per build, so --watch picks up edited locales too.
	renderer, err := render.New(uiFS, printer)
	if err != nil {
		return err
	}
	html, err := renderer.HTML(resume)
	if err != nil {
		return err
	}
	hidden, err := renderer.Hidden(resume)
	if err != nil {
		return err
	}
	for _, field := range hidden {
		log.Printf("warning: template %s does not show %s", render.ThemeName(resume), field)
	}
	if err := os.MkdirAll(filepath.Dir(pdfPath), 0o755); err != nil {
		return err
	}
	htmlPath := strings.TrimSuffix(pdfPath, filepath.Ext(pdfPath)) + ".html"
	if err := os.WriteFile(htmlPath, html, 0o644); err != nil {
		return err
	}
	pdf, err := printer.Print(ctx, html)
	if err != nil {
		return err
	}
	if err := os.WriteFile(pdfPath, pdf, 0o644); err != nil {
		return err
	}
	log.Printf("Wrote %s and %s in %.1fs", pdfPath, htmlPath, time.Since(start).Seconds())
	return nil
}

// inlineLocalImage turns a photo path, relative to the resume file, into a
// data URI. The page is printed from an http origin that cannot read files.
func inlineLocalImage(image, baseDir string) (string, error) {
	if image == "" || strings.HasPrefix(image, "data:") ||
		strings.HasPrefix(image, "http://") || strings.HasPrefix(image, "https://") {
		return image, nil
	}
	path := strings.TrimPrefix(image, "file://")
	if !filepath.IsAbs(path) {
		path = filepath.Join(baseDir, path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("basics.image: %w", err)
	}
	mimeType := mime.TypeByExtension(filepath.Ext(path))
	if mimeType == "" {
		mimeType = http.DetectContentType(data)
	}
	return "data:" + mimeType + ";base64," + base64.StdEncoding.EncodeToString(data), nil
}

// lastChange is the newest modification time among paths and their contents.
func lastChange(paths ...string) time.Time {
	var newest time.Time
	for _, p := range paths {
		if p == "" {
			continue
		}
		filepath.WalkDir(p, func(_ string, d iofs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if info, err := d.Info(); err == nil && info.ModTime().After(newest) {
				newest = info.ModTime()
			}
			return nil
		})
	}
	return newest
}
