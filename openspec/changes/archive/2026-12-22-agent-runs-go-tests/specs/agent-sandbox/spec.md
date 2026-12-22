## ADDED Requirements

### Requirement: The agent builds and tests Go itself
The agent SHALL be able to build, run and test a Go module that uses only the standard library in
its own container, from a cold start and with no network.

#### Scenario: The agent tests a Go module
- **WHEN** the agent runs `go test` in its workspace on such a module, one of whose tests starts a local server
- **THEN** the module is built, its tests run, and the agent gets their results

#### Scenario: The agent runs a Go program twice
- **WHEN** the agent runs the module's program with `go run`, and then again
- **THEN** the program runs both times
