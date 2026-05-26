package main

import (
	"context"
	"fmt"

	"github.com/labstack/echo/v4"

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

	fmt.Println("OpenAPI at http://localhost:8980/swagger ✅")

	err := e.Start(":8980")
	if err != nil {
		panic(err)
	}
}

func server() (*echo.Echo, *fuego.OpenAPI) { _ = "STUB: not implemented"; return nil, nil }

// Register Echo controller

// Incrementally add OpenAPI spec
// 1️⃣ Level 1: Register Echo controller to Echo router, plugs Fuego OpenAPI route declaration

// 2️⃣ Level 2: Register Echo controller to Echo router, manually add options (not checked inside the Echo controller)

// OpenAPI options

// 3️⃣ Level 3: Register Fuego controller to Echo router. Fuego takes care of serialization/deserialization, error handling, content negotiation, etc.

// 4️⃣ Level 4: Add some options to the POST endpoint (checks at start-time + validations at request time)

// OpenAPI options

// Add some parameters.

// TODO: Supports groups & path parameters even for Echo handlers
// group := echoRouter.Group("/my-group/:id")
// fuegoecho.Get(engine, group, "/fuego", fuegoControllerGet,
// 	option.Summary("Route with group and id"),
// 	option.Tags("Fuego"),
// )

// Serve the OpenAPI spec

func (h *HelloRequest) InTransform(ctx context.Context) error {
	_ = "STUB: not implemented"
	// Transformation
	return nil
}

// Custom validation, with fuego provided error

// Custom validation, with basic error

// Context-based transformation
