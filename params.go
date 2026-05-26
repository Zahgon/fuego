package fuego

import (
	"regexp"
)

var pathParamRegex = regexp.MustCompile(`{(.+?)}`)

// parsePathParams gives the list of path parameters in a path.
// Example : /item/{user}/{id} -> [user, id]
func parsePathParams(path string) []string { _ = "STUB: not implemented"; return nil }
