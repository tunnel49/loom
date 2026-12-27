## MODIFIED Requirements

### Requirement: Every step's agent gets loom's prompt
The act job SHALL give a step's agent the prompt on loom's `main` for the kind of result the step hands back, a patch,
findings, an answer or Tasks, in place of Claude Code's built-in system prompt. The agent SHALL get no instructions of Claude
Code's about git or pull requests.

#### Scenario: Loom's prompt
- **WHEN** the act job runs for a step
- **THEN** the model gets loom's prompt beside the step's instructions, and neither Claude Code's built-in system prompt nor its git instructions

#### Scenario: The prompt of a step that hands back findings
- **WHEN** the act job runs for a step whose result is findings
- **THEN** the model gets loom's prompt for findings, and not the one for patches

#### Scenario: The prompt of a step that hands back an answer
- **WHEN** the act job runs for a step whose result is an answer
- **THEN** the model gets loom's prompt for answers, and neither the one for patches nor the one for findings

#### Scenario: The prompt of a step that hands back Tasks
- **WHEN** the act job runs for a step whose result is Tasks
- **THEN** the model gets loom's prompt for Tasks, and none of the other three

## ADDED Requirements

### Requirement: A step can be given its issue's sub-issues
A step's definition SHALL be able to ask for the sub-issues. Its agent SHALL then get, after the issue, each sub-issue, open or
closed, with its number, its state, its title and its text. Title and text SHALL be left out, and the log SHALL name the writer, when
someone without Write in loom wrote them last. The only exception SHALL be a Task of the factory's: an issue of loom's that
`github-actions[bot]` was the last to write and whose text ends with the mark `<!-- loom:task`.

#### Scenario: Open and closed sub-issues
- **WHEN** a step that asks for them runs for an issue with an open sub-issue and one closed as not planned, both written by someone with Write in loom
- **THEN** the model gets the issue's title and text, and after them both sub-issues with number, title and text, the first as open and the second as closed as not planned

#### Scenario: No sub-issues
- **WHEN** a step that asks for them runs for an issue that has none
- **THEN** its agent is told "The issue has no sub-issues.", and the step runs

#### Scenario: A sub-issue that the factory filed
- **WHEN** a sub-issue in loom was opened by `github-actions[bot]` with the mark at its end, and nobody has changed it
- **THEN** the model gets its title and text

#### Scenario: A sub-issue that nobody vouches for
- **WHEN** a sub-issue was last written by someone without Write in loom, by `github-actions[bot]` without the mark, or by it with the mark but in another repository
- **THEN** the model gets its number and state and neither its title nor its text, and the prepare job's log names who wrote it and nothing of what they wrote

#### Scenario: Sub-issues that can't be read
- **WHEN** GitHub refuses the sub-issues, or the role of someone who wrote one
- **THEN** the prepare job fails, its log holds GitHub's own message, and nothing is uploaded
