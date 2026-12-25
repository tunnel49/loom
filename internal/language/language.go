// Package language is a proof of concept of the language that specifications are written in (loom#762).
package language

// Gherkin's parser is here before the code that uses it, since the factory's agent can't fetch a module.
import (
	_ "github.com/cucumber/gherkin/go/v42"
	_ "github.com/cucumber/messages/go/v34"
)
