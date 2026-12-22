## ADDED Requirements

### Requirement: Every step's agent gets loom's prompt
The act job SHALL give every step's agent the same prompt, the one on loom's `main`, in place of
Claude Code's built-in system prompt. The agent SHALL get no instructions of Claude Code's about git
or pull requests.

#### Scenario: Loom's prompt
- **WHEN** the act job runs for a step
- **THEN** the model gets loom's prompt beside the step's instructions, and neither Claude Code's built-in system prompt nor its git instructions
