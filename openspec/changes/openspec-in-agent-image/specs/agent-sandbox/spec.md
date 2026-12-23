## ADDED Requirements

### Requirement: The agent can run OpenSpec
The agent SHALL be able to run OpenSpec in its own container with no network, at the version that loom's ci validates
with. OpenSpec SHALL send no usage statistics from there.

#### Scenario: The agent validates a change
- **WHEN** the agent runs `openspec validate --all --strict --no-interactive` in a workspace whose `openspec/` folder holds a valid change
- **THEN** the command succeeds, and its output names the change and says nothing of usage statistics

#### Scenario: A change with a mistake
- **WHEN** the agent runs the same command, and a requirement in the change has no scenario
- **THEN** the command fails, and its output names the change and the requirement

#### Scenario: The agent archives a change
- **WHEN** the agent runs `openspec archive <name> -y` in a workspace where it can write to `openspec/`, on a change that adds a requirement
- **THEN** the change's folder is in `openspec/changes/archive/` and no longer in `openspec/changes/`, and the requirement is in the spec in `openspec/specs/`

#### Scenario: Another version than ci's
- **WHEN** the image's version of OpenSpec isn't the one that loom's ci validates with
- **THEN** loom's tests fail, and the message names both versions
