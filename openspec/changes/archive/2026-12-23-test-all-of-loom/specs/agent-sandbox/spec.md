## MODIFIED Requirements

### Requirement: Go tests run without a network
The sandbox SHALL build and test a Go module with what the agent's image and the workspace hold, from a cold
start and with no network.

#### Scenario: A Go module that uses only the standard library
- **WHEN** the agent asks for the tests in a repository that is such a module
- **THEN** the module is built and its tests run, and the agent gets their results

#### Scenario: A Go module that names a newer toolchain
- **WHEN** the module's `go.mod` suggests a toolchain newer than the image's, and the image's Go is new enough for its `go` line
- **THEN** its tests run with the image's Go, and nothing is downloaded

### Requirement: The agent builds and tests Go itself
The agent SHALL be able to build, run and test a Go module in its own container, from a cold start and with
no network, also one that needs other modules or whose tests run git.

#### Scenario: The agent tests a Go module
- **WHEN** the agent runs `go test` in its workspace on a module that uses only the standard library, one of whose tests starts a local server
- **THEN** the module is built, its tests run, and the agent gets their results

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
