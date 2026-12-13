package render

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"path"
	"reflect"
	"strings"

	"github.com/lucasnevespereira/resb/internal/models"
)

const DefaultTheme = "classic"

// ErrUnknownTemplate means the resume asks for a template that does not exist.
var ErrUnknownTemplate = errors.New("unknown template")

// Printer turns a rendered HTML page into PDF bytes.
type Printer interface {
	Print(ctx context.Context, html []byte) ([]byte, error)
}

type Renderer struct {
	themes  fs.FS
	labels  map[string]map[string]string
	printer Printer
}

// New reads themes from templates/ and labels from locales/ inside ui.
func New(ui fs.FS, printer Printer) (*Renderer, error) {
	labels, err := loadLabels(ui)
	if err != nil {
		return nil, err
	}
	themes, err := fs.Sub(ui, "templates")
	if err != nil {
		return nil, err
	}
	return &Renderer{themes: themes, labels: labels, printer: printer}, nil
}

// page is what themes see. It has the resume fields at the root, plus Labels.
type page struct {
	models.Resume
	Labels map[string]string
}

func (r *Renderer) HTML(resume models.Resume) ([]byte, error) {
	name := ThemeName(resume)
	t, err := r.theme(name)
	if err != nil {
		return nil, err
	}
	return r.execute(t, name, resume)
}

// Hidden lists the sections and basics fields that hold data the template
// does not show: removing one leaves the page exactly as it was.
func (r *Renderer) Hidden(resume models.Resume) ([]string, error) {
	name := ThemeName(resume)
	t, err := r.theme(name)
	if err != nil {
		return nil, err
	}
	full, err := r.execute(t, name, resume)
	if err != nil {
		return nil, err
	}

	var hidden []string
	check := func(path string, field reflect.Value) error {
		if field.IsZero() {
			return nil
		}
		saved := reflect.ValueOf(field.Interface())
		field.SetZero()
		page, err := r.execute(t, name, resume)
		field.Set(saved)
		if err != nil {
			return err
		}
		if bytes.Equal(page, full) {
			hidden = append(hidden, path)
		}
		return nil
	}

	v := reflect.ValueOf(&resume).Elem()
	for f, field := range v.Fields() {
		key := jsonName(f)
		if key == "meta" {
			continue
		}
		if key != "basics" {
			if err := check(key, field); err != nil {
				return nil, err
			}
			continue
		}
		for bf, bfield := range field.Fields() {
			if err := check("basics."+jsonName(bf), bfield); err != nil {
				return nil, err
			}
		}
	}
	return hidden, nil
}

func (r *Renderer) execute(t *template.Template, name string, resume models.Resume) ([]byte, error) {
	resume.ApplyJSONResumeKeys()
	var buf bytes.Buffer
	if err := t.Execute(&buf, page{Resume: resume, Labels: r.labelsFor(resume.Meta.Lang)}); err != nil {
		return nil, fmt.Errorf("render %s: %w", name, err)
	}
	return buf.Bytes(), nil
}

// ThemeName is the template a resume asks for, or the default one.
func ThemeName(resume models.Resume) string {
	if resume.Meta.Template == "" {
		return DefaultTheme
	}
	return resume.Meta.Template
}

func jsonName(f reflect.StructField) string {
	name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
	return name
}

func (r *Renderer) PDF(ctx context.Context, resume models.Resume) ([]byte, error) {
	html, err := r.HTML(resume)
	if err != nil {
		return nil, err
	}
	return r.printer.Print(ctx, html)
}

func (r *Renderer) theme(name string) (*template.Template, error) {
	// The name comes from request data, so it must stay a single directory.
	if strings.ContainsAny(name, `/\*?[`) || name == "." || name == ".." {
		return nil, fmt.Errorf("%w %q", ErrUnknownTemplate, name)
	}
	files, err := fs.Glob(r.themes, name+"/*")
	if err != nil || len(files) == 0 {
		return nil, fmt.Errorf("%w %q", ErrUnknownTemplate, name)
	}

	// Themes name their root file _<theme> so it sorts first and is the one executed.
	t := template.New(path.Base(files[0])).Funcs(funcs).Option("missingkey=error")
	t, err = t.ParseFS(r.themes, files...)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", name, err)
	}
	return t, nil
}
