package fuego

// A ParamOption configures OpenAPI properties of [OpenAPIParam]
// i.e path/query parameters, cookies, and headers
type ParamOption = func(param *OpenAPIParam)

func ParamRequired() ParamOption { _ = "STUB: not implemented"; return *new(ParamOption) }

func ParamNullable() ParamOption { _ = "STUB: not implemented"; return *new(ParamOption) }

func ParamString() ParamOption { _ = "STUB: not implemented"; return *new(ParamOption) }

func ParamInteger() ParamOption { _ = "STUB: not implemented"; return *new(ParamOption) }

func ParamBool() ParamOption { _ = "STUB: not implemented"; return *new(ParamOption) }

func ParamDescription(description string) ParamOption {
	_ = "STUB: not implemented"
	return *new(ParamOption)
}

func ParamDefault(value any) ParamOption { _ = "STUB: not implemented"; return *new(ParamOption) }

// ParamExample adds an example to the parameter. As per the OpenAPI 3.0 standard, the example must be given a name.
func ParamExample(exampleName string, value any) ParamOption {
	_ = "STUB: not implemented"
	return *new(ParamOption)
}

// ParamStatusCodes sets the status codes for which this parameter is required.
// Only used for response parameters.
// If empty, it is required for 200 status codes.
func ParamStatusCodes(codes ...int) ParamOption {
	_ = "STUB: not implemented"
	return *new(ParamOption)
}
