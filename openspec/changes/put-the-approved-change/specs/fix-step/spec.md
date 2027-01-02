## MODIFIED Requirements

### Requirement: The fix step needs something to fix
When nobody has said what to fix, no thread of the factory's reviewers is open, no check has failed and the pull request has the
change that was approved last, if there is one (spec approved-change), the run SHALL stop before the agent starts.

#### Scenario: Nothing to fix
- **WHEN** nobody with Write in loom has written on the pull request since its newest commit, the factory's App has no open thread there, none of that commit's checks has failed, and its Task has no approved change or the commit has it as it was approved last
- **THEN** the prepare job fails, its log links the pull request, says that nothing on it says what to fix and names the checks that are still running, and nothing is uploaded

#### Scenario: Only the approval is new
- **WHEN** nobody has written on the pull request, it has no open thread and no failed check, and its Task was approved again with another change since its newest commit
- **THEN** the agent starts, and is told the change as it was approved last
