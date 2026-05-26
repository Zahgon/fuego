package main

import (
	"github.com/labstack/echo/v4"

	"github.com/go-fuego/fuego"
)

func echoController(c echo.Context) error { _ = "STUB: not implemented"; return nil }

func fuegoControllerGet(c fuego.ContextNoBody) (HelloResponse, error) {
	_ = "STUB: not implemented"
	return *new(HelloResponse), nil
}

func fuegoControllerPost(c fuego.ContextWithBody[HelloRequest]) (*HelloResponse, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func DefaultOpenAPIHandler(specURL string) echo.HandlerFunc {
	_ = "STUB: not implemented"
	return *new(echo.HandlerFunc)
}
