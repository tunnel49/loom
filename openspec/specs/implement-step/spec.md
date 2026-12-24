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

### Requirement: The implement step opens the code, its configuration and its documentation
The implement step's agent SHALL be able to change what is under `cmd/`, `internal/`, `tests/`, `tofu/`, `config/`,
`images/` and `apps/`, and the repository's `README.md` and the Markdown pages directly in `docs/`. The step's policy
SHALL allow changes only where the agent can make them.

#### Scenario: What the agent can change
- **WHEN** the implement step's agent tries to change every file it finds
- **THEN** the patch changes those under `cmd/`, `internal/`, `tests/`, `tofu/`, `config/`, `images/` and `apps/`, `README.md` and the pages in `docs/`, and leaves `FACTORY.md`, `go.mod`, `go.sum`, the specs and `.github/` as they were

#### Scenario: The agent changes the spec
- **WHEN** the implement step's agent tries to change a file under `openspec/specs/`
- **THEN** the change is refused, and the patch holds none of it

#### Scenario: The agent tests all of loom
- **WHEN** the implement step runs for loom and its agent runs `go test ./...`
- **THEN** every package is built, and every test passes or says what it lacks to run there

### Requirement: The implement step's agent finds no more than its work takes
The implement step's agent SHALL be able to read, and not change, the repository's `FACTORY.md`, its Go module files
and the modules they name, everything under `openspec/specs/` and `.github/`, and the specs of the change that its
issue names. Beside those and what it can change, it SHALL find no file of the repository.

#### Scenario: What the agent finds
- **WHEN** the implement step runs for an issue that names no change, in a repository that also holds a `CLAUDE.md`, OpenSpec changes and decision records under `docs/decisions/`
- **THEN** its agent finds the repository's `FACTORY.md`, `go.mod`, specs, workflows, code, tests, configuration and the pages in `docs/`, and none of those three

#### Scenario: What the agent finds of its change
- **WHEN** the implement step runs for an issue that names a change, in a repository that holds that change with its design, and another change
- **THEN** its agent finds the specs of the change it builds beside what it finds otherwise, and neither the change's proposal, design and task list as files nor the other change

### Requirement: The implement step opens the module in build/
Where a repository has a Go module of its own in `build/`, the implement step's agent SHALL be able to change and add
Go files directly in `build/` and anything under `build/cmd/`, and to build and test that module. It SHALL be able to
read, and not change, the module's `go.mod`, its `go.sum` and the modules they name.

#### Scenario: The agent changes the module in build/
- **WHEN** the module in `build/` uses another module, and the implement step's agent changes a Go file there, adds a test beside it and runs `go test ./...` in `build/`
- **THEN** the module is built, its tests run, the agent gets their results, and the patch holds the two files and no other change

#### Scenario: The agent changes a dependency
- **WHEN** the implement step's agent tries to change `build/go.mod` and a file of a module that it names
- **THEN** both changes are refused, and the patch holds neither
