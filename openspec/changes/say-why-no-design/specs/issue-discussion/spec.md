## ADDED Requirements

### Requirement: An answer to why there is no design starts the design again
When the newest comment of the factory's that is an answer or a reason for no design is such a reason, and a design is what the
Task is due, a comment after it that would make a round due SHALL start the flow `task` for the issue instead, named as asked
for by whoever wrote that comment. The flow `discuss` SHALL then set 👀 on it, run no step, write no comment, and succeed with a
link to where the flow was started.

#### Scenario: The person decides
- **WHEN** issue 522 in loom has a reason for no design, `alice`, who has Write in loom, answers "Yes, split it like that" below it, and the flow `discuss` is started
- **THEN** the flow `task` is started once, for loom's issue 522 and as asked for by `alice`, her comment has 👀, no run of the step `discuss` is started, and the flow succeeds with that link

#### Scenario: There is a design by now
- **WHEN** someone with Write comments below the reason, and the Task's Change is on `main` or in an open pull request of the factory
- **THEN** a run of the step `discuss` is started, as for any other comment, and no flow `task`

#### Scenario: Nobody has answered
- **WHEN** the reason is the newest comment, and the flow `discuss` is started for an issue where all before it is answered
- **THEN** nothing is started, and the flow succeeds and says that everything is answered

#### Scenario: GitHub refuses to start the design
- **WHEN** GitHub refuses to start the flow `task` with "Resource not accessible by integration"
- **THEN** the issue gets the comment that says that the factory couldn't answer, and the flow fails with that message

## MODIFIED Requirements

### Requirement: A round answers what isn't answered yet
When someone with Write in loom was the last to write a comment that no answer covers, the flow `discuss` SHALL run the step
`discuss` once on its issue and SHALL write what that hands back as one comment there, unless it goes on with the design. An
answer is a comment that `github-actions[bot]` was the last to write and that begins with `<!-- loom:answer`. The newest one
covers the comments up to the one it names. When all are covered, the flow SHALL start no step, write nothing, and say so.

#### Scenario: A question gets an answer
- **WHEN** the flow `discuss` is started for the active Task 479 in loom, whose one comment is by someone with Write in loom and mentions nobody, and the step hands back an answer
- **THEN** one sandbox run was started, for the step `discuss`, the repository `loom` and the issue 479, the issue has one new comment, with that answer, and the flow succeeds with links to the comment and to that run

#### Scenario: Several comments in a row
- **WHEN** a person has written three comments since the last answer, and the flow runs twice, one after the other
- **THEN** the first starts one run and writes one answer, and the second starts no run, writes nothing, and succeeds and says that everything is answered

#### Scenario: A comment that came while the answer was written
- **WHEN** the last answer names a person's first comment, and the person's second comment stands between the first and that answer
- **THEN** a run of the step is started

#### Scenario: Comments that start no round
- **WHEN** the comments that the last answer doesn't cover are by someone without Write in loom, by an App, by `github-actions[bot]` without the mark, and by someone with Write but last changed by someone without it
- **THEN** no run is started, and the issue gets no comment and no reaction

#### Scenario: What only looks like an answer
- **WHEN** a person's comment isn't answered, and a comment after it begins with the mark and names it, but was written, or last changed, by someone other than `github-actions[bot]`
- **THEN** a run of the step is started

#### Scenario: The comment that an answer names is gone
- **WHEN** the comment that the last answer names has been deleted
- **THEN** a person's comment from before it starts no round, and one from after it does
