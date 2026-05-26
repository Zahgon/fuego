package fuego

import (
	"context"
	"html/template"
	"io/fs"
	"net/http"
	"net/url"
	"reflect"

	"github.com/go-fuego/fuego/internal"
)

const (
	maxBodySize = 1048576
)

type (
	// ContextNoBody is the context of the request with no body and no typed parameters.
	// It contains the path parameters, and the HTTP request.
	ContextNoBody = Context[any, any]

	// ContextWithBody is the context of the request with typed body and no typed parameters.
	// It contains the request body, the path parameters, the query parameters, and the HTTP request.
	// Please do not use a pointer type as parameters.
	ContextWithBody[B any] = Context[B, any]

	// ContextWithParams is the context of the request with no body and typed parameters.
	// It contains the path parameters, the query parameters, and the HTTP request.
	// Please do not use a pointer type as parameters.
	ContextWithParams[P any] = Context[any, P]
)

// Context is the context of the request.
// It contains the request body, the path parameters, the query parameters, and the HTTP request.
// Please do not use a pointer type as parameters.
// You can use the shortcuts [ContextNoBody], [ContextWithBody] and [ContextWithParams] if you do not need to specify the type parameters.
type Context[B, P any] interface {
	context.Context

	ValidableCtx

	// Body returns the body of the request.
	// If (*B) implements [InTransformer], it will be transformed after deserialization.
	// It caches the result, so it can be called multiple times.
	Body() (B, error)

	// MustBody works like Body, but panics if there is an error.
	MustBody() B

	// Params returns the typed parameters of the request.
	// It returns an error if the parameters are not valid.
	// Please do not use a pointer type as parameters.
	Params() (P, error)

	// MustParams works like Params, but panics if there is an error.
	MustParams() P

	// PathParam returns the path parameter with the given name.
	// If it does not exist, it returns an empty string.
	// Example:
	//   fuego.Get(s, "/recipes/{recipe_id}", func(c fuego.ContextNoBody) (any, error) {
	//	 	id := c.PathParam("recipe_id")
	//   	...
	//   })
	PathParam(name string) string
	// If the path parameter is not provided or is not an int, it returns 0. Use [Ctx.PathParamIntErr] if you want to know if the path parameter is erroneous.
	PathParamInt(name string) int
	PathParamIntErr(name string) (int, error)

	QueryParam(name string) string
	QueryParamArr(name string) []string
	QueryParamInt(name string) int // If the query parameter is not provided or is not an int, it returns the default given value. Use [Ctx.QueryParamIntErr] if you want to know if the query parameter is erroneous.
	QueryParamIntErr(name string) (int, error)
	QueryParamBool(name string) bool // If the query parameter is not provided or is not a bool, it returns the default given value. Use [Ctx.QueryParamBoolErr] if you want to know if the query parameter is erroneous.
	QueryParamBoolErr(name string) (bool, error)
	QueryParams() url.Values

	MainLang() string   // ex: fr. MainLang returns the main language of the request. It is the first language of the Accept-Language header. To get the main locale (ex: fr-CA), use [Ctx.MainLocale].
	MainLocale() string // ex: en-US. MainLocale returns the main locale of the request. It is the first locale of the Accept-Language header. To get the main language (ex: en), use [Ctx.MainLang].

	// Render renders the given templates with the given data.
	// Example:
	//   fuego.Get(s, "/recipes", func(c fuego.ContextNoBody) (any, error) {
	//   	recipes, _ := rs.Queries.GetRecipes(c.Context())
	//   		...
	//   	return c.Render("pages/recipes.page.html", recipes)
	//   })
	// For the Go templates reference, see https://pkg.go.dev/html/template
	//
	// [templateGlobsToOverride] is a list of templates to override.
	// For example, if you have 2 conflicting templates
	//   - with the same name "partials/aaa/nav.partial.html" and "partials/bbb/nav.partial.html"
	//   - or two templates with different names, but that define the same block "page" for example,
	// and you want to override one above the other, you can do:
	//   c.Render("admin.page.html", recipes, "partials/aaa/nav.partial.html")
	// By default, [templateToExecute] is added to the list of templates to override.
	Render(templateToExecute string, data any, templateGlobsToOverride ...string) (CtxRenderer, error)

	Cookie(name string) (*http.Cookie, error) // Get request cookie
	SetCookie(cookie http.Cookie)             // Sets response cookie
	Header(key string) string                 // Get request header
	SetHeader(key, value string)              // Sets response header

	// Returns the underlying net/http, gin or echo context.
	//
	// Usage:
	//  ctx := c.Context() // net/http: the [context.Context] of the *http.Request
	//  ctx := c.Context().(*gin.Context) // gin: Safe because the underlying context is always a [gin.Context]
	//  ctx := c.Context().(echo.Context) // echo: Safe because the underlying context is always a [echo.Context]
	Context() context.Context

	Request() *http.Request        // Request returns the underlying HTTP request.
	Response() http.ResponseWriter // Response returns the underlying HTTP response writer.

	// SetStatus sets the status code of the response.
	// Alias to http.ResponseWriter.WriteHeader.
	SetStatus(code int)

	// Redirect redirects to the given url with the given status code.
	// Example:
	//   fuego.Get(s, "/recipes", func(c fuego.ContextNoBody) (any, error) {
	//   	...
	//   	return c.Redirect(301, "/recipes-list")
	//   })
	Redirect(code int, url string) (any, error)
}

