// Package internal provides a common context for all adaptors (net/http, gin, echo, etc...)
// It is used to share common functionality between all adaptors.
// It is not intended to be used directly by the user.
package internal

import (
	"context"
	"net/url"
	"time"
)

type OpenAPIParam struct {
	Name        string
	Description string

	// Default value for the parameter.
	// Type is checked at start-time.
	Default  any
	Example  string
	Examples map[string]any
	Type     ParamType

	// integer, string, bool
	GoType string

	// Status codes for which this parameter is required.
	// Only used for response parameters.
	// If empty, it is required for 200 status codes.
	StatusCodes []int

	Required bool
	Nullable bool
}

// CommonContext is a base context shared by all adaptors (net/http, gin, echo, etc...)
type CommonContext[B any] struct {
	CommonCtx context.Context

	UrlValues     url.Values
	OpenAPIParams map[string]OpenAPIParam // list of expected query parameters (declared in the OpenAPI spec)

	// default status code for the response
	DefaultStatusCode int
}

type ParamType string // Query, Header, Cookie

// GetOpenAPIParams returns the OpenAPI parameters declared in the OpenAPI spec.
func (c CommonContext[B]) GetOpenAPIParams() map[string]OpenAPIParam {
	_ = "STUB: not implemented"
	return nil
}

func (c CommonContext[B]) Context() context.Context {
	_ = "STUB: not implemented"
	return *

	// Deadline implements the context interface via [net/http.Request.Context]
	new(context.Context)
}

func (c CommonContext[B]) Deadline() (deadline time.Time, ok bool) {
	_ = "STUB: not implemented"
	return *new(time.Time), false
}

// Done implements the context interface via [net/http.Request.Context]
func (c CommonContext[B]) Done() <-chan struct{} { _ = "STUB: not implemented"; return nil }

// Err implements the context interface via [net/http.Request.Context]
func (c CommonContext[B]) Err() error { _ = "STUB: not implemented"; return nil }

// Value implements the context interface via [net/http.Request.Context]
func (c CommonContext[B]) Value(key any) any { _ = "STUB: not implemented"; return *new(any) }

// QueryParams returns the query parameters of the request. It is a shortcut for c.Req.URL.Query().
func (c CommonContext[B]) QueryParams() url.Values {
	_ = "STUB: not implemented"
	return *

	// HasQueryParam returns true if the query parameter with the given name exists.
	new(url.Values)
}

func (c CommonContext[B]) HasQueryParam(name string) bool { _ = "STUB: not implemented"; return false }

// QueryParam returns the query parameter with the given name.
// If it does not exist, it returns an empty string, unless there is a default value declared in the OpenAPI spec.
//
// Example:
//
//	fuego.Get(s, "/test", myController,
//	  option.Query("name", "Name", param.Default("hey"))
//	)
func (c CommonContext[B]) QueryParam(name string) string { _ = "STUB: not implemented"; return "" }

func (c CommonContext[B]) QueryParamIntErr(name string) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

type QueryParamNotFoundError struct {
	ParamName string
}

func (e QueryParamNotFoundError) Error() string { _ = "STUB: not implemented"; return "" }

func (e QueryParamNotFoundError) StatusCode() int { _ = "STUB: not implemented"; return 0 }

func (e QueryParamNotFoundError) DetailMsg() string { _ = "STUB: not implemented"; return "" }

type QueryParamInvalidTypeError struct {
	Err          error
	ParamName    string
	ParamValue   string
	ExpectedType string
}

func (e QueryParamInvalidTypeError) Error() string { _ = "STUB: not implemented"; return "" }

func (e QueryParamInvalidTypeError) StatusCode() int { _ = "STUB: not implemented"; return 0 }

func (e QueryParamInvalidTypeError) DetailMsg() string { _ = "STUB: not implemented"; return "" }

// QueryParamArr returns an slice of string from the given query parameter.
func (c CommonContext[B]) QueryParamArr(name string) []string {
	_ = "STUB: not implemented"
	return nil
}

// QueryParamInt returns the query parameter with the given name as an int.
// If it does not exist, it returns the default value declared in the OpenAPI spec.
// For example, if the query parameter is declared as:
//
//	fuego.Get(s, "/test", myController,
//	  option.QueryInt("page", "Page number", param.Default(1))
//	)
//
// and the query parameter does not exist, it will return 1.
// If the query parameter does not exist and there is no default value, or if it is not an int, it returns 0.
func (c CommonContext[B]) QueryParamInt(name string) int { _ = "STUB: not implemented"; return 0 }

// QueryParamBoolErr returns the query parameter with the given name as a bool.
// If the query parameter does not exist or is not a bool, it returns the default value declared in the OpenAPI spec.
// For example, if the query parameter is declared as:
//
//	fuego.Get(s, "/test", myController,
//	  option.QueryBool("is_ok", "Is OK?", param.Default(true))
//	)
//
// and the query parameter does not exist in the HTTP request, it will return true.
// Accepted values are defined as [strconv.ParseBool]
func (c CommonContext[B]) QueryParamBoolErr(name string) (bool, error) {
	_ = "STUB: not implemented"
	return false, nil
}

// QueryParamBool returns the query parameter with the given name as a bool.
// If the query parameter does not exist or is not a bool, it returns false.
// Accepted values are defined as [strconv.ParseBool]
// Example:
//
//	fuego.Get(s, "/test", myController,
//	  option.QueryBool("is_ok", "Is OK?", param.Default(true))
//	)
//
// and the query parameter does not exist in the HTTP request, it will return true.
func (c CommonContext[B]) QueryParamBool(name string) bool { _ = "STUB: not implemented"; return false }
