package fuego

import (
	"net/http"
	"reflect"

	"github.com/getkin/kin-openapi/openapi3"
)

// GroupOptions allows to group routes under a common path.
// Useful to group often used middlewares or options and reuse them.
// Example:
//
//	optionsPagination := GroupOptions(
//		OptionQueryInt("per_page", "Number of items per page", ParamRequired()),
//		OptionQueryInt("page", "Page number", ParamDefault(1)),
//	)
func GroupOptions(options ...RouteOption) RouteOption {
	_ = "STUB: not implemented"
	return *new(RouteOption)
}

type RouteOption = func(*BaseRoute)

// OptionMiddleware adds one or more route-scoped middleware.
func OptionMiddleware(middleware ...func(http.Handler) http.Handler) RouteOption {
	_ = "STUB: not implemented"
	return *new(RouteOption)
}

// OptionQuery declares a query parameter for the route.
// This will be added to the OpenAPI spec.
// Example:
//
//	OptionQuery("name", "Filter by name", ParamExample("cat name", "felix"), ParamNullable())
//
// The list of options is in the param package.
func OptionQuery(name, description string, options ...ParamOption) RouteOption {
	_ = "STUB: not implemented"
	return *new(RouteOption)
}

// OptionQueryInt declares an integer query parameter for the route.
// This will be added to the OpenAPI spec.
// The query parameter is transmitted as a string in the URL, but it is parsed as an integer.
// Example:
//
//	OptionQueryInt("age", "Filter by age (in years)", ParamExample("3 years old", 3), ParamNullable())
//
// The list of options is in the param package.
func OptionQueryInt(name, description string, options ...ParamOption) RouteOption {
	_ = "STUB: not implemented"
	return *new(RouteOption)
}

// OptionQueryBool declares a boolean query parameter for the route.
// This will be added to the OpenAPI spec.
// The query parameter is transmitted as a string in the URL, but it is parsed as a boolean.
// Example:
//
//	OptionQueryBool("is_active", "Filter by active status", ParamExample("true", true), ParamNullable())
//
// The list of options is in the param package.
func OptionQueryBool(name, description string, options ...ParamOption) RouteOption {
	_ = "STUB: not implemented"
	return *new(RouteOption)
}

// OptionQueryArray declares a query parameter for the route with an array type.
// This will be added to the OpenAPI spec.
// Example:
//
//	OptionQueryArray("tags", "Filter by tags", reflect.Int, ParamExample("tag list", "1,2,3"))
//
// The list of options is in the param package.
func OptionQueryArray(name, description string, elemKind reflect.Kind, options ...ParamOption) RouteOption {
	_ = "STUB: not implemented"
	return *new(RouteOption)
}

// Preserve the default value from the original schema before replacement

// Create an array schema

// Set the items type based on the element kind

// Restore the preserved default value

// OptionHeader declares a header parameter for the route.
// This will be added to the OpenAPI spec.
// Example:
//
//	OptionHeader("Authorization", "Bearer token", ParamRequired())
//
// The list of options is in the param package.
func OptionHeader(name, description string, options ...ParamOption) RouteOption {
	_ = "STUB: not implemented"
	return *new(RouteOption)
}

// OptionCookie declares a cookie parameter for the route.
// This will be added to the OpenAPI spec.
// Example:
//
//	OptionCookie("session_id", "Session ID", ParamRequired())
//
// The list of options is in the param package.
func OptionCookie(name, description string, options ...ParamOption) RouteOption {
	_ = "STUB: not implemented"
	return *new(RouteOption)
}

// OptionPath declares a path parameter for the route.
// This will be added to the OpenAPI spec.
// It will be marked as required by default by Fuego.
// Example:
//
//	OptionPath("id", "ID of the item")
//
// The list of options is in the param package.
func OptionPath(name, description string, options ...ParamOption) RouteOption {
	_ = "STUB: not implemented"
	return *new(RouteOption)
}

