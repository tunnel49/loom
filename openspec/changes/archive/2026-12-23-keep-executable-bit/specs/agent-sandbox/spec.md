## ADDED Requirements

### Requirement: Scripts in the commit stay executable
A file that is executable in the step's commit SHALL be executable in the agent's workspace, whether the
agent may change it or only read it.

#### Scenario: A script in the commit
- **WHEN** the step's definition opens a script that is executable in the commit
- **THEN** the agent can run it, and can change it only if the definition makes it writable
