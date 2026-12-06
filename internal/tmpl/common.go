package tmpl

import (
	"fmt"
	"strings"
	"text/template"
)

// render parses text as a template called name and executes it with data.
func render(name, text string, data any) (string, error) {
	parsed, err := template.New(name).Option("missingkey=error").Parse(text)
	if err != nil {
		return "", fmt.Errorf("parse template %s: %w", name, err)
	}

	var rendered strings.Builder

	if err := parsed.Execute(&rendered, data); err != nil {
		return "", fmt.Errorf("render template %s: %w", name, err)
	}

	return rendered.String(), nil
}
