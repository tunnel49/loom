## ADDED Requirements

### Requirement: A command that hangs is stopped
A command that the agent runs SHALL be stopped when it passes its time limit. The agent SHALL be told so
and go on, and the step SHALL NOT wait for the command when the agent is done.

#### Scenario: A command that hangs
- **WHEN** a command that the agent runs doesn't end within its time limit
- **THEN** it is stopped, the agent is told that it timed out and goes on, and the patch is made as soon as the agent is done, with nothing that the command would have changed later
