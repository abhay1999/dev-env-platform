package templates

import (
	"bytes"
	"fmt"
	"strings"
	"text/template"
	"time"
)

// TemplateVars holds values injected into all .yaml.tmpl files.
type TemplateVars struct {
	Username    string
	Namespace   string // dev-<username>
	EnvName     string // <username>-<template>
	Template    string // mern, react, go-api
	TTL         string // RFC3339 expiry timestamp
	IngressHost string // <username>-<template>.dev.local
}

// Renderer renders Go text/template files with TemplateVars.
type Renderer struct {
	loader *Loader
}

// NewRenderer creates a new Renderer backed by the given Loader.
func NewRenderer(loader *Loader) *Renderer {
	return &Renderer{loader: loader}
}

// BuildVars constructs TemplateVars from user input.
func BuildVars(username, templateName, ttl string) (TemplateVars, error) {
	dur, err := time.ParseDuration(ttl)
	if err != nil {
		return TemplateVars{}, fmt.Errorf("invalid TTL %q: %w", ttl, err)
	}

	expiresAt := time.Now().Add(dur).UTC().Format(time.RFC3339)
	return TemplateVars{
		Username:    username,
		Namespace:   "dev-" + username,
		EnvName:     username + "-" + templateName,
		Template:    templateName,
		TTL:         expiresAt,
		IngressHost: username + "-" + templateName + ".dev.local",
	}, nil
}

// RenderFile renders a single .yaml.tmpl file with the given vars.
func (r *Renderer) RenderFile(path string, vars TemplateVars) ([]byte, error) {
	data, err := r.loader.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read template file %q: %w", path, err)
	}

	tmpl, err := template.New(path).Parse(string(data))
	if err != nil {
		return nil, fmt.Errorf("failed to parse template %q: %w", path, err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, vars); err != nil {
		return nil, fmt.Errorf("failed to render template %q: %w", path, err)
	}
	return buf.Bytes(), nil
}

// RenderTemplate renders all .yaml.tmpl files for a template into a map[path]renderedYAML.
func (r *Renderer) RenderTemplate(templateName string, vars TemplateVars) (map[string][]byte, error) {
	rendered := make(map[string][]byte)

	err := r.loader.WalkTemplate(templateName, func(path string, data []byte) error {
		if !strings.HasSuffix(path, ".tmpl") {
			return nil // skip non-template files (e.g. template.yaml)
		}

		tmpl, err := template.New(path).Parse(string(data))
		if err != nil {
			return fmt.Errorf("parse error in %q: %w", path, err)
		}

		var buf bytes.Buffer
		if err := tmpl.Execute(&buf, vars); err != nil {
			return fmt.Errorf("render error in %q: %w", path, err)
		}

		rendered[path] = buf.Bytes()
		return nil
	})

	if err != nil {
		return nil, err
	}
	return rendered, nil
}
