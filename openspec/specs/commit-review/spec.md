# commit-review Specification

## Purpose

The Temporal flow that has one commit reviewed for its issue, without building anything.

## Requirements

### Requirement: A flow has a commit reviewed
The flow `review` SHALL have the commit it is given reviewed for its issue, by the same review that a build in that
repository runs, and SHALL run no other step. The run page SHALL link the review's run and say how many `block` and `soon`
findings there are. What the review finds SHALL NOT make the flow fail.

#### Scenario: A commit with known faults
- **WHEN** the flow `review` is started for issue 41 and a commit in loom-e2e, and the review finds two `block` and one `soon`
- **THEN** one sandbox run was started, for the step `review`, that repository, issue and commit, and the flow succeeds with a link to that run and the two numbers

#### Scenario: The same commit again
- **WHEN** the flow `review` has ended for a commit, and is started again for the same issue and commit
- **THEN** a second review of that commit is run

### Requirement: Without a review the flow fails
The flow SHALL fail and say why when the review isn't started, fails, takes longer than 30 minutes, or its result can't be
read. It SHALL NOT start a review of a repository whose changes a build doesn't have reviewed, or when no commit is given.

#### Scenario: The review fails
- **WHEN** the review's run ends as failed
- **THEN** the flow fails with a link to that run

#### Scenario: The review takes too long
- **WHEN** the review's run hasn't ended after 30 minutes
- **THEN** that run is cancelled, and the flow fails and says that it took too long

#### Scenario: What it found can't be read
- **WHEN** the review succeeds, and the flow can't read what it found
- **THEN** the flow fails, says so and links the review's run

#### Scenario: No commit
- **WHEN** the flow `review` is started without a commit
- **THEN** it fails, says that it needs one, and no sandbox run is started

#### Scenario: A repository whose changes aren't reviewed
- **WHEN** the flow `review` is started for a commit in tackler
- **THEN** it fails, says that tackler's changes aren't reviewed, and no sandbox run is started

### Requirement: The flow keeps to a build's rules for its review
The flow SHALL start its review at most once, SHALL stop the review's run when the flow is cancelled, and SHALL go on where
it was when the job that runs it is lost, as a build does.

#### Scenario: The flow's job is run again
- **WHEN** the job is lost while the review runs, and is run again for the same issue and commit
- **THEN** it goes on with the same flow, and no second review is started

#### Scenario: The next job is for another commit
- **WHEN** the job is lost while the review runs, and the next job is for the same issue and another commit
- **THEN** that job first finishes the review that was left, then has its own commit reviewed, and ends as its own flow did

#### Scenario: The flow is cancelled
- **WHEN** the flow is cancelled while its review runs
- **THEN** the review's run is cancelled, and the flow ends as cancelled once it has ended
