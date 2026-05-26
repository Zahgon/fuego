package fuegomux

import (
	"net/http"
	"regexp"

	"github.com/gorilla/mux"

	"github.com/go-fuego/fuego"
)

// pathRegex matches gorilla/mux path params with regex constraints: {name:pattern}
var pathRegex = regexp.MustCompile(`\{([a-zA-Z_][a-zA-Z0-9_]*):([^}]+)\}`)

// muxToFuegoRoute strips regex constraints from gorilla/mux paths.
// {id:[0-9]+} -> {id}
func muxToFuegoRoute(path string) string { _ = "STUB: not implemented"; return "" }

// MuxRouter is the interface that gorilla/mux routers must satisfy.
// Both *mux.Router and subrouters from PathPrefix().Subrouter() satisfy this.
type MuxRouter interface {
	HandleFunc(path string, f func(http.ResponseWriter, *http.Request)) *mux.Route
}

// OpenAPIHandler implements fuego.OpenAPIServable for gorilla/mux routers.
type OpenAPIHandler struct {
	Router MuxRouter
}

func (o *OpenAPIHandler) SpecHandler(e *fuego.Engine) { _ = "STUB: not implemented"; return }

func (o *OpenAPIHandler) UIHandler(e *fuego.Engine) { _ = "STUB: not implemented"; return }

// --- Native mux handler registration (Level 1 & 2) ---

func AddMux(engine *fuego.Engine, muxRouter MuxRouter, method, path string, handler http.HandlerFunc, options ...func(*fuego.BaseRoute)) *fuego.Route[any, any, any] {
	_ = "STUB: not implemented"
	return nil
}

func GetMux(engine *fuego.Engine, muxRouter MuxRouter, path string, handler http.HandlerFunc, options ...func(*fuego.BaseRoute)) *fuego.Route[any, any, any] {
	_ = "STUB: not implemented"
	return nil
}

func PostMux(engine *fuego.Engine, muxRouter MuxRouter, path string, handler http.HandlerFunc, options ...func(*fuego.BaseRoute)) *fuego.Route[any, any, any] {
	_ = "STUB: not implemented"
	return nil
}

func PutMux(engine *fuego.Engine, muxRouter MuxRouter, path string, handler http.HandlerFunc, options ...func(*fuego.BaseRoute)) *fuego.Route[any, any, any] {
	_ = "STUB: not implemented"
	return nil
}

func DeleteMux(engine *fuego.Engine, muxRouter MuxRouter, path string, handler http.HandlerFunc, options ...func(*fuego.BaseRoute)) *fuego.Route[any, any, any] {
	_ = "STUB: not implemented"
	return nil
}

func PatchMux(engine *fuego.Engine, muxRouter MuxRouter, path string, handler http.HandlerFunc, options ...func(*fuego.BaseRoute)) *fuego.Route[any, any, any] {
	_ = "STUB: not implemented"
	return nil
}

func OptionsMux(engine *fuego.Engine, muxRouter MuxRouter, path string, handler http.HandlerFunc, options ...func(*fuego.BaseRoute)) *fuego.Route[any, any, any] {
	_ = "STUB: not implemented"
	return nil
}

// --- Fuego typed handler registration (Level 3 & 4) ---

func Add[T, B, P any](engine *fuego.Engine, muxRouter MuxRouter, method, path string, handler func(c fuego.Context[B, P]) (T, error), options ...func(*fuego.BaseRoute)) *fuego.Route[T, B, P] {
	_ = "STUB: not implemented"
	return nil
}

func Get[T, B, P any](engine *fuego.Engine, muxRouter MuxRouter, path string, handler func(c fuego.Context[B, P]) (T, error), options ...func(*fuego.BaseRoute)) *fuego.Route[T, B, P] {
	_ = "STUB: not implemented"
	return nil
}

func Post[T, B, P any](engine *fuego.Engine, muxRouter MuxRouter, path string, handler func(c fuego.Context[B, P]) (T, error), options ...func(*fuego.BaseRoute)) *fuego.Route[T, B, P] {
	_ = "STUB: not implemented"
	return nil
}

func Put[T, B, P any](engine *fuego.Engine, muxRouter MuxRouter, path string, handler func(c fuego.Context[B, P]) (T, error), options ...func(*fuego.BaseRoute)) *fuego.Route[T, B, P] {
	_ = "STUB: not implemented"
	return nil
}

func Delete[T, B, P any](engine *fuego.Engine, muxRouter MuxRouter, path string, handler func(c fuego.Context[B, P]) (T, error), options ...func(*fuego.BaseRoute)) *fuego.Route[T, B, P] {
	_ = "STUB: not implemented"
	return nil
}

func Patch[T, B, P any](engine *fuego.Engine, muxRouter MuxRouter, path string, handler func(c fuego.Context[B, P]) (T, error), options ...func(*fuego.BaseRoute)) *fuego.Route[T, B, P] {
	_ = "STUB: not implemented"
	return nil
}

func Options[T, B, P any](engine *fuego.Engine, muxRouter MuxRouter, path string, handler func(c fuego.Context[B, P]) (T, error), options ...func(*fuego.BaseRoute)) *fuego.Route[T, B, P] {
	_ = "STUB: not implemented"
	return nil
}

// --- Internal registration ---

func handleFuego[T, B, P any](engine *fuego.Engine, muxRouter MuxRouter, method, path string, fuegoHandler func(c fuego.Context[B, P]) (T, error), options ...func(*fuego.BaseRoute)) *fuego.Route[T, B, P] {
	_ = "STUB: not implemented"
	return nil
}

func handleMux(engine *fuego.Engine, muxRouter MuxRouter, method, path string, handler http.HandlerFunc, options ...func(*fuego.BaseRoute)) *fuego.Route[any, any, any] {
	_ = "STUB: not implemented"
	return nil
}

// --- Route registerer ---

type muxRouteRegisterer[T, B, P any] struct {
	muxRouter    MuxRouter
	httpHandler  http.HandlerFunc
	route        fuego.Route[T, B, P]
	originalPath string
}

func (a muxRouteRegisterer[T, B, P]) Register() fuego.Route[T, B, P] {
	_ = "STUB: not implemented"
	// Apply route-level middlewares (e.g. from fuego.OptionMiddleware).
	// Global/group middlewares are handled by gorilla/mux's router.Use().
	return nil
}

// Get the full path template including any subrouter prefix.
// If GetPathTemplate fails (which shouldn't happen for properly registered routes),
// fall back to the pre-converted path already set on the route.

// applyMiddlewares wraps an http.Handler with middlewares in the correct order
// (last middleware is innermost, first is outermost).
func applyMiddlewares(handler http.Handler, middlewares ...func(http.Handler) http.Handler) http.Handler {
	_ = "STUB: not implemented"
	return *new(http.Handler)
}

// MuxHandler converts a Fuego handler to an http.HandlerFunc.
func MuxHandler[B, T, P any](engine *fuego.Engine, handler func(c fuego.Context[B, P]) (T, error), route fuego.BaseRoute) http.HandlerFunc {
	_ = "STUB: not implemented"
	return *new(http.HandlerFunc)
}
