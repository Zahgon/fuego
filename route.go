package fuego

import (
	"net/http"

	"github.com/getkin/kin-openapi/openapi3"
)

func NewRoute[T, B, P any](method, path string, handler any, e *Engine, options ...RouteOption) Route[T, B, P] {
	_ = "STUB: not implemented"
	return nil
}

// Route is the main struct for a route in Fuego.
// It contains the OpenAPI operation and other metadata.
// It is a wrapper around BaseRoute, with the addition of the response and request body types.
type Route[ResponseBody any, RequestBody any, Params any] struct {
	BaseRoute
}

func NewBaseRoute(method, path string, handler any, e *Engine, options ...RouteOption) BaseRoute {
	_ = "STUB: not implemented"
	return *new(BaseRoute)
}

// BaseRoute is the base struct for all routes in Fuego.
// It contains the OpenAPI operation and other metadata.
type BaseRoute struct {
	// handler executed for this route
	Handler http.Handler

	// OpenAPI operation
	Operation *openapi3.Operation

	// Ref to the whole OpenAPI spec. Be careful when changing directly its value directly.
	OpenAPI *OpenAPI

	Params map[string]OpenAPIParam

	// HTTP method (GET, POST, PUT, PATCH, DELETE)
	Method string

	// URL path. Will be prefixed by the base path of the server and the group path if any
	Path string

	// namespace and name of the function to execute
	FullName string

	// Content types accepted for the request body. If nil, all content types (*/*) are accepted.
	RequestContentTypes []string

	// Content types for the response body.
	ResponseContentTypes []string

	Middlewares []func(http.Handler) http.Handler

	// Default status code for the response
	DefaultStatusCode int

	// If true, the route will not be documented in the OpenAPI spec
	Hidden bool

	// Override the default description
	overrideDescription bool

	// Middleware configuration for the route
	MiddlewareConfig *MiddlewareConfig

	// Serialization/deserialization for various content types for this route
	contentTypeSerDes map[string]SerDes
}

func (r *BaseRoute) GenerateDefaultDescription() { _ = "STUB: not implemented"; return }

func (r *BaseRoute) GenerateDefaultOperationID() { _ = "STUB: not implemented"; return }
