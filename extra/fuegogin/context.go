package fuegogin

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/go-fuego/fuego"
	"github.com/go-fuego/fuego/internal"
)

type ginContext[B, P any] struct {
	internal.CommonContext[B]
	ginCtx *gin.Context
}

var (
	_ fuego.Context[any, any]         = &ginContext[any, any]{}
	_ fuego.ContextWithBody[any]      = &ginContext[any, any]{}
	_ fuego.ContextFlowable[any, any] = &ginContext[any, any]{}
)

func (c ginContext[B, P]) Body() (B, error) { _ = "STUB: not implemented"; return *new(B), nil }

func (c ginContext[B, P]) Context() context.Context {
	_ = "STUB: not implemented"
	return *new(context.Context)
}

func (c ginContext[B, P]) Cookie(name string) (*http.Cookie, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (c ginContext[B, P]) Header(key string) string { _ = "STUB: not implemented"; return "" }

func (c ginContext[B, P]) MustBody() B { _ = "STUB: not implemented"; return *new(B) }

func (c ginContext[B, P]) Params() (P, error) { _ = "STUB: not implemented"; return *new(P), nil }

func (c ginContext[B, P]) MustParams() P { _ = "STUB: not implemented"; return *new(P) }

func (c ginContext[B, P]) PathParam(name string) string { _ = "STUB: not implemented"; return "" }

func (c ginContext[B, P]) PathParamIntErr(name string) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (c ginContext[B, P]) PathParamInt(name string) int { _ = "STUB: not implemented"; return 0 }

func (c ginContext[B, P]) MainLang() string { _ = "STUB: not implemented"; return "" }

func (c ginContext[B, P]) MainLocale() string { _ = "STUB: not implemented"; return "" }

func (c ginContext[B, P]) Redirect(code int, url string) (any, error) {
	_ = "STUB: not implemented"
	return *new(any), nil
}

func (c ginContext[B, P]) Render(templateToExecute string, data any, templateGlobsToOverride ...string) (fuego.CtxRenderer, error) {
	_ = "STUB: not implemented"
	return *new(fuego.CtxRenderer), nil
}

func (c ginContext[B, P]) Request() *http.Request { _ = "STUB: not implemented"; return nil }

func (c ginContext[B, P]) Response() http.ResponseWriter {
	_ = "STUB: not implemented"
	return *new(http.ResponseWriter)
}

func (c ginContext[B, P]) SetCookie(cookie http.Cookie) { _ = "STUB: not implemented"; return }

func (c ginContext[B, P]) HasCookie(name string) bool { _ = "STUB: not implemented"; return false }

func (c ginContext[B, P]) HasHeader(key string) bool { _ = "STUB: not implemented"; return false }

func (c ginContext[B, P]) SetHeader(key, value string) { _ = "STUB: not implemented"; return }

func (c ginContext[B, P]) SetStatus(code int) { _ = "STUB: not implemented"; return }

func (c ginContext[B, P]) Serialize(data any) error { _ = "STUB: not implemented"; return nil }

func (c ginContext[B, P]) SerializeError(err error) { _ = "STUB: not implemented"; return }

func (c ginContext[B, P]) SetDefaultStatusCode() { _ = "STUB: not implemented"; return }
