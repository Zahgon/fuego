// Package fuegomux provides a gorilla/mux adapter for the Fuego web framework.
package fuegomux

import (
	"context"
	"net/http"

	"github.com/go-fuego/fuego"
	"github.com/go-fuego/fuego/internal"
)

type muxContext[B, P any] struct {
	internal.CommonContext[B]
	req *http.Request
	res http.ResponseWriter
}

var (
	_ fuego.Context[any, any]         = &muxContext[any, any]{}
	_ fuego.ContextWithBody[any]      = &muxContext[any, any]{}
	_ fuego.ContextFlowable[any, any] = &muxContext[any, any]{}
)

// Body reads and validates the request body based on the Content-Type header.
// Supported content types: JSON (default), XML, YAML, URL-encoded forms,
// plain text (B must be ~string), and octet-stream (B must be []byte).
// Unknown-field rejection is controlled by [fuego.ReadOptions].DisallowUnknownFields
// (default: true).
func (c muxContext[B, P]) Body() (B, error) { _ = "STUB: not implemented"; return *new(B), nil }

func (c muxContext[B, P]) MustBody() B { _ = "STUB: not implemented"; return *new(B) }

func (c muxContext[B, P]) Params() (P, error) { _ = "STUB: not implemented"; return *new(P), nil }

func (c muxContext[B, P]) MustParams() P { _ = "STUB: not implemented"; return *new(P) }

func (c muxContext[B, P]) Context() context.Context {
	_ = "STUB: not implemented"
	return *new(context.Context)
}

func (c muxContext[B, P]) Cookie(name string) (*http.Cookie, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (c muxContext[B, P]) HasCookie(name string) bool { _ = "STUB: not implemented"; return false }

func (c muxContext[B, P]) Header(key string) string { _ = "STUB: not implemented"; return "" }

func (c muxContext[B, P]) HasHeader(key string) bool { _ = "STUB: not implemented"; return false }

func (c muxContext[B, P]) SetHeader(key, value string) { _ = "STUB: not implemented"; return }

func (c muxContext[B, P]) SetCookie(cookie http.Cookie) { _ = "STUB: not implemented"; return }

func (c muxContext[B, P]) PathParam(name string) string { _ = "STUB: not implemented"; return "" }

func (c muxContext[B, P]) PathParamIntErr(name string) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (c muxContext[B, P]) PathParamInt(name string) int { _ = "STUB: not implemented"; return 0 }

func (c muxContext[B, P]) MainLang() string { _ = "STUB: not implemented"; return "" }

func (c muxContext[B, P]) MainLocale() string { _ = "STUB: not implemented"; return "" }

func (c muxContext[B, P]) Redirect(code int, url string) (any, error) {
	_ = "STUB: not implemented"
	return *new(any), nil
}

func (c muxContext[B, P]) Render(templateToExecute string, data any, templateGlobsToOverride ...string) (fuego.CtxRenderer, error) {
	_ = "STUB: not implemented"
	return *new(fuego.CtxRenderer), nil
}

func (c muxContext[B, P]) Request() *http.Request { _ = "STUB: not implemented"; return nil }

func (c muxContext[B, P]) Response() http.ResponseWriter {
	_ = "STUB: not implemented"
	return *new(http.ResponseWriter)
}

func (c muxContext[B, P]) SetStatus(code int) { _ = "STUB: not implemented"; return }

func (c muxContext[B, P]) Serialize(data any) error { _ = "STUB: not implemented"; return nil }

func (c muxContext[B, P]) SerializeError(err error) { _ = "STUB: not implemented"; return }

// SetDefaultStatusCode is a no-op for gorilla/mux.
// gorilla/mux uses a raw http.ResponseWriter where WriteHeader immediately
// writes to the response — there is no way to delay it until serialization.
// As a result, [option.DefaultStatusCode] is not supported.
// See https://github.com/go-fuego/fuego/pull/376 for background.
func (c muxContext[B, P]) SetDefaultStatusCode() {
	_ = "STUB: not implemented"
	// no-op: see doc comment above.
	return
}
