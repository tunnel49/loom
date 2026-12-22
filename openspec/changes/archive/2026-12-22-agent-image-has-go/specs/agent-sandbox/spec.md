## ADDED Requirements

### Requirement: Go tests run without a network
The sandbox SHALL build and test a Go module that uses only the standard library with what the
agent's image holds, from a cold start and with no network.

#### Scenario: A Go module that uses only the standard library
- **WHEN** the agent asks for the tests in a repository that is such a module
- **THEN** the module is built and its tests run, and the agent gets their results

#### Scenario: A Go module that names a newer toolchain
- **WHEN** the module's `go.mod` suggests a toolchain newer than the image's, and the image's Go is new enough for its `go` line
- **THEN** its tests run with the image's Go, and nothing is downloaded
