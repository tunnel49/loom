## ADDED Requirements

### Requirement: The fix step's agent asks for what a stand-in lacks
The fix step's agent SHALL be told the same as the implement step's of what to do when a stand-in lacks something that its
work needs.

#### Scenario: What the fix step's agent is told
- **WHEN** the fix step runs for a pull request of the factory's
- **THEN** the model gets the same words on it as in the step `implement`, with the step's instructions
