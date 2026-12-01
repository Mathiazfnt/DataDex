package handlers

import (
	"bytes"
	"fmt"
	"html/template"
	"net/http"
	"path/filepath"
	"strings"
)

// Renderer parses the page and partial templates once and reuses them.
type Renderer struct {
	templates *template.Template
}

// NewRenderer loads HTML templates from the pages and partials directories.
func NewRenderer(templateDir string) (*Renderer, error) {
	partials, err := filepath.Glob(filepath.Join(templateDir, "partials", "*.html"))
	if err != nil {
		return nil, fmt.Errorf("find partial templates: %w", err)
	}

	pages, err := filepath.Glob(filepath.Join(templateDir, "pages", "*.html"))
	if err != nil {
		return nil, fmt.Errorf("find page templates: %w", err)
	}

	files := append(partials, pages...)
	if len(files) == 0 {
		return nil, fmt.Errorf("no HTML templates found in %q", templateDir)
	}

	templates, err := template.ParseFiles(files...)
	if err != nil {
		return nil, fmt.Errorf("parse HTML templates: %w", err)
	}

	return &Renderer{templates: templates}, nil
}

// Render executes the named page template and writes the resulting HTML.
func (renderer *Renderer) Render(w http.ResponseWriter, page string, data any) error {
	if renderer == nil || renderer.templates == nil {
		return fmt.Errorf("template renderer is not initialized")
	}
	if filepath.Base(page) != page || filepath.Ext(page) != ".html" {
		return fmt.Errorf("invalid page template name %q", page)
	}

	tmpl := renderer.templates.Lookup(page)
	if tmpl == nil {
		return fmt.Errorf("page template %q not found", page)
	}
	if tmpl.Tree == nil || tmpl.Tree.Root == nil || strings.TrimSpace(tmpl.Tree.Root.String()) == "" {
		return fmt.Errorf("page template %q is empty", page)
	}

	var output bytes.Buffer
	if err := tmpl.Execute(&output, data); err != nil {
		return fmt.Errorf("execute page template %q: %w", page, err)
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if _, err := output.WriteTo(w); err != nil {
		return fmt.Errorf("write page template %q: %w", page, err)
	}
	return nil
}

// PageHandler renders a template for an HTTP route.
type PageHandler struct {
	renderer *Renderer
	page     string
	data     any
	status   int
}

// NewPageHandler creates a handler for a static page.
func NewPageHandler(renderer *Renderer, page string, data any) http.Handler {
	return &PageHandler{
		renderer: renderer,
		page:     page,
		data:     data,
		status:   http.StatusOK,
	}
}

// NewStatusPageHandler creates a handler that renders a page with an HTTP status.
func NewStatusPageHandler(renderer *Renderer, page string, data any, status int) http.Handler {
	return &PageHandler{
		renderer: renderer,
		page:     page,
		data:     data,
		status:   status,
	}
}

func (handler *PageHandler) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	if handler == nil || handler.renderer == nil {
		http.Error(w, "Page renderer is unavailable", http.StatusInternalServerError)
		return
	}
	if handler.status != 0 {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(handler.status)
	}
	if err := handler.renderer.Render(w, handler.page, handler.data); err != nil {
		http.Error(w, "Unable to render page", http.StatusInternalServerError)
	}
}
