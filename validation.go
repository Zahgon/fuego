package fuego

import (
	"github.com/go-playground/validator/v10"
)

// explainError translates a validator error into a human readable string.
func explainError(err validator.FieldError) string { _ = "STUB: not implemented"; return "" }

var v = validator.New()

func validate(a any) error { _ = "STUB: not implemented"; return nil }

// this check is only needed when your code could produce an
// invalid value for validation such as interface with nil value
