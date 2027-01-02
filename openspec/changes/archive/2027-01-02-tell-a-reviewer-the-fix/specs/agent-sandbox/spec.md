## ADDED Requirements

### Requirement: A reviewer can be given the last fix
The definition of a Step whose result is findings SHALL be able to ask for the last fix, with `last-fix: true`. Its agent SHALL then
find, beside `change.diff` with the whole change, `fix.diff` with what the reviewed commit changed from its parent. When no open pull
request that the factory opened for the issue ends in that commit, the run SHALL stop before the agent starts. A Step that doesn't ask
SHALL get what it got before.

#### Scenario: The fix beside the whole change
- **WHEN** a reviewer that asks for the last fix runs for the newest commit of the factory's open pull request, whose first commit changed only `internal/greet/greet.go` and whose second, the fix, changed only `docs/notes.md`
- **THEN** its agent finds the change to `docs/notes.md` alone in `fix.diff`, and the changes to both files in `change.diff`

#### Scenario: A reviewer that doesn't ask for the last fix
- **WHEN** `review`, `review-general` and `review-with-history` run for a commit of the Step `fix` on a pull request with an open finding
- **THEN** none of their agents finds a `fix.diff` or is told the finding

#### Scenario: No pull request of the factory's ends in the commit
- **WHEN** a reviewer that asks for the last fix runs for a commit that isn't the newest of an open pull request that the factory opened for the issue, or runs without an issue
- **THEN** the prepare job fails, its log says so, and nothing is uploaded

### Requirement: A reviewer given the last fix is told the findings that were open
An agent given the last fix SHALL be told, after all else it is told of the Task, each finding in a thread that the factory's own App
started on the pull request and that was open when the fix began: its file and line, its text, and the ID of the thread's first comment. It
SHALL be told neither what that fix's agent answered nor which findings are closed by now. When none was open, it SHALL be told so.

#### Scenario: Findings from before and after the fix
- **WHEN** a reviewer that asks for the last fix runs for a pull request with four findings of the reviewers: one that this fix closed, one that it left open, one that an earlier fix answered and closed, and one that another reviewer has made on the new commit
- **THEN** its agent is told the first two, each with its file, line, text and ID, and nothing of the other two

#### Scenario: What the fixes' agents answered
- **WHEN** an earlier fix answered a finding as for a person and left it open, and the last fix answered that finding and another one as fixed and closed both
- **THEN** the agent is told both findings and the earlier fix's answer, and neither the last fix's answers nor that the findings are closed

#### Scenario: A finding whose line the fix changed
- **WHEN** the fix changed the code under a finding, so that GitHub gives it no line of the newest commit
- **THEN** the agent is told the finding with the line it stood on, and that the line is one of an older commit

#### Scenario: No finding was open
- **WHEN** a reviewer that asks for the last fix runs after a fix for a failed check, on a pull request where no finding was open
- **THEN** its agent is told that none was open when the fix began, and the review hands back its findings

#### Scenario: GitHub refuses the findings
- **WHEN** GitHub refuses the pull request, its threads or the role of someone who wrote in one
- **THEN** the prepare job fails, its log holds GitHub's own message, and nothing is uploaded

### Requirement: Only what someone with Write in loom wrote beside a finding reaches a reviewer
Of what others than the factory's own App wrote in the threads that a reviewer is told, it SHALL be told only what someone with at
least the role Write in loom was the last to write, word for word and with who wrote it. The prepare job's log SHALL name whose the rest was.

#### Scenario: Others wrote in a finding's thread
- **WHEN** in the thread of a finding that was open when the fix began, there is an answer by someone with Write in loom, one by someone without it, one by another App, and one by someone with Write that someone without it was the last to change
- **THEN** the agent is told the finding and the first answer, and the prepare job's log names who wrote the other three and none of their text
