package fuego

import (
	"context"
	"net/http"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3gen"
)

// An EngineOption represents configures the behavior of an [Engine].
type EngineOption = func(*Engine)

// NewEngine creates a new Engine with the given options.
// For example:
//
//	engine := fuego.NewEngine(
//		WithOpenAPIConfig(
//			OpenAPIConfig{
//				PrettyFormatJSON: true,
//			},
//		),
//	)
//
// Options all begin with `With`.
func NewEngine(options ...EngineOption) *Engine { _ = "STUB: not implemented"; return nil }

// The Engine is the main struct of the framework.
type Engine struct {
	OpenAPI      *OpenAPI
	ErrorHandler func(context.Context, error) error

	requestContentTypes  []string
	responseContentTypes []string
}

type OpenAPIConfig struct {
	// Local path to save the OpenAPI JSON spec
	JSONFilePath string
	// If true, the server will not serve nor generate any OpenAPI resources
	Disabled bool
	// If true, the engine will not print messages
	DisableMessages bool
	// If true, the engine will not save the OpenAPI JSON spec locally
	DisableLocalSave bool
	// If true, no default server will be added.
	// Note: this option only applies to the fuego [Server]. Adaptors are not affected by this option.
	DisableDefaultServer bool
	// Pretty prints the OpenAPI spec with proper JSON indentation
	PrettyFormatJSON bool
	// URL to serve the OpenAPI JSON spec
	SpecURL string
	// Handler to serve the OpenAPI UI from spec URL
	UIHandler func(specURL string) http.Handler
	// URL to serve the swagger UI
	SwaggerURL string
	// SwaggerMiddlewares applies desired middleware to routes
	// associated with [OpenAPIConfig.SpecURL] and [OpenAPIConfig.SwaggerURL]
	SwaggerMiddlewares []func(http.Handler) http.Handler
	// If true, the server will not serve the Swagger UI
	DisableSwaggerUI bool
	// Middleware configuration for the engine
	MiddlewareConfig MiddlewareConfig
	// Info [openapi3.Info] config, nil if blank
	Info *openapi3.Info
}

var (
	defaultOpenAPIConfig = OpenAPIConfig{
		JSONFilePath: "doc/openapi.json",
		SpecURL:      "/swagger/openapi.json",
		SwaggerURL:   "/swagger",
		UIHandler:    DefaultOpenAPIHandler,
		MiddlewareConfig: MiddlewareConfig{
			DisableMiddlewareSection: false,
			MaxNumberOfMiddlewares:   6,
			ShortMiddlewaresPaths:    false,
		},
		Info: &openapi3.Info{
			Title:       "OpenAPI",
			Description: openapiDescription,
			Version:     "0.0.1",
		},
	}
	defaultResponseContentTypes = []string{"application/json", "application/xml"}
)

// WithRequestContentType sets the accepted content types for the engine.
// By default, the accepted content types is */*.
func WithRequestContentType(consumes ...string) EngineOption {
	_ = "STUB: not implemented"
	return *new(EngineOption)
}

// WithResponseContentType sets content types of the returned body.
// By default, the returned content-types' are application/json and application/xml
func WithResponseContentType(consumes ...string) func(*Engine) {
	_ = "STUB: not implemented"
	return nil
}

type MiddlewareConfig struct {
	DisableMiddlewareSection bool
	MaxNumberOfMiddlewares   int
	ShortMiddlewaresPaths    bool
}

func WithMiddlewareConfig(cfg MiddlewareConfig) EngineOption {
	_ = "STUB: not implemented"
	return *new(EngineOption)
}

func WithOpenAPIConfig(config OpenAPIConfig) EngineOption {
	_ = "STUB: not implemented"
	return *new(EngineOption)
}

// WithOpenAPIGeneratorConfig sets the options for the generator.
func WithOpenAPIGeneratorSchemaCustomizer(sc openapi3gen.SchemaCustomizerFn, options ...openapi3gen.Option) EngineOption {
	_ = "STUB: not implemented"
	return *new(EngineOption)
}

// WithErrorHandler sets a customer error handler for the server
func WithErrorHandler(errorHandler func(ctx context.Context, err error) error) EngineOption {
	_ = "STUB: not implemented"
	return *new(EngineOption)
}

// DisableErrorHandler overrides ErrorHandler with a simple pass-through
func DisableErrorHandler() EngineOption { _ = "STUB: not implemented"; return *new(EngineOption) }

func (e *Engine) SpecHandler() func(c ContextNoBody) (openapi3.T, error) {
	_ = "STUB: not implemented"
	return nil
}

// OutputOpenAPISpec takes the OpenAPI spec and outputs it to a JSON file
func (e *Engine) OutputOpenAPISpec() *openapi3.T { _ = "STUB: not implemented"; return nil }

// resolve schema refs after initial
// spec generation

// Validate

// Marshal spec to JSON

func (e *Engine) saveOpenAPIToFile(jsonSpecLocalPath string, jsonSpec []byte) error {
	_ = "STUB: not implemented"
	return nil
}

// #nosec G304 (file path provided by developer, not by user)

func (e *Engine) marshalSpec() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

func (e *Engine) printOpenAPIMessage(msg string) { _ = "STUB: not implemented"; return }
