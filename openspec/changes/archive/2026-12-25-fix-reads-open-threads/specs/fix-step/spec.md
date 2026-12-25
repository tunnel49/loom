## ADDED Requirements

### Requirement: The fix step's agent is told the reviewers' open threads
The fix step's agent SHALL get, before what people wrote elsewhere on the pull request, each unresolved review thread there
that the factory's own App started, whatever its age. Each SHALL come with its file, its line if it has one, and word for
word what the App and people with Write in loom wrote in it, the oldest first, with who wrote it. Nothing SHALL come twice.

#### Scenario: A reviewer's thread is all there is
- **WHEN** the factory's App has started a thread on line 12 of `internal/tally/tally.go`, nobody has written on the pull request, and none of its checks has failed
- **THEN** the agent starts, and the model gets the thread's text after the change, with that file and line

#### Scenario: A person has answered in the thread
- **WHEN** someone with Write in loom has answered in such a thread, before or after the pull request's newest commit
- **THEN** the model gets the App's text and then the answer, each once and with who wrote it

#### Scenario: A resolved thread
- **WHEN** one of the App's two threads is resolved, with a new answer by someone with Write in loom in it, and the other is not resolved
- **THEN** the model gets the text of the second and nothing of the first

#### Scenario: A thread on a whole file
- **WHEN** the App's thread is on a file and on no line of it
- **THEN** the model gets its text with the file and is told no line

#### Scenario: A thread whose line is gone
- **WHEN** a later commit changed the code under the App's open thread, so that GitHub gives it no line of the newest commit
- **THEN** the model gets its text with the file and the line it stood on, and is told that the line is one of an older commit

#### Scenario: Someone without Write in a reviewer's thread
- **WHEN** someone without Write in loom has answered in the App's open thread
- **THEN** the model gets the App's text and not the answer, and the prepare job's log names who wrote it and none of its text

## MODIFIED Requirements

### Requirement: Only what someone with Write in loom wrote reaches the fix step's agent
A text on the pull request that someone without at least the role Write in loom was the last to write SHALL be left out,
and the prepare job's log SHALL name whose it was. The only exception SHALL be what the factory's own App wrote in a review
thread that it started and that is open.

#### Scenario: Someone without Write
- **WHEN** a pull request has a comment by someone with Write in loom, one by someone without it, one by an App, and one by someone with Write that someone without it was the last to change
- **THEN** the model gets the first alone, and the prepare job's log names who wrote the others and none of their text

### Requirement: The fix step needs something to fix
When nobody has said what to fix, no thread of the factory's reviewers is open and no check has failed, the run SHALL stop
before the agent starts.

#### Scenario: Nothing to fix
- **WHEN** nobody with Write in loom has written on the pull request since its newest commit, the factory's App has no open thread there, and none of that commit's checks has failed
- **THEN** the prepare job fails, its log links the pull request, says that nothing on it says what to fix and names the checks that are still running, and nothing is uploaded
