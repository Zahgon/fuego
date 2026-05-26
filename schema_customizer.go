package fuego

import (
	"reflect"

	"github.com/getkin/kin-openapi/openapi3"
)

// parseValidate parses the values of the validate tag
// It adds the following struct tags (tag => OpenAPI schema field):
// - validate:
//   - min=1 => min=1 (for integers)
//   - min=1 => minLength=1 (for strings)
//   - max=100 => max=100 (for integers)
//   - max=100 => maxLength=100 (for strings)
func parseValidate(tag reflect.StructTag, schema *openapi3.Schema) {
	_ = "STUB: not implemented"
	return
}

//nolint:gosec // disable G115

//nolint:gosec // disable G115

// determineFieldConstraints takes a reflect.Type and a schema,
// and determines which fields should be marked as required and nullable.
// It checks for fields that:
// - Don't have the `omitempty` JSON tag marking it as required
// - Are slices, maps, or pointers setting nullable to true
// - Have the `required` validation tag setting nullable to true and required
func determineFieldConstraints(t reflect.Type, schema *openapi3.Schema) {
	_ = "STUB: not implemented"
	return
}

// Recurse into embedded struct fields

// skip if it's a private field

// skip if properties is nil or
// no property for field. Common in xml parsing

func isReferenceType(t reflect.Kind) bool { _ = "STUB: not implemented"; return false }

// parseExample parses the "example" tag and sets the schema example.
// If the example type does not match the type of the property, it will log a warning.
func parseExample(tag reflect.StructTag, schema *openapi3.Schema) {
	_ = "STUB: not implemented"
	return
}

// parseDescriptions parses the "description" tag and adds it to the schema description.
func parseDescription(tag reflect.StructTag, schema *openapi3.Schema) {
	_ = "STUB: not implemented"
	return
}

// SchemaCustomizer parses struct tags and modifies the schema using kin-openapi3gen's
// schema customization functionality.
// It adds the following struct tags (tag => OpenAPI schema field):
// - description => description
// - example => example
// - json => nullable (if contains omitempty)
// - validate:
//   - required => required
//   - min=1 => min=1 (for integers)
//   - min=1 => minLength=1 (for strings)
//   - max=100 => max=100 (for integers)
//   - max=100 => maxLength=100 (for strings)
func SchemaCustomizer(name string, t reflect.Type, tag reflect.StructTag, schema *openapi3.Schema) error {
	_ = "STUB: not implemented"
	// Example
	return nil
}

// Validation

// Description

// After we are done parsing tags, get the required tags
