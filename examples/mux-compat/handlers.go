package main

import (
	"net/http"

	"github.com/go-fuego/fuego"
)

func muxController(w http.ResponseWriter, r *http.Request) { _ = "STUB: not implemented"; return }

func fuegoControllerGet(c fuego.ContextNoBody) (HelloResponse, error) {
	_ = "STUB: not implemented"
	return *new(HelloResponse), nil
}

func fuegoControllerPost(c fuego.ContextWithBody[HelloRequest]) (*HelloResponse, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
