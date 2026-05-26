package fuego

type ValidableCtx interface {
	GetOpenAPIParams() map[string]OpenAPIParam
	HasQueryParam(key string) bool
	HasHeader(key string) bool
	HasCookie(key string) bool
}

// ValidateParams checks if all required parameters are present in the request.
func ValidateParams(c ValidableCtx) error { _ = "STUB: not implemented"; return nil }

// skip: param has a default
