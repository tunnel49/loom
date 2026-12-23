# implement-step Specification

## Purpose

Says what the agent of the implement step is asked for, what it can see and change, and what the step
hands back.

## Requirements

### Requirement: The implement step builds one change
The implement step's agent SHALL be asked to build the change that its issue names, or what the issue itself
asks for, and nothing beyond it, with tests that show its scenarios. It SHALL NOT be told to work test-first.
The step SHALL hand back a patch with the code and its tests.

#### Scenario: An issue with one scenario
- **WHEN** the implement step runs for an issue in a Go repository that holds one scenario, and its agent writes the code and a test and runs the repository's tests
- **THEN** the tests run in the agent's container, and the patch handed back holds the code and the test and no other change

### Requirement: The implement step opens the code and nothing else for change
The implement step's agent SHALL be able to read the repository's `FACTORY.md`, its Go module files and the
modules they name, everything under `openspec/specs/`, and what loom's own tests read: `.github/`, `config/`
and `images/`. It SHALL be able to change what is under `cmd/` and `internal/`. It SHALL find no other file
of the repository, and the step's policy SHALL allow changes only where the agent can make them.

#### Scenario: What the agent finds
- **WHEN** the implement step runs for a repository that also holds a `CLAUDE.md`, workflows, OpenSpec changes and other documents
- **THEN** its agent finds the repository's `FACTORY.md`, `go.mod`, specs, workflows and code, and none of the others

#### Scenario: The agent changes the spec
- **WHEN** the implement step's agent tries to change a file under `openspec/specs/`
- **THEN** the change is refused, and the patch holds none of it

#### Scenario: The agent tests all of loom
- **WHEN** the implement step runs for loom and its agent runs `go test ./...`
- **THEN** every package is built, and every test passes or says what it lacks to run there
