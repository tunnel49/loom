## MODIFIED Requirements

### Requirement: The implement step opens the code, its configuration and its documentation
The implement step's agent SHALL be able to change what is under `cmd/`, `internal/`, `tests/`, `config/`, `images/` and
`apps/`, and the repository's `README.md` and the Markdown pages directly in `docs/`. The step's policy SHALL allow
changes only where the agent can make them.

#### Scenario: What the agent can change
- **WHEN** the implement step's agent tries to change every file it finds
- **THEN** the patch changes those under `cmd/`, `internal/`, `tests/`, `config/`, `images/` and `apps/`, `README.md` and the pages in `docs/`, and leaves `FACTORY.md`, `go.mod`, `go.sum`, the specs, `tofu/` and `.github/` as they were

#### Scenario: The agent changes the spec
- **WHEN** the implement step's agent tries to change a file under `openspec/specs/`
- **THEN** the change is refused, and the patch holds none of it

#### Scenario: The agent tests all of loom
- **WHEN** the implement step runs for loom and its agent runs `go test ./...`
- **THEN** every package is built, and every test passes or says what it lacks to run there

### Requirement: The implement step's agent finds no more than its work takes
The implement step's agent SHALL be able to read, and not change, the repository's `FACTORY.md`, its Go module files
and the modules they name, everything under `openspec/specs/`, `tofu/` and `.github/`, and the specs of the change that
its issue names. Beside those and what it can change, it SHALL find no file of the repository.

#### Scenario: What the agent finds
- **WHEN** the implement step runs for an issue that names no change, in a repository that also holds a `CLAUDE.md`, OpenSpec changes and decision records under `docs/decisions/`
- **THEN** its agent finds the repository's `FACTORY.md`, `go.mod`, specs, workflows, code, tests, configuration, the files under `tofu/` and the pages in `docs/`, and none of those three

#### Scenario: What the agent finds of its change
- **WHEN** the implement step runs for an issue that names a change, in a repository that holds that change with its design, and another change
- **THEN** its agent finds the specs and the task list of the change it builds beside what it finds otherwise, and neither the change's proposal and design as files nor the other change

#### Scenario: A test that reads tofu/
- **WHEN** a Go test under `tests/` reads a file under `tofu/`, and the implement step's agent runs that test, and tries to change the file and to add another beside it
- **THEN** the test passes, the change and the new file are refused, and the patch holds neither
