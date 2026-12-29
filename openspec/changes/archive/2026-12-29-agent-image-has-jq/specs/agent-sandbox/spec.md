## ADDED Requirements

### Requirement: The agent's image has jq
`jq` SHALL be on the `PATH` in the agent's container for every Step, as part of the agent's image. The image SHALL be built only
with the `jq` whose SHA-256 loom pins. With loom's whole repository in the workspace, each test of `tests/run.sh` SHALL have the
same result in that container as in ci.

#### Scenario: Loom's setup tests in the agent's container
- **WHEN** the agent runs `tests/run.sh` in its container under gVisor, with the whole repository of loom in its workspace, at a commit whose setup tests pass in ci
- **THEN** every test passes, and the run ends without an error

#### Scenario: Another file in the place of jq
- **WHEN** the agent's image is built, and the file that the build gets as `jq` has another SHA-256 than the pinned one
- **THEN** the build fails, and there is no image
