package fuego

import (
	"net/http"

	"github.com/go-fuego/fuego/internal"
)

// MockContext provides a framework-agnostic implementation of ContextWithBody
// for testing purposes. It allows testing controllers without depending on
// specific web frameworks like Gin or Echo.
type MockContext[B, P any] struct {
	internal.CommonContext[B]

	RequestBody   B
	RequestParams P
	Headers       http.Header
	PathParams    map[string]string
	response      http.ResponseWriter
	request       *http.Request
	Cookies       map[string]*http.Cookie
}

// NewMockContext creates a new MockContext instance with the provided body
func NewMockContext[B, P any](body B, params P) *MockContext[B, P] {
	_ = "STUB: not implemented"
	return nil
}

// NewMockContextNoBody creates a new MockContext suitable for a request & controller with no body
func NewMockContextNoBody() *MockContext[any, any] { _ = "STUB: not implemented"; return nil }

var _ ContextWithBody[string] = &MockContext[string, any]{}

// Body returns the body after running transform and validation,
// matching the behavior of the real context.
func (m *MockContext[B, P]) Body() (B, error) { _ = "STUB: not implemented"; return *new(B), nil }

// MustBody returns the body or panics if there's an error
func (m *MockContext[B, P]) MustBody() B {
	_ = "STUB: not implemented"
	return *

	// Params returns the previously set params value
	new(B)
}

func (m *MockContext[B, P]) Params() (P, error) { _ = "STUB: not implemented"; return *new(P), nil }

// MustParams returns the params or panics if there's an error
func (m *MockContext[B, P]) MustParams() P {
	_ = "STUB: not implemented"
	return *

	// HasHeader checks if a header exists
	new(P)
}

func (m *MockContext[B, P]) HasHeader(key string) bool { _ = "STUB: not implemented"; return false }

// HasCookie checks if a cookie exists
func (m *MockContext[B, P]) HasCookie(key string) bool { _ = "STUB: not implemented"; return false }

// Header returns the value of the specified header
func (m *MockContext[B, P]) Header(key string) string { _ = "STUB: not implemented"; return "" }

// SetHeader sets a header in the mock context
func (m *MockContext[B, P]) SetHeader(key, value string) { _ = "STUB: not implemented"; return }

// PathParam returns a mock path parameter
func (m *MockContext[B, P]) PathParam(name string) string { _ = "STUB: not implemented"; return "" }

func (m *MockContext[B, P]) PathParamIntErr(name string) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (m *MockContext[B, P]) PathParamInt(name string) int { _ = "STUB: not implemented"; return 0 }

func (m *MockContext[B, P]) SetRequest(r *http.Request) {
	_ = "STUB: not implemented"

	// Request returns the mock request
	return
}

func (m *MockContext[B, P]) Request() *http.Request {
	_ = "STUB: not implemented"

	// Response returns the mock response writer
	return nil
}

func (m *MockContext[B, P]) Response() http.ResponseWriter {
	_ = "STUB: not implemented"

	// SetStatus sets the response status code
	return *new(http.ResponseWriter)
}

func (m *MockContext[B, P]) SetStatus(code int) { _ = "STUB: not implemented"; return }

// Cookie returns a mock cookie
func (m *MockContext[B, P]) Cookie(name string) (*http.Cookie, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// SetCookie sets a cookie in the mock context
func (m *MockContext[B, P]) SetCookie(cookie http.Cookie) { _ = "STUB: not implemented"; return }

// MainLang returns the main language from Accept-Language header
func (m *MockContext[B, P]) MainLang() string { _ = "STUB: not implemented"; return "" }

// MainLocale returns the main locale from Accept-Language header
func (m *MockContext[B, P]) MainLocale() string { _ = "STUB: not implemented"; return "" }

// Redirect returns a redirect response
func (m *MockContext[B, P]) Redirect(code int, location string) (any, error) {
	_ = "STUB: not implemented"
	return *new(any), nil
}

// Render is a mock implementation that does nothing
func (m *MockContext[B, P]) Render(templateToExecute string, data any, templateGlobsToOverride ...string) (CtxRenderer, error) {
	_ = "STUB: not implemented"
	return *

	// SetQueryParam adds a query parameter to the mock context with OpenAPI validation
	new(CtxRenderer), nil
}

func (m *MockContext[B, P]) SetQueryParam(name, value string) *MockContext[B, P] {
	_ = "STUB: not implemented"
	return nil
}

// SetQueryParamInt adds an integer query parameter to the mock context with OpenAPI validation
func (m *MockContext[B, P]) SetQueryParamInt(name string, value int) *MockContext[B, P] {
	_ = "STUB: not implemented"
	return nil
}

// SetQueryParamBool adds a boolean query parameter to the mock context with OpenAPI validation
func (m *MockContext[B, P]) SetQueryParamBool(name string, value bool) *MockContext[B, P] {
	_ = "STUB: not implemented"
	return nil
}
