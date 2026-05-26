package server

import (
	"github.com/go-fuego/fuego"
)

func helloWorld(c fuego.ContextNoBody) (string, error) {
	_ = "STUB: not implemented"
	return "",

		// GetServer is a representation of "central" server configuration
		// that can be used in multiple places, e.g. in the main function and in the OpenAPI spec generation script.
		nil
}

func GetServer() *fuego.Server { _ = "STUB: not implemented"; return nil }

// Disable local save of the OpenAPI spec after runtime
