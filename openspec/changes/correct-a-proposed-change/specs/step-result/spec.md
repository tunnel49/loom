## MODIFIED Requirements

### Requirement: A step on an issue ends in a pull request
When the patch of a step that works on an issue has passed, the finalize job SHALL push it as one commit
on the step's commit to the step's own branch, open a pull request from there to `main`, and link it on the run
page. The pull request SHALL close the issue, unless the step is `propose`. The commit's author SHALL be the App
the job signs in as. The steps `fix` and `correct` SHALL open none, and add to the one they work on. A step
that works on no issue SHALL push nothing.

#### Scenario: An issue becomes a pull request
- **WHEN** the step `implement` ran on issue 7 of loom-e2e, "Count words", and its patch passed
- **THEN** loom-e2e has a branch `implement/7-count-words` with one commit on the step's commit, holding the patch's changes, and a pull request from it to `main` that closes issue 7, linked on the run page

#### Scenario: GitHub refuses the pull request
- **WHEN** GitHub refuses to open the pull request
- **THEN** the job fails, and the run page holds GitHub's own message and names the branch that was pushed

### Requirement: Pushed only to the step's own branch
A valid result SHALL be committed with modes from git and pushed only to the step's own branch, or for the steps `fix` and
`correct` to the branch of the pull request they work on, as a fast-forward of the step's commit; never to `main`, never forced,
never `.github/workflows/` (the pushing token has no `workflows` permission, which finalize's App manifest sets).

#### Scenario: The branch moved
- **WHEN** the step's branch has a commit the step didn't start from
- **THEN** the push is refused, no pull request is opened and the step fails

## ADDED Requirements

### Requirement: A correction goes to the proposal's pull request
When the patch of the step `correct` has passed, the finalize job SHALL push it as one commit on the step's commit to the
branch of the pull request that the step works on, and link that pull request on the run page. It SHALL open no other, archive
nothing, and leave the title and description as they are. The agent's report SHALL be a comment there. The run SHALL hand
on the pull request with the commit it pushed.

#### Scenario: A correction on a pull request
- **WHEN** the step `correct` ran on the newest commit of loom-e2e's pull request 8, which the step `propose` opened for issue 7, "Count words", and its patch passed
- **THEN** the branch of pull request 8 has one more commit by the App, `docs: correct count words`, that holds the patch's changes and no other; the run page links pull request 8 and has nothing about archiving; its title and description are unchanged, it has a comment with the agent's report, and loom-e2e has no new branch or pull request

#### Scenario: What a correction hands on
- **WHEN** the step `correct` has pushed its commit to pull request 8 for issue 7
- **THEN** the run's artifact `pull-request` names loom-e2e, 8, the full ID of the commit it pushed, `correct` and 7

#### Scenario: The proposal moved or was closed in the meantime
- **WHEN** the pull request got another commit, was closed or was merged while the agent worked
- **THEN** nothing is pushed, the job fails, and the run page says that the pull request has moved, or that it is no longer open

### Requirement: A correction changes its own change alone
A patch of the step `correct` SHALL pass only when all it changes is in the folder, directly under `openspec/changes/`, of the
change that the step's issue names.

#### Scenario: Another change
- **WHEN** the step `correct` ran for an issue that names the change `count-words`, and its patch changes a file of that change and also one of the change `count-lines`, one under `openspec/changes/archive/`, or one directly in `openspec/changes/`
- **THEN** the finalize job fails, nothing is pushed, and the run page names the file that isn't in the folder of `count-words`