func paramType(paramType ParamType) func(*OpenAPIParam) { _ = "STUB: not implemented"; return nil }

func panicsIfNotCorrectType(openapiParam *openapi3.Parameter, exampleValue any) any {
	_ = "STUB: not implemented"
	return *new(any)
}

// Check if the value is a slice (array default) - skip type validation
// Arrays will be validated later when the schema is properly set

// OptionResponseHeader declares a response header for the route.
// This will be added to the OpenAPI spec, under the given default status code response.
// Example:
//
//	OptionResponseHeader("Content-Range", "Pagination range", ParamExample("42 pets", "unit 0-9/42"), ParamDescription("https://developer.mozilla.org/en-US/docs/Web/HTTP/Headers/Content-Range"))
//	OptionResponseHeader("Set-Cookie", "Session cookie", ParamExample("session abc123", "session=abc123; Expires=Wed, 09 Jun 2021 10:18:14 GMT"))
//
// The list of options is in the param package.
func OptionResponseHeader(name, description string, options ...ParamOption) RouteOption {
	_ = "STUB: not implemented"
	return *new(RouteOption)
}

func buildParam(name string, options ...ParamOption) (OpenAPIParam, *openapi3.Parameter) {
	_ = "STUB: not implemented"
	return *new(OpenAPIParam), nil
}

// Applies options to OpenAPIParam

// Applies [OpenAPIParam] to [openapi3.Parameter]
// Why not use openapi3.NewHeaderParameter(name) directly?
// Because we might change the openapi3 library in the future,
// and we want to keep the flexibility to change the implementation without changing the API.

// OptionParam registers a parameter for the route. Prefer using the [OptionQuery], [OptionQueryInt], [OptionHeader], [OptionCookie] shortcuts.
func OptionParam(name string, options ...ParamOption) RouteOption {
	_ = "STUB: not implemented"
	return *new(RouteOption)
}

// OptionTags adds one or more tags to the route.
func OptionTags(tags ...string) RouteOption { _ = "STUB: not implemented"; return *new(RouteOption) }

// OptionTagInfo adds a tag with name and description to the route and registers it in the global OpenAPI tags.
// This ensures the tag appears in the OpenAPI spec with its description.
func OptionTagInfo(name, description string) RouteOption {
	_ = "STUB: not implemented"
	return *new(RouteOption)
}

// OptionSummary adds a summary to the route.
func OptionSummary(summary string) RouteOption { _ = "STUB: not implemented"; return *new(RouteOption) }

// OptionDescription overrides the default description set by Fuego.
// By default, the description is set by Fuego with some info,
// like the controller function name and the package name.
func OptionDescription(description string) RouteOption {
	_ = "STUB: not implemented"
	return *new(RouteOption)
}

// OptionOverrideDescription overrides the default description set by Fuego.
// By default, the description is set by Fuego with some info,
// like the controller function name and the package name.
func OptionOverrideDescription(description string) RouteOption {
	_ = "STUB: not implemented"
	return *new(RouteOption)
}

// OptionOperationID adds an operation ID to the route.
func OptionOperationID(operationID string) RouteOption {
	_ = "STUB: not implemented"
	return *new(RouteOption)
}

// OptionDeprecated marks the route as deprecated.
func OptionDeprecated() RouteOption { _ = "STUB: not implemented"; return *new(RouteOption) }

// OptionAddError adds an error to the route.
// It replaces any existing error previously set with the same code.
// Required: should only supply one type to `errorType`
//
// Deprecated: Use [OptionAddResponse] instead
func OptionAddError(code int, description string, errorType ...any) RouteOption {
	_ = "STUB: not implemented"
	return *new(RouteOption)
}

// Response represents a fuego.Response that can be used
// when setting custom response types on routes
type Response struct {
	// user provided type
	Type any
	// content-type of the response i.e application/json
	ContentTypes []string
}

