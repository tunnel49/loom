# fix-step Specification

## Purpose

Says what the agent of the step `fix` is asked for when a pull request that the factory opened has to be put right, what
it is told, and what it can see and change.

## Requirements

### Requirement: The fix step works on a pull request of the factory's
The fix step SHALL work only on the newest commit of an open pull request to `main` that finalize opened for the
step's issue from a branch of the step `implement`. For any other commit, and with no issue, the run SHALL stop before
the agent starts.

#### Scenario: A pull request the factory opened
- **WHEN** the fix step runs for issue 7 of loom-e2e and the newest commit of the open pull request that the step `implement` opened for it, and someone with Write in loom has written a comment there since
- **THEN** the agent gets the files of that commit

#### Scenario: A commit that is no such pull request's
- **WHEN** the fix step runs for a commit that is `main`'s newest, or an older one of the pull request, or the newest of a pull request that a person opened, that is closed, or that is another issue's
- **THEN** the prepare job fails, its log names the commit and says that no open pull request of the factory's for that issue ends in it, and nothing is uploaded

### Requirement: The fix step's agent is told what people wrote on the pull request
The fix step's agent SHALL get, after what the step `implement` is told of the issue, each comment on the pull request,
each comment on a line of it and each review's text that was last written after the pull request's newest commit. Each
SHALL come word for word, the oldest first, with who wrote it, and with its file and line if it has them.

#### Scenario: Comments on a pull request
- **WHEN** someone with Write in loom has written a comment on the pull request, a review and a comment on line 12 of `internal/tally/tally.go`, all after its newest commit, and the issue names a change
- **THEN** the model gets the step's instructions, after them the change's proposal, specs and task list, and last the three texts, the third with its file and line

#### Scenario: Comments from before the newest commit
- **WHEN** a pull request has a comment from before its newest commit and another from after it, both by someone with Write in loom
- **THEN** the model gets the second and not the first

#### Scenario: Comments that can't be read
- **WHEN** GitHub refuses the pull request, its comments or the role of someone who wrote one
- **THEN** the prepare job fails, its log holds GitHub's own message, and nothing is uploaded

### Requirement: Only what someone with Write in loom wrote reaches the fix step's agent
A text on the pull request that someone without at least the role Write in loom was the last to write SHALL be left out,
and the prepare job's log SHALL name whose it was.

#### Scenario: Someone without Write
- **WHEN** a pull request has a comment by someone with Write in loom, one by someone without it, one by an App, and one by someone with Write that someone without it was the last to change
- **THEN** the model gets the first alone, and the prepare job's log names who wrote the others and none of their text

### Requirement: The fix step needs something to fix
When nobody has said what to fix and no check has failed, the run SHALL stop before the agent starts.

#### Scenario: Nothing to fix
- **WHEN** nobody with Write in loom has written on the pull request since its newest commit, and none of that commit's checks has failed
- **THEN** the prepare job fails, its log links the pull request, says that nothing on it says what to fix and names the checks that are still running, and nothing is uploaded

### Requirement: The fix step can change what the implement step can
The fix step's agent SHALL be able to read and change the same files as the implement step's, and the step's policy SHALL
allow the same changes.

#### Scenario: The two definitions
- **WHEN** the definitions of `fix` and `implement` on loom's `main` are compared
- **THEN** they open the same files for reading and for change, and allow the same changes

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
