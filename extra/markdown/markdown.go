package markdown

import (
	"html/template"
)

// Markdown converts a markdown string to HTML.
// Note: fuego does not protect against malicious content
// sanitation is up the caller of this function.
func Markdown(content string) template.HTML { _ = "STUB: not implemented"; return *new(template.HTML) }

//nolint:gosec // G203 // the caller of this function needs to sanitize their input
