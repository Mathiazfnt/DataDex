package handlers

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRendererRendersHTMLAndEscapesData(t *testing.T) {
	templateDir := t.TempDir()
	pagesDir := filepath.Join(templateDir, "pages")
	partialsDir := filepath.Join(templateDir, "partials")
	if err := os.MkdirAll(pagesDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(partialsDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pagesDir, "home.html"), []byte(`<h1>{{.Title}}</h1>`), 0600); err != nil {
		t.Fatal(err)
	}

	renderer, err := NewRenderer(templateDir)
	if err != nil {
		t.Fatalf("NewRenderer() error = %v", err)
	}

	response := httptest.NewRecorder()
	err = renderer.Render(response, "home.html", struct {
		Title string
	}{Title: `<script>alert("x")</script>`})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	if got := response.Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Errorf("Content-Type = %q, want HTML content type", got)
	}
	if strings.Contains(response.Body.String(), "<script>") {
		t.Errorf("Render() did not escape HTML input: %q", response.Body.String())
	}
	if !strings.Contains(response.Body.String(), "&lt;script&gt;") {
		t.Errorf("Render() output = %q, want escaped HTML", response.Body.String())
	}
}

func TestAboutPagePresentsProjectAndGitHubRepository(t *testing.T) {
	renderer, err := NewRenderer(filepath.Join("..", "templates"))
	if err != nil {
		t.Fatalf("NewRenderer() error = %v", err)
	}

	response := httptest.NewRecorder()
	if err := renderer.Render(response, "about.html", map[string]string{
		"Title":  "À propos",
		"Active": "about",
	}); err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	for _, expected := range []string{
		"À propos de",
		"Les races",
		"Les classes",
		"Les familiers",
		`href="https://github.com/Mathiazfnt/DataDex"`,
		`rel="noopener noreferrer"`,
	} {
		if !strings.Contains(response.Body.String(), expected) {
			t.Errorf("about page does not contain %q", expected)
		}
	}
}

func TestRendererRejectsInvalidOrMissingPage(t *testing.T) {
	templateDir := t.TempDir()
	pagesDir := filepath.Join(templateDir, "pages")
	if err := os.MkdirAll(pagesDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pagesDir, "home.html"), []byte("Home"), 0600); err != nil {
		t.Fatal(err)
	}

	renderer, err := NewRenderer(templateDir)
	if err != nil {
		t.Fatalf("NewRenderer() error = %v", err)
	}

	for _, page := range []string{"../home.html", "missing.html"} {
		response := httptest.NewRecorder()
		if err := renderer.Render(response, page, nil); err == nil {
			t.Errorf("Render(%q) error = nil, want an error", page)
		}
		if response.Body.Len() != 0 {
			t.Errorf("Render(%q) wrote a response despite the error", page)
		}
	}
}

func TestNewRendererReportsMissingTemplates(t *testing.T) {
	if _, err := NewRenderer(t.TempDir()); err == nil {
		t.Fatal("NewRenderer() error = nil, want an error when no templates exist")
	}
}
