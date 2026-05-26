package fuego

import (
	"net/http"
)

// Group allows grouping routes under a common path.
// Middlewares are scoped to the group.
// For example:
//
//	s := fuego.NewServer()
//	viewsRoutes := fuego.Group(s, "")
//	apiRoutes := fuego.Group(s, "/api")
//	// Registering a middlewares scoped to /api only
//	fuego.Use(apiRoutes, myMiddleware)
//	// Registering a route under /api/users
//	fuego.Get(apiRoutes, "/users", func(c fuego.ContextNoBody) (ans, error) {
//		return ans{Ans: "users"}, nil
//	})
//	s.Run()
func Group(s *Server, path string, routeOptions ...func(*BaseRoute)) *Server {
	_ = "STUB: not implemented"
	return nil
}

// All captures all methods (GET, POST, PUT, PATCH, DELETE) and register a controller.
func All[T, B, P any](s *Server, path string, controller func(Context[B, P]) (T, error), options ...RouteOption) *Route[T, B, P] {
	_ = "STUB: not implemented"
	return nil
}

func Get[T, B, P any](s *Server, path string, controller func(Context[B, P]) (T, error), options ...RouteOption) *Route[T, B, P] {
	_ = "STUB: not implemented"
	return nil
}

func Post[T, B, P any](s *Server, path string, controller func(Context[B, P]) (T, error), options ...RouteOption) *Route[T, B, P] {
	_ = "STUB: not implemented"
	return nil
}

func Delete[T, B, P any](s *Server, path string, controller func(Context[B, P]) (T, error), options ...RouteOption) *Route[T, B, P] {
	_ = "STUB: not implemented"
	return nil
}

func Put[T, B, P any](s *Server, path string, controller func(Context[B, P]) (T, error), options ...RouteOption) *Route[T, B, P] {
	_ = "STUB: not implemented"
	return nil
}

func Patch[T, B, P any](s *Server, path string, controller func(Context[B, P]) (T, error), options ...RouteOption) *Route[T, B, P] {
	_ = "STUB: not implemented"
	return nil
}

func Options[T, B, P any](s *Server, path string, controller func(Context[B, P]) (T, error), options ...RouteOption) *Route[T, B, P] {
	_ = "STUB: not implemented"
	return nil
}

// Register registers a controller into the default net/http mux.
//
// Deprecated: Used internally. Please satisfy the [Registerer] interface instead and pass to [Registers].
func Register[T, B, P any](s *Server, route Route[T, B, P], controller http.Handler, options ...RouteOption) *Route[T, B, P] {
	_ = "STUB: not implemented"
	return nil
}

func UseStd(s *Server, middlewares ...func(http.Handler) http.Handler) {
	_ = "STUB: not implemented"
	return
}

func Use(s *Server, middlewares ...func(http.Handler) http.Handler) {
	_ = "STUB: not implemented"
	return
}

// Handle registers a standard HTTP handler into the default mux.
// Use this function if you want to use a standard HTTP handler instead of a Fuego controller.
func Handle(s *Server, path string, controller http.Handler, options ...RouteOption) *Route[any, any, any] {
	_ = "STUB: not implemented"
	return nil
}

func AllStd(s *Server, path string, controller func(http.ResponseWriter, *http.Request), options ...RouteOption) *Route[any, any, any] {
	_ = "STUB: not implemented"
	return nil
}

func GetStd(s *Server, path string, controller func(http.ResponseWriter, *http.Request), options ...RouteOption) *Route[any, any, any] {
	_ = "STUB: not implemented"
	return nil
}

func PostStd(s *Server, path string, controller func(http.ResponseWriter, *http.Request), options ...RouteOption) *Route[any, any, any] {
	_ = "STUB: not implemented"
	return nil
}

func DeleteStd(s *Server, path string, controller func(http.ResponseWriter, *http.Request), options ...RouteOption) *Route[any, any, any] {
	_ = "STUB: not implemented"
	return nil
}

func PutStd(s *Server, path string, controller func(http.ResponseWriter, *http.Request), options ...RouteOption) *Route[any, any, any] {
	_ = "STUB: not implemented"
	return nil
}

func PatchStd(s *Server, path string, controller func(http.ResponseWriter, *http.Request), options ...RouteOption) *Route[any, any, any] {
	_ = "STUB: not implemented"
	return nil
}

func OptionsStd(s *Server, path string, controller func(http.ResponseWriter, *http.Request), options ...RouteOption) *Route[any, any, any] {
	_ = "STUB: not implemented"
	return nil
}

func registerFuegoController[T, B, P any](s *Server, method, path string, controller func(Context[B, P]) (T, error), options ...RouteOption) *Route[T, B, P] {
	_ = "STUB: not implemented"
	return nil
}

func registerStdController(s *Server, method, path string, controller func(http.ResponseWriter, *http.Request), options ...RouteOption) *Route[any, any, any] {
	_ = "STUB: not implemented"
	return nil
}

func withMiddlewares(controller http.Handler, middlewares ...func(http.Handler) http.Handler) http.Handler {
	_ = "STUB: not implemented"
	return *new(http.Handler)
}

// FuncName returns the name of a function and the name with package path
func FuncName(f any) string { _ = "STUB: not implemented"; return "" }

// NameFromNamespace returns the Route's FullName final string
// delimited by `.`. Essentially getting the name of the function
// and leaving the package path
//
// The output can be further modified with a list of optional
// string manipulation funcs (i.e func(string) string)
func (route Route[T, B, P]) NameFromNamespace(opts ...func(string) string) string {
	_ = "STUB: not implemented"
	return ""
}

// transform camelCase to human-readable string
func camelToHuman(s string) string { _ = "STUB: not implemented"; return "" }

// 'A' -> 'a

// DefaultDescription returns a default .md description for a controller
func DefaultDescription[T any](handler string, middlewares []T, middlewareConfig *MiddlewareConfig) string {
	_ = "STUB: not implemented"
	// Start with the controller info
	return ""
}

// If middlewares are disabled, or there aren't any, skip the block entirely

// Add the middlewares section

// If we've reached the maximum configured to display, show a summary and stop

// If ShortMiddlewaresPaths is true, remove everything before the last slash

type netHttpRouteRegisterer[T, B, P any] struct {
	s          *Server
	controller http.Handler
	route      Route[T, B, P]
}

var _ Registerer[string, any, any] = netHttpRouteRegisterer[string, any, any]{}

func (a netHttpRouteRegisterer[T, B, P]) Register() Route[T, B, P] {
	_ = "STUB: not implemented"
	return nil
}
