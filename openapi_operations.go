package fuego

import (
	"github.com/getkin/kin-openapi/openapi3"

	"github.com/go-fuego/fuego/internal"
)

type ParamType = internal.ParamType // Query, Header, Cookie

const (
	PathParamType   ParamType = "path"
	QueryParamType  ParamType = "query"
	HeaderParamType ParamType = "header"
	CookieParamType ParamType = "cookie"
)

type OpenAPIParam = internal.OpenAPIParam

// Registers a response for the route, only if error for this code is not already set.
func addResponseIfNotSet(openapi *OpenAPI, operation *openapi3.Operation, code int, description string, response Response) {
	_ = "STUB: not implemented"
	return
}

func (openAPI *OpenAPI) buildOpenapi3Response(description string, response Response) *openapi3.Response {
	_ = "STUB: not implemented"
	return nil
}

func (openAPI *OpenAPI) buildOpenapi3RequestBody(requestBody RequestBody) *openapi3.RequestBody {
	_ = "STUB: not implemented"
	return nil
}

func (openAPI *OpenAPI) buildContent(t any, consumes ...string) openapi3.Content {
	_ = "STUB: not implemented"
	return *new(openapi3.Content)
}

// openAPIResponse describes a response error in the OpenAPI spec.
type openAPIResponse struct {
	Response
	Description string
	Code        int
}
