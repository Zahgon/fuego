package controller

import "net/http"

func dummyMiddleware(next http.Handler) http.Handler {
	_ = "STUB: not implemented"
	return *new(http.Handler)
}

// do something before

// do something after
