## ADDED Requirements

### Requirement: The propose step says which language the work is in
The propose step's agent SHALL be asked to name the language of the work under `## Language` in the proposal when it isn't
the one that a file in the repository's root tells, or when the root tells several.

#### Scenario: Told to name the language
- **GIVEN** the issue names the change `count-words`
- **WHEN** the step `propose` runs for the issue
- **THEN** the agent is told `## Language`
- **AND** the agent is told `when the repository's root tells several languages`
