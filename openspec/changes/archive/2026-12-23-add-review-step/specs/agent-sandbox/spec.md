## MODIFIED Requirements

### Requirement: Every step's agent gets loom's prompt
The act job SHALL give a step's agent the prompt on loom's `main` for the kind of result the step hands back, a patch
or findings, in place of Claude Code's built-in system prompt. The agent SHALL get no instructions of Claude Code's
about git or pull requests.

#### Scenario: Loom's prompt
- **WHEN** the act job runs for a step
- **THEN** the model gets loom's prompt beside the step's instructions, and neither Claude Code's built-in system prompt nor its git instructions

#### Scenario: The prompt of a step that hands back findings
- **WHEN** the act job runs for a step whose result is findings
- **THEN** the model gets loom's prompt for findings, and not the one for patches
