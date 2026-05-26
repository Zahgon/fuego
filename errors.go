package fuego

import (
	"context"
)

// ErrorWithStatus is an interface that can be implemented by an error to provide
// a status code
type ErrorWithStatus interface {
	error
	StatusCode() int
}

// ErrorWithDetail is an interface that can be implemented by an error to provide
// an additional detail message about the error
type ErrorWithDetail interface {
	error
	DetailMsg() string
}

type ErrorWithTitle interface {
	error
	ErrorTitle() string
}

// HTTPError is the error response used by the serialization part of the framework.
type HTTPError struct {
	// Developer readable error message. Not shown to the user to avoid security leaks.
	Err error `json:"-" xml:"-" yaml:"-"`
	// URL of the error type. Can be used to lookup the error in a documentation
	Type string `json:"type,omitempty" xml:"type,omitempty" yaml:"type,omitempty" description:"URL of the error type. Can be used to lookup the error in a documentation"`
	// Short title of the error
	Title string `json:"title,omitempty" xml:"title,omitempty" yaml:"title,omitempty" description:"Short title of the error"`
	// HTTP status code. If using a different type than [HTTPError], for example [BadRequestError], this will be automatically overridden after Fuego error handling.
	Status int `json:"status,omitempty" xml:"status,omitempty" yaml:"status,omitempty" description:"HTTP status code" example:"403"`
	// Human readable error message
	Detail   string      `json:"detail,omitempty" xml:"detail,omitempty" yaml:"detail,omitempty" description:"Human readable error message"`
	Instance string      `json:"instance,omitempty" xml:"instance,omitempty" yaml:"instance,omitempty"`
	Errors   []ErrorItem `json:"errors,omitempty" xml:"errors,omitempty" yaml:"errors,omitempty"`
}

type ErrorItem struct {
	More   map[string]any `json:"more,omitempty" xml:"more,omitempty" description:"Additional information about the error"`
	Name   string         `json:"name" xml:"name" description:"For example, name of the parameter that caused the error"`
	Reason string         `json:"reason" xml:"reason" description:"Human readable error message"`
}

// PublicError returns a human readable error message.
// It ignores the underlying error for security and only returns the status code, title and detail.
func (e HTTPError) PublicError() string { _ = "STUB: not implemented"; return "" }

func (e HTTPError) Error() string { _ = "STUB: not implemented"; return "" }

func (e HTTPError) StatusCode() int { _ = "STUB: not implemented"; return 0 }

func (e HTTPError) DetailMsg() string { _ = "STUB: not implemented"; return "" }

func (e HTTPError) ErrorTitle() string { _ = "STUB: not implemented"; return "" }

func (e HTTPError) Unwrap() error {
	_ = "STUB: not implemented"

	// BadRequestError is an error used to return a 400 status code.
	return nil
}

type BadRequestError HTTPError

var _ ErrorWithStatus = BadRequestError{}

func (e BadRequestError) Error() string { _ = "STUB: not implemented"; return "" }

func (e BadRequestError) StatusCode() int { _ = "STUB: not implemented"; return 0 }

func (e BadRequestError) Unwrap() error {
	_ = "STUB: not implemented"

	// NotFoundError is an error used to return a 404 status code.
	return nil
}

type NotFoundError HTTPError

var _ ErrorWithStatus = NotFoundError{}

func (e NotFoundError) Error() string { _ = "STUB: not implemented"; return "" }

func (e NotFoundError) StatusCode() int { _ = "STUB: not implemented"; return 0 }

func (e NotFoundError) Unwrap() error {
	_ = "STUB: not implemented"

	// UnauthorizedError is an error used to return a 401 status code.
	return nil
}

type UnauthorizedError HTTPError

var _ ErrorWithStatus = UnauthorizedError{}

func (e UnauthorizedError) Error() string { _ = "STUB: not implemented"; return "" }

func (e UnauthorizedError) StatusCode() int { _ = "STUB: not implemented"; return 0 }

func (e UnauthorizedError) Unwrap() error {
	_ = "STUB: not implemented"

	// ForbiddenError is an error used to return a 403 status code.
	return nil
}

type ForbiddenError HTTPError

var _ ErrorWithStatus = ForbiddenError{}

func (e ForbiddenError) Error() string { _ = "STUB: not implemented"; return "" }

func (e ForbiddenError) StatusCode() int { _ = "STUB: not implemented"; return 0 }

func (e ForbiddenError) Unwrap() error {
	_ = "STUB: not implemented"

	// ConflictError is an error used to return a 409 status code.
	return nil
}

type ConflictError HTTPError

var _ ErrorWithStatus = ConflictError{}

func (e ConflictError) Error() string { _ = "STUB: not implemented"; return "" }

func (e ConflictError) StatusCode() int { _ = "STUB: not implemented"; return 0 }

func (e ConflictError) Unwrap() error {
	_ = "STUB: not implemented"

	// InternalServerError is an error used to return a 500 status code.
	return nil
}

type InternalServerError = HTTPError

// NotAcceptableError is an error used to return a 406 status code.
type NotAcceptableError HTTPError

var _ ErrorWithStatus = NotAcceptableError{}

func (e NotAcceptableError) Error() string { _ = "STUB: not implemented"; return "" }

func (e NotAcceptableError) StatusCode() int { _ = "STUB: not implemented"; return 0 }

func (e NotAcceptableError) Unwrap() error {
	_ = "STUB: not implemented"

	// ErrorHandler is the default error handler used by the framework.
	// If the error is an [HTTPError] that error is returned.
	// If the error adheres to the [ErrorWithStatus] interface
	// the error is transformed to a [HTTPError] using [HandleHTTPError].
	// If the error is not an [HTTPError] nor does it adhere to an
	// interface the error is returned as is.
	return nil
}

func ErrorHandler(ctx context.Context, err error) error { _ = "STUB: not implemented"; return nil }

// HandleHTTPError is the core logic
// of handling fuego [HTTPError]'s. This
// function takes any error and coerces it into a fuego HTTPError.
// This can be used override the default handler:
//
//	engine := fuego.NewEngine(
//		WithErrorHandler(HandleHTTPError),
//	)
//
// or
//
//	server := fuego.NewServer(
//		fuego.WithEngineOptions(
//			fuego.WithErrorHandler(HandleHTTPError),
//		),
//	)
func HandleHTTPError(ctx context.Context, err error) error { _ = "STUB: not implemented"; return nil }

// Check status code

// Check for detail

// Check for title

func castHTTPError(err error) *HTTPError { _ = "STUB: not implemented"; return nil }
