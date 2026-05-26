package fuego

import (
	"html/template"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/go-playground/validator/v10"
	"github.com/golang-jwt/jwt/v5"
)

var _ OpenAPIServable = &Server{}

type Server struct {
	// The underlying HTTP server
	*http.Server

	// Will be plugged into the Server field.
	// Not using directly the Server field so
	// [http.ServeMux.Handle] can also be used to register routes.
	Mux *http.ServeMux

	// globalMiddlewares is used to store the options
	// that will be applied on ALL routes.
	globalMiddlewares []func(http.Handler) http.Handler

	*Engine

	listener net.Listener

	template *template.Template // TODO: use preparsed templates

	// Custom serializer that overrides the default one.
	Serialize Sender
	// Used to serialize the error response. Defaults to [SendError].
	SerializeError ErrorSender

	startTime time.Time

	Security Security

	autoAuth AutoAuthConfig
	fs       fs.FS

	// Base path of the group
	basePath string

	loggingConfig LoggingConfig

	// routeOptions is used to store the options
	// that will be applied of the route.
	routeOptions []RouteOption

	middlewares []func(http.Handler) http.Handler

	maxBodySize int64
	// If true, the server will return an error if the request body contains unknown fields. Useful for quick debugging in development.
	DisallowUnknownFields  bool
	disableStartupMessages bool
	disableAutoGroupTags   bool
	isTLS                  bool
}

// A ServerOption represents configures the behavior of a [Server].
type ServerOption = func(*Server)

// NewServer creates a new server with the given options.
// Fuego's [Server] is built on top of the standard library's [http.Server].
// The OpenAPI and data flow is handled by the [Engine], a lightweight abstraction available for all kind of routers (net/http, Gin, Echo).
// For example:
//
//	app := fuego.NewServer(
//		fuego.WithAddr(":8080"),
//		fuego.WithoutLogger(),
//	)
//
// Options all begin with `With`.
// Some options are at engine level, and can be set with [WithEngineOptions].
// Some default options are set in the function body.
func NewServer(options ...ServerOption) *Server { _ = "STUB: not implemented"; return nil }

// Default options that can be overridden

func (s *Server) SpecHandler(_ *Engine) { _ = "STUB: not implemented"; return }

func (s *Server) UIHandler(_ *Engine) { _ = "STUB: not implemented"; return }

// WithTemplateFS sets the filesystem used to load templates.
// To be used with [WithTemplateGlobs] or [WithTemplates].
// For example:
//
//	WithTemplateFS(os.DirFS("./templates"))
//
// or with embedded templates:
//
//	//go:embed templates
//	var templates embed.FS
//	...
//	WithTemplateFS(templates)
func WithTemplateFS(fsys fs.FS) ServerOption { _ = "STUB: not implemented"; return *new(ServerOption) }

// WithGlobalMiddlewares adds middleware(s) that will be executed on ALL requests,
// even those that don't match any registered routes.
// Global Middlewares are mounted on the [http.Server] Handler, when executing [Server.Run].
// Route Middlewares are mounted directly on [http.ServeMux] added at route registration.
//
// For example, to add CORS middleware:
//
//	import "github.com/rs/cors"
//
//	s := fuego.NewServer(
//		WithGlobalMiddlewares(cors.New(cors.Options{
//			AllowedOrigins:   []string{"*"},
//			AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
//			AllowedHeaders:   []string{"*"},
//			AllowCredentials: true,
//		}).Handler),
//	)
func WithGlobalMiddlewares(middlewares ...func(http.Handler) http.Handler) ServerOption {
	_ = "STUB: not implemented"
	return *new(ServerOption)
}

// WithCorsMiddleware adds CORS middleware to the server.
//
// Deprecated: Please use [WithGlobalMiddlewares] instead.
func WithCorsMiddleware(corsMiddleware func(http.Handler) http.Handler) ServerOption {
	_ = "STUB: not implemented"
	return *new(ServerOption)
}

