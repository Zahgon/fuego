package fuego

import (
	"context"
	"io"
	"net/http"
	"reflect"

	"github.com/gorilla/schema"
)

// InTransformer is an interface for entities that can be transformed.
// Useful for example for trimming strings, changing case, etc.
// Can also raise an error if the entity is not valid.
type InTransformer interface {
	InTransform(context.Context) error // InTransforms the entity.
}

var ReadOptions = readOptions{
	DisallowUnknownFields: true,
	MaxBodySize:           maxBodySize,
}

// ReadJSON reads the request body as JSON.
// Can be used independently of Fuego framework.
// Customizable by modifying ReadOptions.
func ReadJSON[B any](ctx context.Context, input io.Reader) (B, error) {
	_ = "STUB: not implemented"
	return *new(B), nil
}

// readJSON reads the request body as JSON.
// Can be used independently of framework using ReadJSON,
// or as a method of Context.
// It will also read strings.
func readJSON[B any](ctx context.Context, input io.Reader, options readOptions) (B, error) {
	_ = "STUB: not implemented"
	// Deserialize the request body.
	return *new(B), nil
}

// ReadXML reads the request body as XML.
// Can be used independently of Fuego framework.
// Customizable by modifying ReadOptions.
func ReadXML[B any](ctx context.Context, input io.Reader) (B, error) {
	_ = "STUB: not implemented"
	return *new(B), nil
}

// readXML reads the request body as XML.
// Can be used independently of framework using readXML,
// or as a method of Context.
func readXML[B any](ctx context.Context, input io.Reader, options readOptions) (B, error) {
	_ = "STUB: not implemented"
	return *new(B), nil
}

// ReadYAML reads the request body as YAML.
// Can be used independently of Fuego framework.
// Customizable by modifying ReadOptions.
func ReadYAML[B any](ctx context.Context, input io.Reader) (B, error) {
	_ = "STUB: not implemented"
	return *new(B), nil
}

// readYAML reads the request body as YAML.
// Can be used independently of framework using ReadYAML,
// or as a method of Context.
func readYAML[B any](ctx context.Context, input io.Reader, options readOptions) (B, error) {
	_ = "STUB: not implemented"
	return *new(B), nil
}

type decoder interface {
	Decode(v any) error
}

func read[B any](ctx context.Context, dec decoder) (B, error) {
	_ = "STUB: not implemented"
	return *new(B), nil
}

// ReadString reads the request body as string.
// Can be used independently of Fuego framework.
// Customizable by modifying ReadOptions.
func ReadString[B ~string](ctx context.Context, input io.Reader) (B, error) {
	_ = "STUB: not implemented"
	return *new(B), nil
}

func readString[B ~string](ctx context.Context, input io.Reader, _ readOptions) (B, error) {
	_ = "STUB: not implemented"
	// Read the request body.
	return *new(B), nil
}

func convertSQLNullString(value string) reflect.Value {
	_ = "STUB: not implemented"
	return *new(reflect.Value)
}

func convertSQLNullBool(value string) reflect.Value {
	_ = "STUB: not implemented"
	return *new(reflect.Value)
}

func newDecoder() *schema.Decoder { _ = "STUB: not implemented"; return nil }

// ReadURLEncoded reads the request body as HTML Form.
func ReadURLEncoded[B any](r *http.Request) (B, error) {
	_ = "STUB: not implemented"
	return *new(B), nil
}

// readURLEncoded reads the request body as HTML Form.
// Can be used independently of framework using [ReadURLEncoded],
// or as a method of Context.
func readURLEncoded[B any](r *http.Request, options readOptions) (B, error) {
	_ = "STUB: not implemented"
	return *new(B), nil
}

// transforms the input if possible.
func transform[B any](ctx context.Context, body B) (B, error) {
	_ = "STUB: not implemented"
	return *new(B), nil
}

func TransformAndValidate[B any](ctx context.Context, body B) (B, error) {
	_ = "STUB: not implemented"
	return *new(B), nil
}
