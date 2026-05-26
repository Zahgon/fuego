package fuegogin

import (
	"regexp"

	"github.com/gin-gonic/gin"

	"github.com/go-fuego/fuego"
)

var pathRegex = regexp.MustCompile(`:([a-zA-Z0-9_]+)`)

type OpenAPIHandler struct {
	GinEngine *gin.Engine
}

func (o *OpenAPIHandler) SpecHandler(e *fuego.Engine) { _ = "STUB: not implemented"; return }

func (o *OpenAPIHandler) UIHandler(e *fuego.Engine) { _ = "STUB: not implemented"; return }

func GetGin(engine *fuego.Engine, ginRouter gin.IRouter, path string, handler gin.HandlerFunc, options ...func(*fuego.BaseRoute)) *fuego.Route[any, any, any] {
	_ = "STUB: not implemented"
	return nil
}

func PostGin(engine *fuego.Engine, ginRouter gin.IRouter, path string, handler gin.HandlerFunc, options ...func(*fuego.BaseRoute)) *fuego.Route[any, any, any] {
	_ = "STUB: not implemented"
	return nil
}

func PutGin(engine *fuego.Engine, ginRouter gin.IRouter, path string, handler gin.HandlerFunc, options ...func(*fuego.BaseRoute)) *fuego.Route[any, any, any] {
	_ = "STUB: not implemented"
	return nil
}

func DeleteGin(engine *fuego.Engine, ginRouter gin.IRouter, path string, handler gin.HandlerFunc, options ...func(*fuego.BaseRoute)) *fuego.Route[any, any, any] {
	_ = "STUB: not implemented"
	return nil
}

func PatchGin(engine *fuego.Engine, ginRouter gin.IRouter, path string, handler gin.HandlerFunc, options ...func(*fuego.BaseRoute)) *fuego.Route[any, any, any] {
	_ = "STUB: not implemented"
	return nil
}

func OptionsGin(engine *fuego.Engine, ginRouter gin.IRouter, path string, handler gin.HandlerFunc, options ...func(*fuego.BaseRoute)) *fuego.Route[any, any, any] {
	_ = "STUB: not implemented"
	return nil
}

func Get[T, B, P any](engine *fuego.Engine, ginRouter gin.IRouter, path string, handler func(c fuego.Context[B, P]) (T, error), options ...func(*fuego.BaseRoute)) *fuego.Route[T, B, P] {
	_ = "STUB: not implemented"
	return nil
}

func Post[T, B, P any](engine *fuego.Engine, ginRouter gin.IRouter, path string, handler func(c fuego.Context[B, P]) (T, error), options ...func(*fuego.BaseRoute)) *fuego.Route[T, B, P] {
	_ = "STUB: not implemented"
	return nil
}

func Put[T, B, P any](engine *fuego.Engine, ginRouter gin.IRouter, path string, handler func(c fuego.Context[B, P]) (T, error), options ...func(*fuego.BaseRoute)) *fuego.Route[T, B, P] {
	_ = "STUB: not implemented"
	return nil
}

func Delete[T, B, P any](engine *fuego.Engine, ginRouter gin.IRouter, path string, handler func(c fuego.Context[B, P]) (T, error), options ...func(*fuego.BaseRoute)) *fuego.Route[T, B, P] {
	_ = "STUB: not implemented"
	return nil
}

func Patch[T, B, P any](engine *fuego.Engine, ginRouter gin.IRouter, path string, handler func(c fuego.Context[B, P]) (T, error), options ...func(*fuego.BaseRoute)) *fuego.Route[T, B, P] {
	_ = "STUB: not implemented"
	return nil
}

func Options[T, B, P any](engine *fuego.Engine, ginRouter gin.IRouter, path string, handler func(c fuego.Context[B, P]) (T, error), options ...func(*fuego.BaseRoute)) *fuego.Route[T, B, P] {
	_ = "STUB: not implemented"
	return nil
}

func handleFuego[T, B, P any](engine *fuego.Engine, ginRouter gin.IRouter, method, path string, fuegoHandler func(c fuego.Context[B, P]) (T, error), options ...func(*fuego.BaseRoute)) *fuego.Route[T, B, P] {
	_ = "STUB: not implemented"
	return nil
}

func handleGin(engine *fuego.Engine, ginRouter gin.IRouter, method, path string, ginHandler gin.HandlerFunc, options ...func(*fuego.BaseRoute)) *fuego.Route[any, any, any] {
	_ = "STUB: not implemented"
	return nil
}

func ginToFuegoRoute(path string) string { _ = "STUB: not implemented"; return "" }

type ginRouteRegisterer[T, B, P any] struct {
	ginRouter    gin.IRouter
	ginHandler   gin.HandlerFunc
	route        fuego.Route[T, B, P]
	originalPath string
}

// GroupedRouter interface can be used when you want to implement your own wrapper around gin router
// and want it to support grouping functionality. By implementing this interface, your wrapper
// will be able to properly handle path prefixes from router groups.
//
// Example:
//
//	type MyWrappedRouter struct {
//	    router gin.IRouter
//	}
//
//	func (m *MyWrappedRouter) BasePath() string {
//	    if grouped, ok := m.router.(GroupedRouter); ok {
//	        return grouped.BasePath()
//	    }
//
//	    return ""
//	}
type GroupedRouter interface {
	BasePath() string
}

func (a ginRouteRegisterer[T, B, P]) Register() fuego.Route[T, B, P] {
	_ = "STUB: not implemented"
	// We must register the gin handler first, so that the gin router can
	// mutate the route path if it is a RouterGroup.
	// This is because gin groups will prepend the group path to the route path itself.
	return nil
}

// exclude basic groups

// Convert a Fuego handler to a Gin handler.
func GinHandler[B, T, P any](engine *fuego.Engine, handler func(c fuego.Context[B, P]) (T, error), route fuego.BaseRoute) gin.HandlerFunc {
	_ = "STUB: not implemented"
	return *new(gin.HandlerFunc)
}