// WithGlobalResponseTypes adds default response types to the server.
// For example:
//
//	app := fuego.NewServer(
//		fuego.WithGlobalResponseTypes(400, "Bad Request _(validation or deserialization error)_", HTTPError{}),
//		fuego.WithGlobalResponseTypes(401, "Unauthorized _(authentication error)_", HTTPError{}),
//		fuego.WithGlobalResponseTypes(500, "Internal Server Error _(panics)_", HTTPError{}),
//		fuego.WithGlobalResponseTypes(204, "No Content", Empty{}),
//	)
//
// Deprecated: Please use [OptionAddResponse] with [WithRouteOptions]
func WithGlobalResponseTypes(code int, description string, response Response) ServerOption {
	_ = "STUB: not implemented"
	return *new(ServerOption)
}

// WithSecurity configures security schemes in the OpenAPI specification.
// It allows setting up authentication methods like JWT Bearer tokens, API keys, OAuth2, etc.
// For example:
//
//	app := fuego.NewServer(
//		fuego.WithSecurity(map[string]*openapi3.SecuritySchemeRef{
//			"bearerAuth": &openapi3.SecuritySchemeRef{
//				Value: openapi3.NewSecurityScheme().
//					WithType("http").
//					WithScheme("bearer").
//					WithBearerFormat("JWT").
//					WithDescription("Enter your JWT token in the format: Bearer <token>"),
//			},
//		}),
//	)
func WithSecurity(schemes openapi3.SecuritySchemes) ServerOption {
	_ = "STUB: not implemented"
	return *new(ServerOption)
}

// WithoutAutoGroupTags disables the automatic grouping of routes by tags.
// By default, routes are tagged by group.
// For example:
//
//	recipeGroup := fuego.Group(s, "/recipes")
//	fuego.Get(recipeGroup, "/", func(ContextNoBody) (ans, error) {
//		return ans{}, nil
//	})
//
//	RecipeThis route will be tagged with "recipes" by default, but with this option, they will not be tagged.
func WithoutAutoGroupTags() ServerOption { _ = "STUB: not implemented"; return *new(ServerOption) }

// WithTemplates loads the templates used to render HTML.
// To be used with [WithTemplateFS]. If not set, it will use the os filesystem, at folder "./templates".
func WithTemplates(templates *template.Template) ServerOption {
	_ = "STUB: not implemented"
	return *new(ServerOption)
}

// WithTemplateGlobs loads templates matching the given patterns from the server filesystem.
// If the server filesystem is not set, it will use the OS filesystem, at folder "./templates".
// For example:
//
//	WithTemplateGlobs("*.html, */*.html", "*/*/*.html")
//	WithTemplateGlobs("pages/*.html", "pages/admin/*.html")
//
// for reference about the glob patterns in Go (no ** support for example): https://pkg.go.dev/path/filepath?utm_source=godoc#Match
func WithTemplateGlobs(patterns ...string) ServerOption {
	_ = "STUB: not implemented"
	return *new(ServerOption)
}

func WithBasePath(basePath string) ServerOption {
	_ = "STUB: not implemented"
	return *new(ServerOption)
}

func WithMaxBodySize(maxBodySize int64) ServerOption {
	_ = "STUB: not implemented"
	return *new(ServerOption)
}

func WithAutoAuth(verifyUserInfo func(user, password string) (jwt.Claims, error)) ServerOption {
	_ = "STUB: not implemented"
	return *new(ServerOption)
}

// WithDisallowUnknownFields sets the DisallowUnknownFields option.
// If true, the server will return an error if the request body contains unknown fields.
// Useful for quick debugging in development.
// Defaults to true.
func WithDisallowUnknownFields(b bool) ServerOption {
	_ = "STUB: not implemented"
	return *new(ServerOption)
}

// WithAddr optionally specifies the TCP address for the server to listen on, in the form "host:port".
// If not specified addr ':9999' will be used.
// If a listener is explicitly set using WithListener, the provided address will be ignored,
func WithAddr(addr string) ServerOption { _ = "STUB: not implemented"; return *new(ServerOption) }

// WithXML sets the serializer to XML
//
// Deprecated: fuego supports automatic XML serialization when using the header "Accept: application/xml".
func WithXML() ServerOption { _ = "STUB: not implemented"; return *new(ServerOption) }

