package fuegoecho

import (
	"context"
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/go-fuego/fuego"
	"github.com/go-fuego/fuego/internal"
)

type echoContext[B, P any] struct {
	internal.CommonContext[B]
	echoCtx echo.Context
}

var (
	_ fuego.ContextWithBody[any]      = &echoContext[any, any]{}
	_ fuego.ContextFlowable[any, any] = &echoContext[any, any]{}
)

func (c echoContext[B, P]) Body() (B, error) { _ = "STUB: not implemented"; return *new(B), nil }

func (c echoContext[B, P]) Context() context.Context {
	_ = "STUB: not implemented"
	return *new(context.Context)
}

func (c echoContext[B, P]) Cookie(name string) (*http.Cookie, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (c echoContext[B, P]) Header(key string) string { _ = "STUB: not implemented"; return "" }

func (c echoContext[B, P]) MustBody() B { _ = "STUB: not implemented"; return *new(B) }

func (c echoContext[B, P]) Params() (P, error) { _ = "STUB: not implemented"; return *new(P), nil }

func (c echoContext[B, P]) MustParams() P { _ = "STUB: not implemented"; return *new(P) }

func (c echoContext[B, P]) PathParam(name string) string { _ = "STUB: not implemented"; return "" }

func (c echoContext[B, P]) PathParamIntErr(name string) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (c echoContext[B, P]) PathParamInt(name string) int { _ = "STUB: not implemented"; return 0 }

func (c echoContext[B, P]) MainLang() string { _ = "STUB: not implemented"; return "" }

func (c echoContext[B, P]) MainLocale() string { _ = "STUB: not implemented"; return "" }

func (c echoContext[B, P]) Redirect(code int, url string) (any, error) {
	_ = "STUB: not implemented"
	return *new(any), nil
}

func (c echoContext[B, P]) Render(templateToExecute string, data any, templateGlobsToOverride ...string) (fuego.CtxRenderer, error) {
	_ = "STUB: not implemented"
	return *new(fuego.CtxRenderer), nil
}

func (c echoContext[B, P]) Request() *http.Request { _ = "STUB: not implemented"; return nil }

func (c echoContext[B, P]) Response() http.ResponseWriter {
	_ = "STUB: not implemented"
	return *new(http.ResponseWriter)
}

func (c echoContext[B, P]) SetCookie(cookie http.Cookie) { _ = "STUB: not implemented"; return }

func (c echoContext[B, P]) HasCookie(name string) bool { _ = "STUB: not implemented"; return false }

func (c echoContext[B, P]) HasHeader(key string) bool { _ = "STUB: not implemented"; return false }

func (c echoContext[B, P]) SetHeader(key, value string) { _ = "STUB: not implemented"; return }

func (c echoContext[B, P]) SetStatus(code int) { _ = "STUB: not implemented"; return }

func (c echoContext[B, P]) Serialize(data any) error { _ = "STUB: not implemented"; return nil }

func (c echoContext[B, P]) SerializeError(err error) { _ = "STUB: not implemented"; return }

func (c echoContext[B, P]) SetDefaultStatusCode() { _ = "STUB: not implemented"; return }
