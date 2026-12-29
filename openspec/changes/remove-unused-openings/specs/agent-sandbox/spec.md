## REMOVED Requirements

### Requirement: Localhost works inside the sandbox's containers
**Reason**: It also speaks of the container in which the agent had the tests run. There is no such container any more: the
agent runs the tests in its own.
**Migration**: "Localhost works inside the agent's container" takes its place. A test that starts a local server is in "The
agent builds and tests Go itself", scenario "The agent tests a Go module".

### Requirement: Go tests run without a network
**Reason**: It is about tests that the agent asked for. The agent runs them itself.
**Migration**: "The agent builds and tests Go itself" says the same of the agent's own container, and takes over the scenario
"A Go module that names a newer toolchain".

## ADDED Requirements

### Requirement: Localhost works inside the agent's container
A program in the agent's container SHALL be able to listen on localhost and be reached there by other programs in the
same container. That localhost SHALL be the container's own: nothing listening on the host's SHALL be reachable through
it, and it SHALL open no way to any other host.

#### Scenario: A local server in the agent's container
- **WHEN** a program in the agent's container listens on `127.0.0.1` and another one there connects to it
- **THEN** the connection succeeds and the second gets the first one's answer

#### Scenario: A server on the host's localhost
- **WHEN** a program in the agent's container connects to a port on `127.0.0.1` where a server on the host listens
- **THEN** the connection fails and the host's server sees none

#### Scenario: Another host
- **WHEN** a program in the agent's container connects to an IP address outside its container
- **THEN** the connection fails

## MODIFIED Requirements

### Requirement: The agent builds and tests Go itself
The agent SHALL be able to build, run and test a Go module in its own container, from a cold start and with
no network, also one that needs other modules or whose tests run git.

#### Scenario: The agent tests a Go module
- **WHEN** the agent runs `go test` in its workspace on a module that uses only the standard library, one of whose tests starts a local server
- **THEN** the module is built, its tests run, and the agent gets their results

#### Scenario: A Go module that names a newer toolchain
- **WHEN** the agent runs `go test` on a module whose `go.mod` suggests a toolchain newer than the image's, and the image's Go is new enough for its `go` line
- **THEN** its tests run with the image's Go, and nothing is downloaded

#### Scenario: The agent runs a Go program twice
- **WHEN** the agent runs the module's program with `go run`, and then again
- **THEN** the program runs both times

#### Scenario: A Go module that needs another module
- **WHEN** the agent runs `go test` on a module that uses another one, which the prepare job handed on
- **THEN** both are built, the tests run, and the agent gets their results

#### Scenario: A test that runs git
- **WHEN** the agent runs a test that makes a git repository in a temporary folder and commits to it
- **THEN** the test passes

#### Scenario: git at the workspace's root
- **WHEN** the agent runs `git init` at the root of its workspace, which the step's definition doesn't make writable
- **THEN** it is refused, and the patch is made as if it hadn't tried
