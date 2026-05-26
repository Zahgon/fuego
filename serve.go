package fuego

import (
	"context"
	"net/http"
)

// Run starts the server.
// It is blocking.
// It returns an error if the server could not start (it could not bind to the port for example).
// It also generates the OpenAPI spec and outputs it to a file, the UI, and a handler (if enabled).
func (s *Server) Run() error { _ = "STUB: not implemented"; return nil }

// RunContext runs [Run] but with Context.
// When context is canceled the server is shutdown.
func (s *Server) RunContext(ctx context.Context) error { _ = "STUB: not implemented"; return nil }

// RunTLS starts the server with a TLS listener.
// It is blocking.
// It returns an error if the server could not start (it could not bind to the port for example).
// It also generates the OpenAPI spec and outputs it to a file, the UI, and a handler (if enabled).
func (s *Server) RunTLS(certFile, keyFile string) error { _ = "STUB: not implemented"; return nil }

// RunTLSContext runs [RunTLS] but with Context.
// When context is canceled the server is shutdown.
func (s *Server) RunTLSContext(ctx context.Context, certFile, keyFile string) error {
	_ = "STUB: not implemented"
	return nil
}

// serveWithContext runs the server and shuts it down when the context is canceled.
func (s *Server) serveWithContext(ctx context.Context, serve func() error) error {
	_ = "STUB: not implemented"
	return nil
}

func (s *Server) setup() error { _ = "STUB: not implemented"; return nil }

func (s *Server) setupDefaultListener() error { _ = "STUB: not implemented"; return nil }

func (s *Server) printStartupMessage() { _ = "STUB: not implemented"; return }

func (s *Server) proto() string { _ = "STUB: not implemented"; return "" }

func (s *Server) url() string { _ = "STUB: not implemented"; return "" }

// HTTPHandler converts a Fuego controller into a http.HandlerFunc.
// Uses Server for configuration.
// Uses Route for route configuration. Optional.
func HTTPHandler[ReturnType, Body, Params any](s *Server, controller func(c Context[Body, Params]) (ReturnType, error), route BaseRoute) http.HandlerFunc {
	_ = "STUB: not implemented"
	return *new(http.HandlerFunc)
}

// CONTEXT INITIALIZATION

// ContextFlowable contains the logic for the flow of a Fuego controller.
// Extends [ContextWithBody] with methods not exposed in the Controllers.
type ContextFlowable[B, P any] interface {
	Context[B, P]

	// SetDefaultStatusCode sets the status code of the response defined in the options.
	SetDefaultStatusCode()
	// Serialize serializes the given data to the response.
	Serialize(data any) error
	// SerializeError serializes the given error to the response.
	SerializeError(err error)
}

// Flow is generic handler for Fuego controllers.
func Flow[B, T, P any](s *Engine, ctx ContextFlowable[B, P], controller func(c Context[B, P]) (T, error)) {
	_ = "STUB: not implemented"
	return
}

// PARAMS VALIDATION

// CONTROLLER

// TRANSFORM OUT

// SERIALIZATION

// check if err isNil. If error is of kind pointer
// check if that is nil.
func isNilError(err error) bool { _ = "STUB: not implemented"; return false }
