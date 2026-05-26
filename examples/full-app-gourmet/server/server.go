package server

import (
	"net/http"

	"github.com/go-fuego/fuego"
	"github.com/go-fuego/fuego/examples/full-app-gourmet/controller"
	"github.com/go-fuego/fuego/examples/full-app-gourmet/views"
)

type Resources struct {
	Views views.Resource
	API   controller.Resource
}

func cache(h http.Handler) http.Handler { _ = "STUB: not implemented"; return *new(http.Handler) }

func (rs Resources) Setup(
	options ...fuego.ServerOption,
) *fuego.Server {
	_ = "STUB: not implemented"
	return nil
}

// Create server with some options

// Register middlewares (functions that will be executed before AND after the controllers, in the order they are registered)
// With fuego, you can use any existing middleware that relies on `net/http`, or create your own

// Register views (controllers that return HTML pages)

// Register API routes (controllers that return JSON)
