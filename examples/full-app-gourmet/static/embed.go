package static

import (
	"embed"
	"net/http"
)

//go:embed *
var StaticFiles embed.FS

// Handler returns a http.Handler that will serve files from
// the given file system.
func Handler() http.Handler { _ = "STUB: not implemented"; return *new(http.Handler) }
