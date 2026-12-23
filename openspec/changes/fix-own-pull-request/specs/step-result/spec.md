## MODIFIED Requirements

### Requirement: A step on an issue ends in a pull request
When the patch of a step that works on an issue has passed, the finalize job SHALL push it as one commit
on the step's commit to the step's own branch, open a pull request from there to `main`, and link it on the run
page. The pull request SHALL close the issue, unless the step proposes changes. The commit's author SHALL be the App
the job signs in as. The step `fix` SHALL open none, and add to the one it fixes instead. A step that works on no issue
SHALL push nothing.

#### Scenario: An issue becomes a pull request
- **WHEN** the step `implement` ran on issue 7 of loom-e2e, "Count words", and its patch passed
- **THEN** loom-e2e has a branch `implement/7-count-words` with one commit on the step's commit, holding the patch's changes, and a pull request from it to `main` that closes issue 7, linked on the run page

#### Scenario: GitHub refuses the pull request
- **WHEN** GitHub refuses to open the pull request
- **THEN** the job fails, and the run page holds GitHub's own message and names the branch that was pushed

### Requirement: Pushed only to the step's own branch
A valid result SHALL be committed with modes from git and pushed only to the step's own branch, or for the step `fix` to
the branch of the pull request it fixes, as a fast-forward of the step's commit; never to `main`, never forced, never
`.github/workflows/` (the pushing token has no `workflows` permission, which finalize's App manifest sets).

#### Scenario: The branch moved
- **WHEN** the step's branch has a commit the step didn't start from
- **THEN** the push is refused, no pull request is opened and the step fails

## ADDED Requirements

### Requirement: A fix goes to the pull request it fixes
When the patch of the step `fix` has passed, the finalize job SHALL push it as one commit on the step's commit to the
branch of the pull request that the step works on, and link that pull request on the run page. It SHALL open no other, and
leave the title and description as they are. The agent's report SHALL be a comment there, as it is on a pull request that
a step opens. The run SHALL hand on the pull request with the commit it pushed.

#### Scenario: A fix on a pull request
- **WHEN** the step `fix` ran on the newest commit of loom-e2e's pull request 8, which is for issue 7, and its patch passed
- **THEN** the branch of pull request 8 has one more commit, holding the patch's changes, by the App; the run page links pull request 8, its title and description are unchanged, it has a comment with the agent's report, and loom-e2e has no new branch or pull request

#### Scenario: What a fix hands on
- **WHEN** the step `fix` has pushed its commit to pull request 8 for issue 7
- **THEN** the run's artifact `pull-request` names loom-e2e, 8, the full ID of the commit it pushed, `fix` and 7

#### Scenario: Someone pushed in the meantime
- **WHEN** the pull request got another commit while the agent worked
- **THEN** nothing is pushed, the job fails, and the run page says that the pull request has moved

#### Scenario: The pull request was closed in the meantime
- **WHEN** the pull request was closed or merged while the agent worked
- **THEN** nothing is pushed, the job fails, and the run page says that the pull request is no longer open
