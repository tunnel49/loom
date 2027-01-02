## REMOVED Requirements

### Requirement: The implement step opens the code, its configuration and its documentation
**Reason**: Its scenario "The agent tests all of loom" is about loom's own tests, which a user of loom can't observe.
**Migration**: "The implement step's agent can change the code, its configuration and its documentation" keeps the rest, word for word.

## ADDED Requirements

### Requirement: The implement step's agent can change the code, its configuration and its documentation
The implement step's agent SHALL be able to change what is under `cmd/`, `internal/`, `tests/`, `tofu/`, `config/`,
`images/` and `apps/`, and the repository's `README.md` and the Markdown pages directly in `docs/`. The step's policy
SHALL allow changes only where the agent can make them.

#### Scenario: What the agent can change
- **WHEN** the implement step's agent tries to change every file it finds
- **THEN** the patch changes those under `cmd/`, `internal/`, `tests/`, `tofu/`, `config/`, `images/` and `apps/`, `README.md` and the pages in `docs/`, and leaves `FACTORY.md`, `go.mod`, `go.sum`, the specs and `.github/` as they were

#### Scenario: The agent changes the spec
- **WHEN** the implement step's agent tries to change a file under `openspec/specs/`
- **THEN** the change is refused, and the patch holds none of it
