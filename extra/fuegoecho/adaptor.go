package fuegoecho

import (
	"regexp"

	"github.com/labstack/echo/v4"

	"github.com/go-fuego/fuego"
)

var pathRegex = regexp.MustCompile(`:([a-zA-Z0-9_]+)`)

type OpenAPIHandler struct {
	Echo *echo.Echo
}

func (o *OpenAPIHandler) SpecHandler(e *fuego.Engine) { _ = "STUB: not implemented"; return }

func (o *OpenAPIHandler) UIHandler(e *fuego.Engine) { _ = "STUB: not implemented"; return }

type echoIRouter interface {
	Add(method, path string, handler echo.HandlerFunc, middleware ...echo.MiddlewareFunc) *echo.Route
}

func AddEcho(engine *fuego.Engine, echoRouter echoIRouter,
	method, path string, handler echo.HandlerFunc,
	options ...func(*fuego.BaseRoute),
) *fuego.Route[any, any, any] {
	_ = "STUB: not implemented"
	return nil
}

func GetEcho(engine *fuego.Engine, echoRouter echoIRouter,
	path string, handler echo.HandlerFunc,
	options ...func(*fuego.BaseRoute),
) *fuego.Route[any, any, any] {
	_ = "STUB: not implemented"
	return nil
}

func PostEcho(engine *fuego.Engine, echoRouter echoIRouter,
	path string, handler echo.HandlerFunc,
	options ...func(*fuego.BaseRoute),
) *fuego.Route[any, any, any] {
	_ = "STUB: not implemented"
	return nil
}

func PutEcho(engine *fuego.Engine, echoRouter echoIRouter,
	path string, handler echo.HandlerFunc,
	options ...func(*fuego.BaseRoute),
) *fuego.Route[any, any, any] {
	_ = "STUB: not implemented"
	return nil
}

func PatchEcho(engine *fuego.Engine, echoRouter echoIRouter,
	path string, handler echo.HandlerFunc,
	options ...func(*fuego.BaseRoute),
) *fuego.Route[any, any, any] {
	_ = "STUB: not implemented"
	return nil
}

func DeleteEcho(engine *fuego.Engine, echoRouter echoIRouter,
	path string, handler echo.HandlerFunc,
	options ...func(*fuego.BaseRoute),
) *fuego.Route[any, any, any] {
	_ = "STUB: not implemented"
	return nil
}

func Add[T, B, P any](engine *fuego.Engine, echoRouter echoIRouter, method, path string, handler func(c fuego.Context[B, P]) (T, error), options ...func(*fuego.BaseRoute)) *fuego.Route[T, B, P] {
	_ = "STUB: not implemented"
	return nil
}

func Get[T, B, P any](engine *fuego.Engine, echoRouter echoIRouter, path string, handler func(c fuego.Context[B, P]) (T, error), options ...func(*fuego.BaseRoute)) *fuego.Route[T, B, P] {
	_ = "STUB: not implemented"
	return nil
}

func Post[T, B, P any](engine *fuego.Engine, echoRouter echoIRouter, path string, handler func(c fuego.Context[B, P]) (T, error), options ...func(*fuego.BaseRoute)) *fuego.Route[T, B, P] {
	_ = "STUB: not implemented"
	return nil
}

func Put[T, B, P any](engine *fuego.Engine, echoRouter echoIRouter, path string, handler func(c fuego.Context[B, P]) (T, error), options ...func(*fuego.BaseRoute)) *fuego.Route[T, B, P] {
	_ = "STUB: not implemented"
	return nil
}

func Patch[T, B, P any](engine *fuego.Engine, echoRouter echoIRouter, path string, handler func(c fuego.Context[B, P]) (T, error), options ...func(*fuego.BaseRoute)) *fuego.Route[T, B, P] {
	_ = "STUB: not implemented"
	return nil
}

func Delete[T, B, P any](engine *fuego.Engine, echoRouter echoIRouter, path string, handler func(c fuego.Context[B, P]) (T, error), options ...func(*fuego.BaseRoute)) *fuego.Route[T, B, P] {
	_ = "STUB: not implemented"
	return nil
}

func handleFuego[T, B, P any](engine *fuego.Engine, echoRouter echoIRouter, method, path string, fuegoHandler func(c fuego.Context[B, P]) (T, error), options ...func(*fuego.BaseRoute)) *fuego.Route[T, B, P] {
	_ = "STUB: not implemented"
	return nil
}

func handleEcho(engine *fuego.Engine, echoRouter echoIRouter, method, path string, echoHandler echo.HandlerFunc, options ...func(*fuego.BaseRoute)) *fuego.Route[any, any, any] {
	_ = "STUB: not implemented"
	return nil
}

func echoToFuegoRoute(path string) string { _ = "STUB: not implemented"; return "" }

type echoRouteRegisterer[T, B, P any] struct {
	echoRouter   echoIRouter
	echoHandler  echo.HandlerFunc
	route        fuego.Route[T, B, P]
	originalPath string
}

func (a echoRouteRegisterer[T, B, P]) Register() fuego.Route[T, B, P] {
	_ = "STUB: not implemented"
	// We must register the echo handler first, so that the echo router can
	// mutate the route path if it is a Group.
	// This is because echo groups will prepend the group prefix to the route path itself.
	return nil
}

// Echo returns the full path with group prefix, convert it to Fuego format

// Convert a Fuego handler to an echo handler.
func EchoHandler[B, T, P any](engine *fuego.Engine, handler func(c fuego.Context[B, P]) (T, error), route fuego.BaseRoute) echo.HandlerFunc {
	_ = "STUB: not implemented"
	return *new(echo.HandlerFunc)
}
