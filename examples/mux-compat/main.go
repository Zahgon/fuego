package main

import (
	"context"
	"fmt"
	"net/http"

	"github.com/gorilla/mux"

	"github.com/go-fuego/fuego"
)

type HelloRequest struct {
	Word string `json:"word" validate:"required,min=2"`
}

var _ fuego.InTransformer = &HelloRequest{}

type HelloResponse struct {
	Message string `json:"message"`
}

func main() {
	r, _ := server()

	fmt.Println("OpenAPI at http://localhost:8980/swagger")

	err := http.ListenAndServe(":8980", r)
	if err != nil {
		panic(err)
	}
}

func server() (*mux.Router, *fuego.OpenAPI) { _ = "STUB: not implemented"; return nil, nil }

// Register native mux controller

// 1. Level 1: Register native mux controller with OpenAPI spec

// 2. Level 2: Native mux controller with OpenAPI options

// 3. Level 3: Fuego controller with gorilla/mux router

// 4. Level 4: Fuego controller with options

// Groups & path parameters with regex

func (h *HelloRequest) InTransform(ctx context.Context) error {
	_ = "STUB: not implemented"
	return nil
}
