package basicauth

import (
	"net/http"
)

type Config struct {
	Username string
	Password string
	AllowGet bool // Allow GET requests without auth
}

// Basic auth middleware
func New(config Config) func(http.Handler) http.Handler { _ = "STUB: not implemented"; return nil }
