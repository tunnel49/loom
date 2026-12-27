## ADDED Requirements

### Requirement: The fix step's agent answers each open thread
The fix step's agent SHALL be told, with each open thread of the reviewers, the ID of its first comment, and SHALL be asked to
hand back for each whether it is fixed or for a person, and why. It SHALL be told that a finding it thinks is wrong, and one
that asks for something other than the approved change, are for a person.

#### Scenario: The agent is told how to answer
- **WHEN** the fix step runs for a pull request with two open threads of the reviewers
- **THEN** the model gets each thread with its ID, what the two answers mean, and a form for its result that holds its report and an answer for each thread

#### Scenario: No open threads
- **WHEN** the fix step runs for a pull request with a person's comment and no open thread of the reviewers
- **THEN** the agent's report is handed on as before, and no answers