// NewNetHTTPContext returns a new context. It is used internally by Fuego. You probably want to use Ctx[B] instead.
func NewNetHTTPContext[B, P any](route BaseRoute, w http.ResponseWriter, r *http.Request, options readOptions) *netHttpContext[B, P] {
	_ = "STUB: not implemented"
	return nil
}

// netHttpContext is the same as fuego.ContextNoBody, but
// has a Body. The Body type parameter represents the expected data type
// from http.Request.Body. Please do not use a pointer as a type parameter.
type netHttpContext[Body, Params any] struct {
	Res http.ResponseWriter

	fs fs.FS

	body *Body // Cache the body in request context, because it is not possible to read an HTTP request body multiple times.

	Req       *http.Request
	templates *template.Template

	serializer      Sender
	errorSerializer ErrorSender

	internal.CommonContext[Body]

	readOptions readOptions

	route BaseRoute
}

var (
	// Check that netHttpContext implements Context.
	_ Context[string, struct{}] = &netHttpContext[string, struct{}]{}
	_ Context[any, any]         = &netHttpContext[any, any]{}

	// Check that netHttpContext implements ContextWithBody.
	_ ContextWithBody[any]    = &netHttpContext[any, any]{}
	_ ContextWithBody[string] = &netHttpContext[string, any]{}

	// Check that netHttpContext implements ValidableCtx.
	_ ValidableCtx = &netHttpContext[any, any]{}
)

// SetStatus sets the status code of the response.
// Alias to http.ResponseWriter.WriteHeader.
func (c netHttpContext[B, P]) SetStatus(code int) { _ = "STUB: not implemented"; return }

// readOptions are options for reading the request body.
type readOptions struct {
	MaxBodySize           int64
	DisallowUnknownFields bool
	LogBody               bool
}

func (c netHttpContext[B, P]) Redirect(code int, location string) (any, error) {
	_ = "STUB: not implemented"
	return *new(any), nil
}

// Header returns the value of the given header.
func (c netHttpContext[B, P]) Header(key string) string { _ = "STUB: not implemented"; return "" }

// HasHeader checks if the request has the given header
func (c netHttpContext[B, P]) HasHeader(key string) bool { _ = "STUB: not implemented"; return false }

// SetHeader sets the value of the given header
func (c netHttpContext[B, P]) SetHeader(key, value string) { _ = "STUB: not implemented"; return }

