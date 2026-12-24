// Package checks holds the module that a step's checks are built on: rules in CEL over its result
// (openspec/changes/check-results-with-rules). The imports keep it in go.mod and in the modules that the
// factory's agent gets, until the code that uses it is there.
package checks

import (
	_ "cel.dev/cel-go/cel"
	_ "cel.dev/cel-go/ext"
)