// OptionAddResponse adds a response to a route by status code
// It replaces any existing response set by any status code, this will override 200.
// Required: Response.Type must be set
// Optional: Response.ContentTypes will default to `application/json` and `application/xml` if not set
func OptionAddResponse(code int, description string, response Response) RouteOption {
	_ = "STUB: not implemented"
	return *new(RouteOption)
}

// RequestBody represents a fuego.RequestBody that can be used
// when setting custom request type on routes
type RequestBody struct {
	// user provided type
	Type any
	// content-type of the request i.e application/json
	ContentTypes []string
}

// OptionRequestBody sets a request body to a route
// Can be called multiple times to set additional ContentType values.
// If two of the same ContentTypes are provided the last provided will be
// what is set in the spec.
// Required: RequestBody.Type must be set
// Optional: RequestBody.ContentTypes will default to `application/json` and `application/xml` if not set
func OptionRequestBody(requestBody RequestBody) RouteOption {
	_ = "STUB: not implemented"
	return *new(RouteOption)
}

// OptionDefaultResponse adds a default response to a route
// Required: Response.Type must be set
// Optional: Response.ContentTypes will default to `application/json` and `application/xml` if not set
func OptionDefaultResponse(description string, response Response) RouteOption {
	_ = "STUB: not implemented"
	return *new(RouteOption)
}

// OptionRequestContentType sets the accepted content types for the route.
// By default, the accepted content types is */*.
// This will override any options set at the server level.
func OptionRequestContentType(consumes ...string) RouteOption {
	_ = "STUB: not implemented"
	return *new(RouteOption)
}

// OptionHide hides the route from the OpenAPI spec.
func OptionHide() RouteOption { _ = "STUB: not implemented"; return *new(RouteOption) }

// OptionShow shows the route from the OpenAPI spec.
func OptionShow() RouteOption { _ = "STUB: not implemented"; return *new(RouteOption) }

// OptionDefaultStatusCode sets the default status code for the route.
func OptionDefaultStatusCode(defaultStatusCode int) RouteOption {
	_ = "STUB: not implemented"
	return *new(RouteOption)
}

// OptionWithContentTypeSerDes sets a custom serializer and deserializer for a content type.
// This option is currently only applicable to the [fuego.Server]. Other adaptors are not affected by this option.
func OptionWithContentTypeSerDes(contentType string, serdes SerDes) func(*BaseRoute) {
	_ = "STUB: not implemented"
	return nil
}

// OptionSecurity configures security requirements to the route.
//
// Single Scheme (AND Logic):
//
//	Add a single security requirement with multiple schemes.
//	All schemes must be satisfied:
//	OptionSecurity(openapi3.SecurityRequirement{
//	  "basic": [],        // Requires basic auth
//	  "oauth2": ["read"]  // AND requires oauth with read scope
//	})
//
// Multiple Schemes (OR Logic):
//
//	Add multiple security requirements.
//	At least one requirement must be satisfied:
//	OptionSecurity(
//	  openapi3.SecurityRequirement{"basic": []},        // First option
//	  openapi3.SecurityRequirement{"oauth2": ["read"]}  // Alternative option
//	})
//
// Mixing Approaches:
//
//	Combine AND logic within requirements and OR logic between requirements:
//	OptionSecurity(
//	  openapi3.SecurityRequirement{
//	    "basic": [],             // Requires basic auth
//	    "oauth2": ["read:user"]  // AND oauth with read:user scope
//	  },
//	  openapi3.SecurityRequirement{"apiKey": []}  // OR alternative with API key
//	})
func OptionSecurity(securityRequirements ...openapi3.SecurityRequirement) RouteOption {
	_ = "STUB: not implemented"
	return *new(RouteOption)
}

// Validate the security scheme exists in components

// Append all provided security requirements

// OptionStripTrailingSlash ensure that the route declaration
// will have its ending trailing slash stripped.
func OptionStripTrailingSlash() RouteOption { _ = "STUB: not implemented"; return *new(RouteOption) }
