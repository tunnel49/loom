## ADDED Requirements

### Requirement: A placeholder links the run that works on the answer
Once the step's run is started, the flow SHALL write one comment that says that the factory's agent is working on an answer
and links that run. It SHALL delete that comment after it has written the answer, or once the step has found nothing to
answer. The comment SHALL NOT count as an answer. When GitHub refuses to write or delete it, the round SHALL end as it would
have without it, with a warning that has GitHub's own message.

#### Scenario: The agent is at work
- **WHEN** the step's run for a comment on issue 479 is started and hasn't ended
- **THEN** the issue has one new comment, which says that the factory's agent is working on an answer and links that run

#### Scenario: The answer takes the placeholder's place
- **WHEN** the step hands back an answer
- **THEN** the answer is written as a new comment before the placeholder is deleted, and the issue is left with the answer alone

#### Scenario: GitHub refuses the placeholder
- **WHEN** GitHub refuses to write the placeholder, or to delete it, with "Resource not accessible by integration"
- **THEN** the issue gets the answer, and the flow succeeds with a warning that has that message

#### Scenario: Somebody deletes the placeholder
- **WHEN** a person deletes the placeholder while the step runs
- **THEN** the issue gets the answer, and the flow succeeds without a warning

#### Scenario: The job is lost after the placeholder
- **WHEN** the job is lost while the step runs, and the next job for the issue finishes that round
- **THEN** the issue is left with the answer and no placeholder

## MODIFIED Requirements

### Requirement: 👀 shows that a round works on a comment
Before it starts the step, the flow SHALL react with 👀 to the newest comment that makes the round due. When the round ends it
SHALL add one reaction to the same comment: 👍 when it has written the answer, ❤ when the step's answer says that nothing
needs one, and 😕 when the round failed or was cancelled. With nothing to answer, the flow SHALL succeed with a link to the
step's run and leave no comment. A refused reaction at the end SHALL change nothing but give a warning.

#### Scenario: The round starts
- **WHEN** a person has written two comments since the last answer, and the flow is started
- **THEN** the second of them has 👀 before a run of the step is started, and the first has none

#### Scenario: The comment is answered
- **WHEN** a person has written two comments since the last answer, and the flow writes an answer
- **THEN** the second of them has 👀 and 👍, and the first has no reaction

#### Scenario: Nothing to say
- **WHEN** the step hands back an answer with all four parts empty
- **THEN** the issue is left with no comment of the flow's, the person's comment has 👀 and ❤, and the flow succeeds, says that nothing needed an answer, and links the step's run

#### Scenario: The round fails
- **WHEN** the step's run ends as failed, or the flow is cancelled while it runs
- **THEN** the person's comment has 👀 and 😕

#### Scenario: GitHub refuses the last reaction
- **WHEN** the answer is written, and GitHub refuses 👍 with "Resource not accessible by integration"
- **THEN** the flow succeeds with a link to the answer and a warning that has that message

### Requirement: A round that fails says so on the issue
When the flow fails or is cancelled for an issue in loom, one comment SHALL say, with ❌, that the factory couldn't answer and
what went wrong, in the flow's own words and never those of the message it got, and link the runs. It SHALL be the
placeholder, edited, or a new comment when there is none. It SHALL NOT count as an answer. The flow SHALL end as failed with
the reason, or as cancelled. When GitHub refuses the comment, the run page SHALL say so too. No comment SHALL be there twice.

#### Scenario: The step fails
- **WHEN** the step's run ends as failed because its job `act` failed with "Closes #1"
- **THEN** the issue has one comment of the flow's, the placeholder, which now says with ❌ that the agent's run failed, links that run and the run of the flow's job, and doesn't have that text, and the flow fails with that message and a link to the step's run

#### Scenario: What the step hands back can't be read
- **WHEN** the step's run succeeds, and GitHub gives no artifact `answer` of it
- **THEN** the placeholder says that the agent's answer couldn't be read, and the flow fails, says so and links the step's run

#### Scenario: GitHub doesn't give the discussion
- **WHEN** GitHub keeps refusing to give the issue, its comments or the role of someone who wrote one
- **THEN** no run is started, the issue gets a comment that says that it couldn't be read and links the run of the flow's job, and the flow fails with GitHub's own message

#### Scenario: The placeholder is gone when the round fails
- **WHEN** a person deletes the placeholder while the step runs, and the step's run then fails
- **THEN** the issue gets a new comment that says so

#### Scenario: A start after a round that failed
- **WHEN** a round has failed, and the flow is started again
- **THEN** a run of the step is started for the same comment

#### Scenario: GitHub refuses the comment
- **WHEN** the step has failed or the flow was cancelled, and GitHub refuses to edit the placeholder and to write a new comment with "Resource not accessible by integration"
- **THEN** the flow ends as failed or as cancelled, and the run page has the reason and that message

#### Scenario: GitHub's answer is lost
- **WHEN** GitHub writes a comment of the flow's, a placeholder, an answer or one that says that a round failed, and GitHub's reply to the flow is lost, also when GitHub then refuses to give the issue's comments
- **THEN** no comment of the flow's is there twice, and no answer has a comment beside it that says that the factory couldn't answer
