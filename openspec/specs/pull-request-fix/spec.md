# pull-request-fix Specification

## Purpose

How a pull request that the factory opened gets fixed when someone has written on it what is wrong: which pull request the
flow `fix` takes, and when it fails.

## Requirements

### Requirement: A flow has a Task's pull request fixed
The flow `fix` SHALL run the step `fix` once in the sandbox, on its repository and issue and on the newest commit of the
open pull request to `main` that the factory opened when it built that issue. It SHALL end with links to that pull request
and to the step's run, and SHALL run no other step but the reviewers.

#### Scenario: A pull request is fixed
- **WHEN** the flow `fix` is started for issue 7 in loom-e2e, whose open pull request 8 from the factory ends in the commit `c0ff33`
- **THEN** the step `fix` was started once, for the repository `loom-e2e`, the issue 7 and the commit `c0ff33`, and the flow succeeds with links to pull request 8 and that run

#### Scenario: Other pull requests are open
- **WHEN** pull requests are also open in the repository from a person, for issue 70, from the step `propose` for issue 7, and from a fork with a branch of the same name
- **THEN** the step works on none of these

### Requirement: Without a fix the flow fails
The flow SHALL end as failed when nothing was fixed, and SHALL say why. It SHALL start no run when it finds no such pull
request, or more than one.

#### Scenario: Nothing to fix
- **WHEN** the step's job `prepare` fails since nothing on the pull request says what to fix
- **THEN** the flow fails with that job's message, and links the pull request and the step's run

#### Scenario: No open pull request
- **WHEN** the factory opened no pull request for the issue, or it is merged or closed
- **THEN** the flow fails, says that the issue has no open pull request of the factory's, and no sandbox run is started

#### Scenario: Two open pull requests
- **WHEN** two open pull requests of the factory's are for the issue
- **THEN** the flow fails with links to both and says that one has to be closed first, and no sandbox run is started

#### Scenario: GitHub refuses the list
- **WHEN** GitHub refuses to list the repository's pull requests
- **THEN** the flow fails with GitHub's own message, and no sandbox run is started

### Requirement: The flow keeps to a build's rules for its step
The flow SHALL start and stop its step's run as a build does: it SHALL stop the run when it takes longer than 2 hours or
the flow is cancelled, and SHALL go on where it was when the job that runs it is lost.

#### Scenario: The flow's job is run again
- **WHEN** the job is lost while the step `fix` runs, and is run again for the same Task
- **THEN** it goes on with the same flow, and no second run of the step is started

#### Scenario: The flow is cancelled
- **WHEN** the flow is cancelled while its step runs
- **THEN** the step's run is cancelled, and the flow ends as cancelled once it has ended

### Requirement: A fixed pull request is reviewed
When the step `fix` has pushed a commit in loom, loom-e2e or dialekt, the flow SHALL have that commit reviewed as a build has
the commit of its step `implement` reviewed: by the same reviewers, all at once, with the same limits and lines on the run
page. Other repositories' fixes SHALL NOT be reviewed. No finding, and no review that fails or takes too long, SHALL make the flow fail
or stop another review.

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
