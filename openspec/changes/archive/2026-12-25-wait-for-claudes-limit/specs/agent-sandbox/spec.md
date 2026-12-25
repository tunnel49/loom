## ADDED Requirements

### Requirement: The act job says when Claude's limit stopped its agent
When Claude Code fails and the last limits it gave are a refusal, the job's error on the run page SHALL hold the sentence
"Claude's limit is used up until 2026-12-24T07:00:00Z.", with the time in UTC at which that limit resets. When Claude Code
gave no such time, the sentence SHALL be "Claude's limit is used up.". The error SHALL hold neither in any other case.

#### Scenario: The limit stops the agent
- **WHEN** Claude Code gives a refusal by the 5-hour limit, which resets at 1798095600, and exits with status 1
- **THEN** the job fails, and its error holds "Claude's limit is used up until 2026-12-24T07:00:00Z." beside Claude Code's own reason

#### Scenario: No time
- **WHEN** Claude Code gives a refusal without the time at which the limit resets, or with one that isn't a number, and exits with status 1
- **THEN** the job fails, and its error holds "Claude's limit is used up."

#### Scenario: The agent goes on after a refusal
- **WHEN** Claude Code gives a refusal, later gives the limits as allowed, and then exits with status 1
- **THEN** the job fails, and its error says nothing of the limit

#### Scenario: Extra usage pays
- **WHEN** Claude Code gives a refusal, says with it that the subscription's extra usage pays, and exits with status 1 later for another reason
- **THEN** the job fails with that reason, and its error says nothing of the limit

#### Scenario: The agent finishes after a refusal
- **WHEN** Claude Code gives a refusal and ends with success
- **THEN** the job succeeds, and its run page says nothing of the limit
