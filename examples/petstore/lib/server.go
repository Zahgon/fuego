package lib

import (
	"reflect"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3gen"
	"github.com/go-fuego/fuego"
)

type NoContent struct {
	Empty string `json:"-"`
}

var uuidParser openapi3gen.SchemaCustomizerFn = func(name string, t reflect.Type, tag reflect.StructTag, schema *openapi3.Schema) error {
	validateTag := tag.Get("validate")
	if validateTag == "" {
		return nil
	}

	parts := strings.Split(validateTag, ",")
	for _, part := range parts {
		if part == "uuid" {
			schema.Format = "uuid"
		}
	}
	return nil
}

func NewPetStoreServer(options ...fuego.ServerOption) *fuego.Server {
	_ = "STUB: not implemented"
	return nil
}

// Dependency injection: we can pass a service here (for example a database service)
