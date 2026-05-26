package main

import (
	"github.com/gin-gonic/gin"

	"github.com/go-fuego/fuego"
)

func ginController(c *gin.Context) { _ = "STUB: not implemented"; return }

func fuegoControllerGet(c fuego.ContextNoBody) (HelloResponse, error) {
	_ = "STUB: not implemented"
	return *new(HelloResponse), nil
}

func fuegoControllerPost(c fuego.ContextWithBody[HelloRequest]) (*HelloResponse, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Access to the Gin context
