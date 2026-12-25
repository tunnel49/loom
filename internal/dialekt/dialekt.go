// Package dialekt runs specifications (loom#762).
package dialekt

// Gherkin's parser is here before the code that uses it, since the factory's agent can't fetch a module.
import (
	_ "github.com/cucumber/gherkin/go/v42"
	_ "github.com/cucumber/messages/go/v34"
)
