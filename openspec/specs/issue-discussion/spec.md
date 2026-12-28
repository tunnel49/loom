# issue-discussion Specification

## Purpose

How the factory answers what people write on one of loom's Tasks: when the flow `discuss` runs a round, what the issue gets
from it, and what happens when a round fails.

## Requirements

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

### Requirement: Only an active Task gets a round
The flow SHALL start no step and write nothing on an issue that is closed, lacks the label `loom:active` or isn't a Task, and
SHALL then succeed and say why. For an issue outside loom it SHALL fail at once and say that it answers on loom's own issues
only.

#### Scenario: An issue that isn't active
- **WHEN** the flow is started for a Task with a new comment by a person, and the Task is closed or doesn't have the label
- **THEN** no run is started, the issue gets no comment and no reaction, and the flow succeeds and says which of the two it is

#### Scenario: Another type of issue
- **WHEN** the flow is started for a Story that has the label, or for a pull request, with a new comment by a person
- **THEN** no run is started, the issue gets no comment and no reaction, and the flow succeeds and says that it works on Tasks only

#### Scenario: Another repository
- **WHEN** the flow is started for an issue in loom-e2e
- **THEN** no run is started, GitHub is asked for no comment, and the flow fails and says that it answers on loom's own issues only

### Requirement: 👀 shows that a round works on a comment
Before it starts the step, the flow SHALL react with 👀 to the newest comment that makes the round due. When the step's answer
says that nothing needs one, the flow SHALL write no comment, and SHALL succeed with a link to the step's run.

#### Scenario: The round starts
- **WHEN** a person has written two comments since the last answer, and the flow is started
- **THEN** the second of them has 👀 before a run of the step is started, and the first has none

#### Scenario: Nothing to say
- **WHEN** the step hands back an answer with all four parts empty
- **THEN** the issue gets no comment, the person's comment has 👀, and the flow succeeds, says that nothing needed an answer, and links the step's run

### Requirement: The answer is shown as the agent's words
The answer's comment SHALL begin with `<!-- loom:answer` and name, in that mark, the comment up to which the step's run says
that its agent had read. It SHALL say that the factory's agent answers, link the step's run, and hold each part that isn't
empty, the questions numbered and each with its suggestion. Nothing in the agent's text SHALL notify anyone, link or close an
issue, show an image or be read as markup.

#### Scenario: All four parts
- **WHEN** the step hands back a reply, something it understood, two questions with their suggestions and something open
- **THEN** the comment holds all of them, the reply beside what was asked, and the questions with the numbers 1 and 2

#### Scenario: Only a question
- **WHEN** the step hands back one question and three empty parts
- **THEN** the comment holds the question with its suggestion, and no heading of another part

#### Scenario: The step read more than the round began with
- **WHEN** a person writes another comment after the round has started, and the step's run says that its agent had read up to that one
- **THEN** the answer names that comment, and a flow that is started after it starts no run

#### Scenario: An answer that tries to act
- **WHEN** the agent's text holds ```` ``` ````, `Closes #1`, `tunnel49/loom#1`, `tunnel49/loom/issues/1`, `GH-1`, the address of an issue, a user's name after an `@` and after `&#64;`, an image link, `<img src="x">`, `<!-- loom:answer`, `www.example.com`, `$x^2$`, and lines that begin with `- `, `3. `, `---`, `:-` or four spaces
- **THEN** the comment shows all of it as text, and has no mention, no link to an issue or an address, no image, no formula, no list, heading, table or code, and no mark but its own

### Requirement: A round that fails says so on the issue
When the flow fails or is cancelled for an issue in loom, the issue SHALL get one comment that says that the factory couldn't
answer and links the run of the flow's job. That comment SHALL NOT hold the reason, and SHALL NOT count as an answer. The
flow SHALL end as failed with the reason, or as cancelled. When the comment can't be written, the run page SHALL say that
too, with GitHub's own message. No comment of the flow's SHALL be there twice.

#### Scenario: The step fails
- **WHEN** the step's run ends as failed because its job `act` failed with "Closes #1"
- **THEN** the issue gets one comment with a link to the run of the flow's job and without that text, and the flow fails with that message and a link to the step's run

