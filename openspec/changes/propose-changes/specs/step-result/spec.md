## MODIFIED Requirements

### Requirement: A step on an issue ends in a pull request
When the patch of a step that works on an issue has passed, the finalize job SHALL push it as one commit
on the step's commit to the step's own branch, open a pull request from there to `main`, and link it on the run
page. The pull request SHALL close the issue, unless the step proposes changes. The commit's author SHALL be the App
the job signs in as. A step that works on no issue SHALL push nothing.

#### Scenario: An issue becomes a pull request
- **WHEN** the step `implement` ran on issue 7 of loom-e2e, "Count words", and its patch passed
- **THEN** loom-e2e has a branch `implement/7-count-words` with one commit on the step's commit, holding the patch's changes, and a pull request from it to `main` that closes issue 7, linked on the run page

#### Scenario: GitHub refuses the pull request
- **WHEN** GitHub refuses to open the pull request
- **THEN** the job fails, and the run page holds GitHub's own message and names the branch that was pushed

## ADDED Requirements

### Requirement: A proposal's pull request leaves its issue open
The pull request of the step `propose` SHALL refer to the step's issue without closing it. Its title SHALL start with
`docs: propose `, followed by the issue's title. Its description SHALL say that merging it approves the changes in it to be
built.

#### Scenario: An issue becomes a proposal
- **WHEN** the step `propose` ran on issue 7 of loom-e2e, "Count words", and its patch passed
- **THEN** loom-e2e has a pull request from `propose/7-count-words` to `main` with the title `docs: propose count words`, whose last line is `Refs tunnel49/loom-e2e#7`, and nothing in its title, description or commit message closes issue 7

#### Scenario: The repo's check of a proposal
- **WHEN** loom's check `pr-title` runs on a pull request that the step `propose` opened for an issue with a long title
- **THEN** it passes, and the title has at most 60 characters
