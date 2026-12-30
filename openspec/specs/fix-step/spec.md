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

### Requirement: The fix step can change what the implement step can
In each sandbox, the fix step's agent SHALL be able to read and change the same files as the implement step's, and the step's
policy SHALL allow the same changes.

#### Scenario: The two definitions
- **WHEN** the definitions of `fix` and `implement` on loom's `main` for the same sandbox are compared
- **THEN** they open the same files for reading and for change, allow the same changes, and name the same image and packages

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