#### Scenario: What the step hands back can't be read
- **WHEN** the step's run succeeds, and GitHub gives no artifact `answer` of it
- **THEN** the issue gets that comment, and the flow fails, says so and links the step's run

#### Scenario: GitHub doesn't give the discussion
- **WHEN** GitHub keeps refusing to give the issue, its comments or the role of someone who wrote one
- **THEN** no run is started, the issue gets that comment, and the flow fails with GitHub's own message

#### Scenario: A start after a round that failed
- **WHEN** a round has failed, and the flow is started again
- **THEN** a run of the step is started for the same comment

#### Scenario: GitHub refuses the comment
- **WHEN** the step has failed or the flow was cancelled, and GitHub refuses the comment that says so with "Resource not accessible by integration"
- **THEN** the flow ends as failed or as cancelled, and the run page has the reason and that message

#### Scenario: GitHub's answer is lost
- **WHEN** GitHub writes a comment of the flow's, an answer or one that says that a round failed, and GitHub's reply to the flow is lost, also when GitHub then refuses to give the issue's comments
- **THEN** the issue has that comment once, and no answer has a comment beside it that says that the factory couldn't answer

### Requirement: A round waits only for its own issue's rounds
A round SHALL hold no lock. It SHALL wait for no flow but another round of the same issue, and no other flow SHALL wait for
it. When the job that runs a round is lost, the round SHALL stay open for up to 48 hours. A job for the same issue SHALL first finish a round
that is open there, and SHALL then run a round of its own and end as that one did.

#### Scenario: A build is open
- **WHEN** the flow `discuss` is started for issue 479 in loom while the build of issue 41 there is open
- **THEN** the question on issue 479 is answered while that build is still open, and the build goes on

#### Scenario: A build is started
- **WHEN** a build of issue 41 in loom is started while a round of issue 479 is open
- **THEN** the build starts its step before that round has ended

#### Scenario: Two discussions
- **WHEN** the flow is started for issue 480 while a round of issue 479 is open
- **THEN** the round of issue 480 starts its step before the other has ended

#### Scenario: Another comment while a round is open
- **WHEN** a person writes a comment that the open round's step hasn't read, and the flow is started again for that issue
- **THEN** no second run is started before the open round has ended, and then one is, whose answer covers that comment

#### Scenario: The job is run again
- **WHEN** the job is lost while the step runs, and is run again for the same issue
- **THEN** it goes on with the same round, the issue gets one answer, and no second run of the step is started

#### Scenario: A round in Temporal and in Grafana
- **WHEN** a round of issue 479 has ended
- **THEN** Temporal's list has `discuss loom#479` and no lock with it, and Grafana has a span `discuss loom#479` and under it one of the step `discuss` with a link to its run

### Requirement: The flow keeps to a build's rules for its step
The flow SHALL start its step at most once, and SHALL stop the step's run when it takes longer than 2 hours or the flow is
cancelled. It SHALL NOT wait for Claude's limit to reset.

#### Scenario: The step takes too long
- **WHEN** the step's run hasn't ended after 2 hours
- **THEN** that run is cancelled, the issue gets the comment that says that the factory couldn't answer, and the flow fails and says that the step took too long

#### Scenario: The flow is cancelled
- **WHEN** the flow is cancelled while its step runs
- **THEN** the step's run is cancelled, the issue gets the comment that says that the factory couldn't answer, and the flow ends as cancelled once that run has ended

#### Scenario: Cancelled while the answer is written
- **WHEN** the flow is cancelled after its step has ended, while the answer is being written
- **THEN** the issue gets the answer and no comment that says that the factory couldn't answer, and the flow succeeds

#### Scenario: Claude's limit is used up
- **WHEN** the step fails with "Claude's limit is used up until 2026-12-24T07:00:00Z." in the error of its job `act`, at 05:00 UTC that day
- **THEN** the flow fails at once with that error, the issue gets the comment that says that the factory couldn't answer, and no second run is started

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
