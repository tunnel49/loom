## ADDED Requirements

### Requirement: A definition can name its agent's effort
A step's definition SHALL be able to name the effort that its agent makes, as `low`, `medium`, `high`, `xhigh` or `max`, and the
act job SHALL have Claude Code run the agent at that level. For a definition that names none, the act job SHALL leave the
level to Claude Code. A definition with any other level SHALL be refused.

#### Scenario: A definition with an effort
- **WHEN** a step runs whose definition names the effort `xhigh`
- **THEN** Claude Code is started with that level

#### Scenario: A definition without one
- **WHEN** a step runs whose definition names no effort
- **THEN** Claude Code is started without a level

#### Scenario: A level that doesn't exist
- **WHEN** the prepare job runs for a step whose definition names the effort `hgih`
- **THEN** the job fails, its log has that word and the levels there are, and nothing is uploaded
