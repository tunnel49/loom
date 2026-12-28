## ADDED Requirements

### Requirement: The propose step follows the Task's discussion
The propose step's agent SHALL be given its Task's discussion and asked to follow what people settled there, the latest word
of a person before the Task's text, and to take what the factory or the account of Claude's sessions wrote as a suggestion until a person agrees. It SHALL be
asked to write what was settled into the change, to report where the discussion and the text differ, and to write nothing
when a question that the work can't go on without is still open.

#### Scenario: Told to follow the discussion
- **GIVEN** the issue names the change `count-words`
- **WHEN** the step `propose` runs for the issue
- **THEN** the agent is told `The Task's discussion`
- **AND** the agent is told `what a person wrote last counts`
- **AND** the agent is told `What the factory wrote is a suggestion until a person agrees`
- **AND** the agent is told `the account that Claude's sessions write with`

#### Scenario: Told to leave open questions to a person
- **GIVEN** the issue names the change `count-words`
- **WHEN** the step `propose` runs for the issue
- **THEN** the agent is told `a question that the work can't go on without is still open in the discussion`
