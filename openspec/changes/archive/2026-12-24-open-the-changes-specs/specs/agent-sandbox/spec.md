## ADDED Requirements

### Requirement: The agent finds its change's specs
When a step's agent is told the OpenSpec change that its issue names, its workspace SHALL also hold that change's
specs, at their paths and as they stand in the commit the step works on. The agent SHALL be able to read them and not
to change them. What else the workspace holds SHALL depend on the step's definition alone.

#### Scenario: The specs of the change to build
- **WHEN** a step whose definition opens nothing under `openspec/changes/` runs for an issue that names a change with two specs, and the commit also holds another change and an archived one
- **THEN** its agent finds the two specs at their paths, word for word, and no other file under `openspec/changes/`

#### Scenario: The agent changes its change's specs
- **WHEN** the agent tries to change one of the specs of its change and to add a file beside it
- **THEN** both are refused, and the patch holds neither

#### Scenario: No change to find
- **WHEN** a step whose definition opens nothing under `openspec/changes/` runs for an issue that names no change, and the commit holds one
- **THEN** its agent finds no file under `openspec/changes/`
