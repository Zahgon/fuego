package controller

import (
	"github.com/go-fuego/fuego"
)

type test struct {
	Name string `json:"name"`
}

func slow(c fuego.ContextNoBody) (test, error) { _ = "STUB: not implemented"; return *new(test), nil }

func placeholderController(c fuego.ContextNoBody) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}
