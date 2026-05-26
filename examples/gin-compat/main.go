package main

import (
	"context"
	"fmt"

	"github.com/gin-gonic/gin"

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
	e, _ := server()

	fmt.Println("OpenAPI at at http://localhost:8980/swagger ✅")

	err := e.Run(":8980")
	if err != nil {
		panic(err)
	}
}

func server() (*gin.Engine, *fuego.OpenAPI) { _ = "STUB: not implemented"; return nil, nil }

// Register Gin controller

// Incrementally add OpenAPI spec
// 1️⃣ Level 1: Register Gin controller to Gin router, plugs Fuego OpenAPI route declaration

// 2️⃣ Level 2: Register Gin controller to Gin router, manually add options (not checked inside the Gin controller)

// OpenAPI options

// 3️⃣ Level 3: Register Fuego controller to Gin router. Fuego take care of serialization/deserialization, error handling, content-negotiation, etc.

// 4️⃣ Level 4: Add some options to the POST endpoint (checks at start-time + validations at request time)

// OpenAPI options

// Add some parameters.

// Supports groups & path parameters even for gin handlers

// Serve the OpenAPI spec

func (h *HelloRequest) InTransform(ctx context.Context) error {
	_ = "STUB: not implemented"
	// Transformation
	return nil
}

// Custom validation, with fuego provided error

// Custom validation, with basic error

// Context-based transformation
