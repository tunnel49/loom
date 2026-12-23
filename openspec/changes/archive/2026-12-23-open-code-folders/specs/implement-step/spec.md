## RENAMED Requirements

- FROM: `### Requirement: The implement step opens the code and nothing else for change`
- TO: `### Requirement: The implement step opens the code, its configuration and its documentation`

## MODIFIED Requirements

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

## ADDED Requirements

### Requirement: The implement step's agent finds no more than its work takes
The implement step's agent SHALL be able to read, and not change, the repository's `FACTORY.md`, its Go module files
and the modules they name, and everything under `openspec/specs/` and `.github/`. Beside those and what it can
change, it SHALL find no file of the repository.

#### Scenario: What the agent finds
- **WHEN** the implement step runs for a repository that also holds a `CLAUDE.md`, OpenSpec changes and decision records under `docs/decisions/`
- **THEN** its agent finds the repository's `FACTORY.md`, `go.mod`, specs, workflows, code, tests, configuration and the pages in `docs/`, and none of those three
