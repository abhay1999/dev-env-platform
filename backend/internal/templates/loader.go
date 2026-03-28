package templates

import (
	"embed"
	"fmt"
	"io/fs"
	"path/filepath"

	"gopkg.in/yaml.v3"

	"github.com/abhaychaurasiya/devctl-backend/internal/models"
)

// templatesFS embeds the templates directory at compile time.
// The path is relative to the backend module root.
//
//go:embed all:templates
var templatesFS embed.FS

// Loader provides access to template definitions.
type Loader struct {
	fs embed.FS
}

// NewLoader creates a new template Loader.
func NewLoader() *Loader {
	return &Loader{fs: templatesFS}
}

// ListTemplates returns all available template metadata.
func (l *Loader) ListTemplates() ([]models.Template, error) {
	entries, err := l.fs.ReadDir("templates")
	if err != nil {
		return nil, fmt.Errorf("failed to read templates directory: %w", err)
	}

	var templates []models.Template
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		tmpl, err := l.LoadTemplate(entry.Name())
		if err != nil {
			continue // skip invalid templates
		}
		templates = append(templates, *tmpl)
	}
	return templates, nil
}

// LoadTemplate reads the template.yaml metadata for the given template name.
func (l *Loader) LoadTemplate(name string) (*models.Template, error) {
	data, err := l.fs.ReadFile(filepath.Join("templates", name, "template.yaml"))
	if err != nil {
		return nil, fmt.Errorf("template %q not found: %w", name, err)
	}

	var tmpl models.Template
	if err := yaml.Unmarshal(data, &tmpl); err != nil {
		return nil, fmt.Errorf("failed to parse template %q: %w", name, err)
	}
	return &tmpl, nil
}

// TemplateExists reports whether a template with the given name is available.
func (l *Loader) TemplateExists(name string) bool {
	_, err := l.fs.ReadDir(filepath.Join("templates", name))
	return err == nil
}

// ReadFile reads a file from the embedded templates filesystem.
func (l *Loader) ReadFile(path string) ([]byte, error) {
	return l.fs.ReadFile(path)
}

// WalkTemplate iterates over all files in a template directory.
func (l *Loader) WalkTemplate(name string, fn func(path string, data []byte) error) error {
	root := filepath.Join("templates", name)
	return fs.WalkDir(l.fs, root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := l.fs.ReadFile(path)
		if err != nil {
			return err
		}
		return fn(path, data)
	})
}
