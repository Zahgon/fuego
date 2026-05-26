package fuego

import "net/http"

func DefaultOpenAPIHandler(specURL string) http.Handler {
	_ = "STUB: not implemented"
	return *new(http.Handler)
}

func DefaultOpenAPIHTML(specURL string) string { _ = "STUB: not implemented"; return "" }