// WithLogHandler sets the log handler of the server.
func WithLogHandler(handler slog.Handler) ServerOption {
	_ = "STUB: not implemented"
	return *new(ServerOption)
}

// WithSerializer sets a custom serializer of type Sender that overrides the default one.
// Please send a PR if you think the default serializer should be improved, instead of jumping to this option.
func WithSerializer(serializer Sender) ServerOption {
	_ = "STUB: not implemented"
	return *new(ServerOption)
}

// WithErrorSerializer sets a custom serializer of type ErrorSender that overrides the default one.
// Please send a PR if you think the default serializer should be improved, instead of jumping to this option.
func WithErrorSerializer(serializer ErrorSender) ServerOption {
	_ = "STUB: not implemented"
	return *new(ServerOption)
}

// WithoutStartupMessages disables the startup message
func WithoutStartupMessages() ServerOption { _ = "STUB: not implemented"; return *new(ServerOption) }

// WithoutLogger disables the default logger.
func WithoutLogger() ServerOption { _ = "STUB: not implemented"; return *new(ServerOption) }

// WithListener configures the server to use a custom listener.
// If a listener is provided using this option, any address specified with WithAddr will be ignored.
//
// Example:
//
//	listener, _ := net.Listen("tcp", ":8080")
//	server := NewServer(
//	    WithListener(listener),
//	    WithAddr(":9999"), // This will be ignored because WithListener takes precedence.
//	)
func WithListener(listener net.Listener) ServerOption {
	_ = "STUB: not implemented"
	return *new(ServerOption)
}

// WithEngineOptions allows for setting of Engine options
//
//	app := fuego.NewServer(
//		fuego.WithAddr(":8080"),
//		fuego.WithEngineOptions(
//			WithOpenAPIConfig(
//				OpenAPIConfig{
//					PrettyFormatJSON: true,
//				},
//			),
//		),
//	)
//
// Engine Options all begin with `With`.
func WithEngineOptions(options ...EngineOption) ServerOption {
	_ = "STUB: not implemented"
	return *new(ServerOption)
}

// WithValidator sets the validator to be used by the fuego server.
// If no validator is provided, a default validator will be used.
//
// Note: If you are using the default validator, you can add tags to your structs using the `validate` tag.
// For example:
//
//	type MyStruct struct {
//		Field1 string `validate:"required"`
//		Field2 int    `validate:"min=10,max=20"`
//	}
//
// The above struct will be validated using the default validator, and if any errors occur, they will be returned as part of the response.
func WithValidator(newValidator *validator.Validate) ServerOption {
	_ = "STUB: not implemented"
	return *new(ServerOption)
}

func WithRouteOptions(options ...RouteOption) ServerOption {
	_ = "STUB: not implemented"
	return *new(ServerOption)
}

// WithLoggingMiddleware configures the default logging middleware for the server.
func WithLoggingMiddleware(loggingConfig LoggingConfig) ServerOption {
	_ = "STUB: not implemented"
	return *new(ServerOption)
}

// WithStripTrailingSlash ensure all declared routes trailing slash
// is stripped. This option also applies a middleware
// that strips the trailing slash from every incoming request.
func WithStripTrailingSlash() ServerOption { _ = "STUB: not implemented"; return *new(ServerOption) }

type ServerTimeouts struct {
	Read       time.Duration
	ReadHeader time.Duration
	Write      time.Duration
	Idle       time.Duration
}

// WithTimeouts sets the server's timeouts. It sets the
// ReadTimeout, ReadHeaderTimeout, WriteTimeout, and IdleTimeout of the server.
// Example:
//
//	app := fuego.NewServer(
//		fuego.WithTimeouts(fuego.ServerTimeouts{
//			Read:       10 * time.Second,
//			ReadHeader: 5 * time.Second,
//			Write:      10 * time.Second,
//			Idle:       120 * time.Second,
//		}),
//	)
//
// The default value is 30s for Read, ReadHeader, Write, and Idle.
func WithTimeouts(timeouts ServerTimeouts) ServerOption {
	_ = "STUB: not implemented"
	return *new(ServerOption)
}
