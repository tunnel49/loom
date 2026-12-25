## MODIFIED Requirements

### Requirement: The fix step needs something to fix
When nobody has said what to fix and no check has failed, the run SHALL stop before the agent starts.

#### Scenario: Nothing to fix
- **WHEN** nobody with Write in loom has written on the pull request since its newest commit, and none of that commit's checks has failed
- **THEN** the prepare job fails, its log links the pull request, says that nothing on it says what to fix and names the checks that are still running, and nothing is uploaded

## ADDED Requirements

### Requirement: The fix step's agent is told which checks failed
The fix step's agent SHALL get, after what people wrote on the pull request, the name of every check that failed or ran
out of time in its latest run on the pull request's newest commit, and the log of each that ran in GitHub Actions. Of a
log over 32 KiB it SHALL get the end, from the start of a line, and be told that the beginning is left out.

#### Scenario: A failed check
- **WHEN** the fix step runs for a pull request whose check `ci` failed and whose check `pr-title` passed, and nobody has written on it
- **THEN** the model gets the name `ci` and that job's log after the change, and nothing of `pr-title`

#### Scenario: A long log
- **WHEN** the failed check's log is longer than 32 KiB
- **THEN** the model gets its last lines, at most 32 KiB of them and each whole, and is told that the beginning is left out

#### Scenario: A check that was run again
- **WHEN** a check failed on the commit, was run again and passed
- **THEN** the model gets nothing of it

#### Scenario: A failed check outside GitHub Actions
- **WHEN** a check that an App made without GitHub Actions has failed
- **THEN** the model gets its name and is told that it has no log

#### Scenario: A log that can't be read
- **WHEN** GitHub refuses the checks or a failed one's log
- **THEN** the prepare job fails, its log holds GitHub's own message, and nothing is uploaded
