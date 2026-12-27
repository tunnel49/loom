## ADDED Requirements

### Requirement: A fixed pull request is reviewed
When the step `fix` has pushed a commit in loom or loom-e2e, the flow SHALL have that commit reviewed as a build has the commit
of its step `implement` reviewed: by the same reviewers, with the same limits and the same lines on the run page. Other
repositories' fixes SHALL NOT be reviewed. No finding, and no review that fails or takes too long, SHALL make the flow fail
or stop another review.

#### Scenario: A fix is reviewed
- **WHEN** the step `fix` has worked on the commit `c0ff33` of pull request 8 in loom-e2e and pushed the commit `beef42`, loom has two reviewers, and the first finds one `block`
- **THEN** both reviewers were started, one after the other, for issue 7 and the commit `beef42`, and the flow succeeds with links to the pull request, the fix's run and each review's run with its number of `block` and `soon` findings

#### Scenario: A review of the fix fails
- **WHEN** the first of two reviews of the pushed commit fails
- **THEN** the second is run all the same, and the flow succeeds with a warning that names the first and says why it has no result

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

## MODIFIED Requirements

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