// Cookie get request cookie
func (c netHttpContext[B, P]) Cookie(name string) (*http.Cookie, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// HasCookie checks if the request has the given cookie
func (c netHttpContext[B, P]) HasCookie(name string) bool { _ = "STUB: not implemented"; return false }

// SetCookie response cookie
func (c netHttpContext[B, P]) SetCookie(cookie http.Cookie) { _ = "STUB: not implemented"; return }

// Render renders the given templates with the given data.
// It returns just an empty string, because the response is written directly to the http.ResponseWriter.
//
// Init templates if not already done.
// This has the side effect of making the Render method static, meaning
// that the templates will be parsed only once, removing
// the need to parse the templates on each request but also preventing
// to dynamically use new templates.
func (c netHttpContext[B, P]) Render(templateToExecute string, data any, layoutsGlobs ...string) (CtxRenderer, error) {
	_ = "STUB: not implemented"
	return *new(CtxRenderer), nil
}

// PathParam returns the path parameters of the request.
func (c netHttpContext[B, P]) PathParam(name string) string { _ = "STUB: not implemented"; return "" }

type PathParamNotFoundError struct {
	ParamName string
}

func (e PathParamNotFoundError) Error() string { _ = "STUB: not implemented"; return "" }

func (e PathParamNotFoundError) StatusCode() int { _ = "STUB: not implemented"; return 0 }

func (e PathParamNotFoundError) DetailMsg() string { _ = "STUB: not implemented"; return "" }

type PathParamInvalidTypeError struct {
	Err          error
	ParamName    string
	ParamValue   string
	ExpectedType string
}

func (e PathParamInvalidTypeError) Error() string { _ = "STUB: not implemented"; return "" }

func (e PathParamInvalidTypeError) StatusCode() int { _ = "STUB: not implemented"; return 0 }

func (e PathParamInvalidTypeError) DetailMsg() string { _ = "STUB: not implemented"; return "" }

type ContextWithPathParam interface {
	PathParam(name string) string
}

func PathParamIntErr(c ContextWithPathParam, name string) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (c netHttpContext[B, P]) PathParamIntErr(name string) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

// PathParamInt returns the path parameter with the given name as an int.
// If the query parameter does not exist, or if it is not an int, it returns 0.
func (c netHttpContext[B, P]) PathParamInt(name string) int { _ = "STUB: not implemented"; return 0 }

func (c netHttpContext[B, P]) MainLang() string { _ = "STUB: not implemented"; return "" }

func (c netHttpContext[B, P]) MainLocale() string { _ = "STUB: not implemented"; return "" }

// Request returns the HTTP request.
func (c netHttpContext[B, P]) Request() *http.Request {
	_ = "STUB: not implemented"

	// Response returns the HTTP response writer.
	return nil
}

func (c netHttpContext[B, P]) Response() http.ResponseWriter {
	_ = "STUB: not implemented"

	// MustBody works like Body, but panics if there is an error.
	return *new(http.ResponseWriter)
}

func (c *netHttpContext[B, P]) MustBody() B { _ = "STUB: not implemented"; return *new(B) }

// Body returns the body of the request.
// If (*B) implements [InTransformer], it will be transformed after deserialization.
// It caches the result, so it can be called multiple times.
// The reason the body is cached is that it is impossible to read an HTTP request body multiple times, not because of performance.
// For decoding, it uses the Content-Type header. If it is not set, defaults to application/json.
func (c *netHttpContext[B, P]) Body() (B, error) { _ = "STUB: not implemented"; return *new(B), nil }

func bitSize(kind reflect.Kind) int { _ = "STUB: not implemented"; return 0 }

// setParamValue sets a value to a reflect.Value based on its kind
func setParamValue(value reflect.Value, paramValue string, kind reflect.Kind) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *netHttpContext[B, P]) Params() (P, error) { _ = "STUB: not implemented"; return *new(P), nil }

// Process query parameters

// Handle slice/array types

// Check for default value in OpenAPI params

// Default for arrays is stored as []any

// Handle single value

// Check for default value in OpenAPI params

// Convert default value to string for setParamValue

// Process header parameters

func (c *netHttpContext[B, P]) MustParams() P { _ = "STUB: not implemented"; return *new(P) }

// Serialize serializes the given data to the response. It uses the Content-Type header to determine the serialization format.
func (c netHttpContext[B, P]) Serialize(data any) error {
	_ = "STUB: not implemented"
	// facilitate user-defined content type serialization
	return nil
}

// SerializeError serializes the given error to the response. It uses the Content-Type header to determine the serialization format.
func (c netHttpContext[B, P]) SerializeError(err error) { _ = "STUB: not implemented"; return }

// SetDefaultStatusCode sets the default status code of the response.
func (c netHttpContext[B, P]) SetDefaultStatusCode() { _ = "STUB: not implemented"; return }

func body[B, P any](c netHttpContext[B, P]) (B, error) {
	_ = "STUB: not implemented"
	// Limit the size of the request body.
	return *new(B), nil
}

// facilitate user-defined content type deserialization

// https://www.rfc-editor.org/rfc/rfc9512.html

// Read c.Req Body to bytes
