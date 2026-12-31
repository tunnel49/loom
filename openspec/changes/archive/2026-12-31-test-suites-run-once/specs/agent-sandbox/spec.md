## REMOVED Requirements

### Requirement: The agent's image has jq
**Reason**: It promised a second run of `tests/run.sh` in the agent's container.
**Migration**: "The image holds the pinned jq" keeps the rest.

### Requirement: The tests in build/ find Temporal's server in the agent's container
**Reason**: It promised a second run of the tests in `build/` in the agent's container.
**Migration**: "The image holds Temporal's server" keeps the rest.

## ADDED Requirements

### Requirement: The image holds the pinned jq
`jq` SHALL be on the `PATH` in the agent's container for every Step, as part of the agent's image. The image SHALL be built only
with the `jq` whose SHA-256 loom pins.

#### Scenario: Another file in the place of jq
- **WHEN** the agent's image is built, and the file that the build gets as `jq` has another SHA-256 than the pinned one
- **THEN** the build fails, and there is no image

### Requirement: The image holds Temporal's server
The image for Go SHALL hold Temporal's local server, and `LOOM_TEMPORAL` SHALL name its program in the container of every agent that works in it.

#### Scenario: The agent starts Temporal's program
- **WHEN** the agent runs the program that `LOOM_TEMPORAL` names, with `--version`, in its container under gVisor
- **THEN** it answers with its version
