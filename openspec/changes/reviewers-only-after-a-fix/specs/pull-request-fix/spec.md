## MODIFIED Requirements

### Requirement: A fixed pull request is reviewed
When the step `fix` has pushed a commit in loom, loom-e2e or dialekt, the flow SHALL have that commit reviewed as a build has
the commit of its step `implement` reviewed: by the same reviewers and those that run only after a fix, all at once, with the
same limits and lines on the run page. Other repositories' fixes SHALL NOT be reviewed. No finding, and no review that fails,
takes too long or isn't started, SHALL make the flow fail or stop another review.

#### Scenario: A fix is reviewed
- **WHEN** the step `fix` has worked on the commit `c0ff33` of pull request 8 in loom-e2e and pushed the commit `beef42`, loom has two reviewers, and the first finds one `block`
- **THEN** both reviewers were started for issue 7 and the commit `beef42` before either had ended, and the flow succeeds with links to the pull request, the fix's run and each review's run with its number of `block` and `soon` findings

#### Scenario: A review of the fix fails
- **WHEN** the first of two reviews of the pushed commit fails
- **THEN** the second's run goes on to its end, and the flow succeeds with a warning that names the first and says why it has no result

#### Scenario: The pushed commit can't be read
- **WHEN** the step `fix` has succeeded, and the flow can't read which commit it pushed
- **THEN** no review is started, and the flow succeeds with a warning that says why

#### Scenario: Nothing was fixed
- **WHEN** the step `fix` fails
- **THEN** no review is started

#### Scenario: A fix in another repository
- **WHEN** the step `fix` has pushed a commit in tackler or temple
- **THEN** no review is started, and the flow succeeds with links to the pull request and the fix's run

#### Scenario: The flow is cancelled during a review
- **WHEN** the flow is cancelled while a review of the fix runs
- **THEN** the review's run is cancelled, and the flow ends as cancelled once it has ended

#### Scenario: The job is lost during a review
- **WHEN** the job is lost while a review of the fix runs, and is run again for the same Task
- **THEN** it goes on with the same flow, and neither the fix nor that review is started a second time

## ADDED Requirements

### Requirement: A reviewer that runs only after a fix stops after its rounds
A reviewer whose definition has `after-fix` SHALL be started after a fix until as many rounds are counted as `rounds` says, in all
repositories together, and then no more. A round SHALL be one fix after which it was started. It SHALL count once, however the
run ends, and also when Claude's limit has it run twice. The other reviewers SHALL NOT wait for the count.

#### Scenario: The last round
- **WHEN** loom has the reviewers `review` and `review-the-fix`, of which the second has `after-fix` with `rounds: 50`, 49 rounds are counted, and the step `fix` has pushed the commit `beef42` for issue 7 in loom-e2e
- **THEN** both are started for that commit before either has ended, the run page has a line for each, and 50 rounds are counted

#### Scenario: The round after the last
- **WHEN** 50 rounds are counted for that reviewer, and the step `fix` has pushed a commit
- **THEN** only `review` is started, the run page says nothing of `review-the-fix`, and the count stays as it is

#### Scenario: Rounds in three repositories
- **WHEN** `review-the-fix` has `rounds: 2` and was started after a fix in loom and after one in dialekt, and the step `fix` has pushed a commit in loom-e2e
- **THEN** only `review` is started

#### Scenario: Its run fails
- **WHEN** the run of `review-the-fix` fails or takes too long
- **THEN** `review` goes on to its end, the flow succeeds with a warning that names `review-the-fix`, and the round is counted

#### Scenario: Claude's limit stops it
- **WHEN** Claude's limit stops `review-the-fix` and resets in an hour
- **THEN** it is started once more after the reset, for the same commit, and one round is counted, also when that round is the last

#### Scenario: GitHub refuses to start it
- **WHEN** GitHub refuses to start the run of `review-the-fix`
- **THEN** the flow succeeds with the result of `review` and a warning that names `review-the-fix`, and the round isn't counted

#### Scenario: The job is lost in a round
- **WHEN** the job is lost after the round was written down, before `review-the-fix` has ended, and is run again for the same Task
- **THEN** it goes on with the same flow, the round is counted once, and neither reviewer is started a second time

### Requirement: The rounds are counted in a comment
The rounds of such a reviewer SHALL be counted in one comment of the factory's on the issue in loom that `count-on` names. It SHALL
name the reviewer and have a line for each round, with the repository, the issue and the commit. When the count can't be read, or the round
can't be written down, the reviewer SHALL NOT be started in that round, and the run page SHALL have a warning with the reason.

#### Scenario: The first two rounds
- **WHEN** `review-the-fix` has `count-on: 1241`, that issue has no comment that counts its rounds, and it is started for the commit `beef42` of issue 7 in loom-e2e and then for the commit `c0ffee` of issue 9 in loom
- **THEN** issue 1241 in loom has one new comment, which names `review-the-fix` and has a line with `loom-e2e#7` and `beef42` and one with `loom#9` and `c0ffee`

#### Scenario: The count can't be read
- **WHEN** GitHub refuses to give the comments of that issue, or still doesn't answer after 2 minutes
- **THEN** `review` is started without waiting for that, `review-the-fix` isn't started, and the flow succeeds with the result of `review` and a warning that names `review-the-fix` and says why its rounds can't be counted

#### Scenario: The round can't be written down
- **WHEN** GitHub gives the comments of that issue, and refuses to take the round
- **THEN** `review-the-fix` isn't started, and the flow succeeds with the result of `review` and a warning that names `review-the-fix` and has GitHub's own message

#### Scenario: Somebody else's comment
- **WHEN** a person has written a comment on that issue with the same text as the factory's, and 50 rounds in it
- **THEN** its rounds don't count, and it stays as it is
