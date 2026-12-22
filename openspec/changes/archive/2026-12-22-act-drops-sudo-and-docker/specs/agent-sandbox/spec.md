## ADDED Requirements

### Requirement: The agent runs on a machine without sudo or Docker
Once its machine is set up, the act job SHALL remove its own user's sudo and stop Docker, for the
rest of the job. It SHALL open the workspace and start the agent's container only when that user
can neither use sudo nor reach Docker.

#### Scenario: After the setup
- **WHEN** the act job's machine is set up and sudo and Docker have been removed
- **THEN** the job's user is refused sudo and can't reach Docker, and can still start the agent's container under gVisor

#### Scenario: Sudo is still there
- **WHEN** the job's user can still use sudo after the setup
- **THEN** the job fails before it opens the workspace, no container starts, and its log says that sudo is still available

#### Scenario: Docker is still there
- **WHEN** the job's user can still reach Docker after the setup
- **THEN** the job fails before it opens the workspace, no container starts, and its log says that Docker is still available
