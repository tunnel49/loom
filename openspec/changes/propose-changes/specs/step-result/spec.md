## MODIFIED Requirements

### Requirement: A step on an issue ends in a pull request
When the patch of a step that works on an issue has passed, the finalize job SHALL push it as one commit
on the step's commit to the step's own branch, open a pull request from there to `main`, and link it on the run
page. The pull request SHALL close the issue, unless the step is `propose`. The commit's author SHALL be the App
the job signs in as. A step that works on no issue SHALL push nothing.

#### Scenario: An issue becomes a pull request
- **WHEN** the step `implement` ran on issue 7 of loom-e2e, "Count words", and its patch passed
- **THEN** loom-e2e has a branch `implement/7-count-words` with one commit on the step's commit, holding the patch's changes, and a pull request from it to `main` that closes issue 7, linked on the run page

#### Scenario: GitHub refuses the pull request
- **WHEN** GitHub refuses to open the pull request
- **THEN** the job fails, and the run page holds GitHub's own message and names the branch that was pushed

### Requirement: The pull request follows the conventions
The pull request's title, its description and the commit message SHALL come from fixed templates and the
issue's title, and SHALL follow `docs/conventions.md`. They SHALL hold no text from the agent, except the name of the
change that the step `propose` wrote.

#### Scenario: The repo's check of the title and description
- **WHEN** loom's check `pr-title` runs on a pull request that finalize opened
- **THEN** it passes

#### Scenario: A long issue title
- **WHEN** the issue's title doesn't fit a pull request title of 60 characters
- **THEN** the pull request's title is cut after a whole word, ends in `…` and has at most 60 characters

## ADDED Requirements

### Requirement: A proposal's pull request holds one change
A patch of the step `propose` SHALL pass only when all it changes is in the folder of one change, directly under
`openspec/changes/`, whose name is a change's name.

#### Scenario: Two changes at once
- **WHEN** the step `propose` hands back a patch that adds the changes `count-words` and `count-lines`
- **THEN** the finalize job fails, no pull request is opened, and the run page names both

#### Scenario: A change in the archive
- **WHEN** the step `propose` hands back a patch that changes a file under `openspec/changes/archive/`
- **THEN** the finalize job fails, no pull request is opened, and the run page names the file

### Requirement: A proposal's pull request leaves its issue open
The pull request of the step `propose` SHALL refer to the step's issue without closing it. Its title SHALL be
`docs: propose ` and the name of the change. Its description SHALL say that merging it approves the change to be built.

#### Scenario: An issue becomes a proposal
- **WHEN** the step `propose` ran on issue 7 of loom-e2e, "Count words", and handed back the change `word-totals`
- **THEN** loom-e2e has a pull request from `propose/7-count-words` to `main` with the title `docs: propose word-totals`, whose last line is `Refs tunnel49/loom-e2e#7`, and nothing in its title, description or commit message closes issue 7

#### Scenario: The repo's check of a proposal
- **WHEN** loom's check `pr-title` runs on a pull request that the step `propose` opened for a change whose name has 70 characters
- **THEN** it passes, and the title ends in `…` and has at most 60 characters
