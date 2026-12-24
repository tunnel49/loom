# step-result Specification

## Purpose

Says how an agent step's patch is checked against its definition before anything uses it.

## Requirements

### Requirement: The finalize job checks the step's patch
After the act job, the finalize job SHALL check the patch that job handed back against the step's
definition on loom's `main`, and SHALL list the files the patch changes on the run page. It SHALL fail,
and say why on the run page, when the patch is rejected, changes nothing or can't be decrypted. It
SHALL hold no token that can write to a repository until the patch has passed.

#### Scenario: A patch within the policy
- **WHEN** the act job hands back a patch that changes one file and adds another, both allowed by the step's policy
- **THEN** the check passes, and the run page lists the two files

#### Scenario: A patch that changes nothing
- **WHEN** the act job hands back an empty patch
- **THEN** the finalize job fails, and the run page says that the patch changes nothing

#### Scenario: Cloud KMS refuses to decrypt the patch
- **WHEN** Cloud KMS refuses to decrypt for the finalize job
- **THEN** the job fails, and the run page holds Cloud KMS's own message

#### Scenario: A file named like a workflow command
- **WHEN** the patch adds an allowed file whose name holds a line that is a GitHub workflow command
- **THEN** the run page shows the name, and the command doesn't act

### Requirement: Checked on the applied result, against the step's commit
The patch SHALL be applied to a fresh checkout of the commit the step started from, never to
what the sandbox handed back as its input, and the changed paths and modes of that result SHALL
be what is checked, never the patch's own headers.

#### Scenario: A patch whose headers name another path
- **WHEN** a crafted patch's headers name `internal/a_test.go` but applying it changes `internal/a.go`
- **THEN** the step is checked on `internal/a.go` and rejected by a policy that allows only tests

### Requirement: A fault of git's isn't blamed on the patch
When git can't work on the checkout of the step's commit, whatever the patch, the finalize job SHALL fail
with git's own message on the run page, and SHALL NOT say that the patch is rejected.

#### Scenario: A checkout git can't read
- **WHEN** the finalize job's checkout of the step's commit is one that git can't read
- **THEN** the job fails, and the run page holds git's own message and doesn't say that the patch is rejected

### Requirement: Nothing from the patch is run
Checking and applying the patch SHALL run nothing it contains: no build, hook, filter or script.

#### Scenario: A patch adding a git hook and a filter
- **WHEN** the patch adds `.gitattributes` with a filter and a hooks folder, and the definition names neither
- **THEN** no filter or hook runs, and the patch is rejected

### Requirement: Changes outside the policy are rejected whole
Every added, changed or deleted path SHALL match the policy's `allow` patterns. One that doesn't
SHALL reject the whole patch and fail the step; nothing SHALL be filtered out to keep the rest.

#### Scenario: One file outside the policy
- **WHEN** a patch changes three allowed test files and `internal/run/helper.go`, and the policy allows only tests
- **THEN** the finalize job fails, and the run page names `internal/run/helper.go` and none of the three

#### Scenario: A deleted file
- **WHEN** the agent deletes a readable file in a folder it owns and the policy doesn't allow that path
- **THEN** the step fails

### Requirement: Unsafe entries are rejected
A patch SHALL be rejected when it names `.git` in any path or writes through a link. Symlinks,
submodules and executable bits are checked like any other change, by the policy alone.

#### Scenario: A write through a link
- **WHEN** the step's commit holds a link to a folder and the patch adds a file under it
- **THEN** applying refuses it, nothing is written through the link, and the step fails

#### Scenario: An executable bit
- **WHEN** the patch makes an allowed file and a file outside the policy executable
- **THEN** the step fails naming only the file outside the policy

#### Scenario: A new file under a hidden file's name
- **WHEN** the agent creates a file with the path of a file hidden from it
- **THEN** applying refuses it, the step fails, and its result says the path already exists in the repository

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

### Requirement: Pushed only to the step's own branch
A valid result SHALL be committed with modes from git and pushed only to the step's own branch,
as a fast-forward of the step's commit; never to `main`, never forced, never `.github/workflows/`
(the pushing token has no `workflows` permission, which finalize's App manifest sets).

#### Scenario: The branch moved
- **WHEN** the step's branch has a commit the step didn't start from
- **THEN** the push is refused, no pull request is opened and the step fails

### Requirement: The pull request follows the conventions
The pull request's title, its description and the commit message SHALL come from fixed templates and the
issue's title, and SHALL follow `docs/conventions.md`. They SHALL hold no text from the agent.

#### Scenario: The repo's check of the title and description
- **WHEN** loom's check `pr-title` runs on a pull request that finalize opened
- **THEN** it passes

#### Scenario: A long issue title
- **WHEN** the issue's title doesn't fit a pull request title of 60 characters
- **THEN** the pull request's title is cut after a whole word, ends in `…` and has at most 60 characters

### Requirement: The run hands on its pull request
A run that opens a pull request SHALL hand on, for a later workflow, the repository, the pull request's
number, the full ID of the commit it pushed, the step and the number of its issue, as the run's artifact
`pull-request`. The commit SHALL be the one the run made, whatever the branch holds afterwards. A run that opens no pull request SHALL hand on
none of them.

#### Scenario: A run that opens a pull request
- **WHEN** the step `implement` ran on issue 7 of loom-e2e, and the finalize job has opened pull request 8 there
- **THEN** the run's artifact `pull-request` names loom-e2e, 8, the full ID of the commit it pushed, `implement` and 7

#### Scenario: Someone else pushes right after
- **WHEN** someone pushes another commit to the step's branch before the pull request is opened
- **THEN** the artifact names the commit that the run pushed, not the newer one

#### Scenario: A run that opens none
- **WHEN** GitHub refuses the push or the pull request, or the step works on no issue
- **THEN** the run has no artifact `pull-request`

### Requirement: Findings are checked and shown
When a step's result is findings, the finalize job SHALL check their form, and SHALL show on the run page how many
there are of each weight and each one that weighs `block` or `soon`. It SHALL fail when the form is wrong. It SHALL
get no token that can write to a repository, push nothing and open no pull request, whether the step works on an
issue or not. No line of a finding SHALL act as a workflow command.

#### Scenario: Findings on the run page
- **WHEN** a review of a loom-e2e commit hands back one finding of each weight
- **THEN** the job passes, and the run page counts all three and shows the place and text of `block` and `soon`

#### Scenario: Nothing found
- **WHEN** a review hands back an empty list
- **THEN** the job passes, and the run page says that the review found nothing

#### Scenario: Findings in the wrong form
- **WHEN** what the act job handed back isn't a list of findings, or one of them lacks its place or has another weight
- **THEN** the job fails, and the run page says what is wrong

#### Scenario: A finding that holds a workflow command
- **WHEN** a finding's text holds a line that is a GitHub workflow command
- **THEN** the run page shows the line, and the command doesn't act

### Requirement: A run hands on what its review counted
A run whose result is findings SHALL hand on, for a later workflow, the commit it reviewed and how many findings there
are of each weight, as the run's artifact `review`.

#### Scenario: A review that is done
- **WHEN** the finalize job has passed a review's findings
- **THEN** the run's artifact `review` names the commit and the number of `block`, `soon` and `note` findings, and holds none of their text

### Requirement: A proposal's pull request holds one change
A patch of the step `propose` SHALL pass only when all it changes is in the folder of one change, directly under
`openspec/changes/`, whose name is a change's name.

#### Scenario: Two changes at once
- **WHEN** the step `propose` hands back a patch that adds the changes `count-words` and `count-lines`
- **THEN** the finalize job fails, no pull request is opened, and the run page names both

#### Scenario: A change in the archive
- **WHEN** the step `propose` hands back a patch that changes a file under `openspec/changes/archive/`
- **THEN** the finalize job fails, no pull request is opened, and the run page names the file

### Requirement: A proposal's pull request leaves its Task open
The pull request of the step `propose` SHALL refer to its Task without closing it. Its title SHALL be `docs: propose `
and the Task's title. Its description SHALL say that merging it approves the change to be built.

#### Scenario: A Task gets a proposal
- **WHEN** the step `propose` ran on issue 7 of loom-e2e, "Count words", and its patch passed
- **THEN** loom-e2e has a pull request from `propose/7-count-words` to `main` with the title `docs: propose count words`, whose last line is `Refs tunnel49/loom-e2e#7`, and nothing in its title, description or commit message closes issue 7

#### Scenario: The repo's check of a proposal
- **WHEN** loom's check `pr-title` runs on a pull request that the step `propose` opened for a Task whose title has 70 characters
- **THEN** it passes, and the title ends in `…` and has at most 60 characters

### Requirement: The pull request shows the agent's report
When the agent left a report, the pull request that the step opens SHALL have it in one comment, as the
agent's own words and in a code fence it can't close. A report over 16 KiB SHALL be cut there, after a
whole character, and the comment SHALL say so. The report SHALL be nowhere in the pull request's title, its
description or the commit message. A comment that can't be made SHALL NOT undo the pull request.

#### Scenario: The agent's report is on the pull request
- **WHEN** the step's agent ended with a report and its patch became a pull request
- **THEN** the pull request has one comment, which holds the report, and its title, description and commit hold none of it

#### Scenario: A summary that tries to close its fence
- **WHEN** the agent's report holds ```` ``` ````, `Closes #1` and an image link
- **THEN** it is shown as text inside the fence, links no issue and shows no image

#### Scenario: A long report
- **WHEN** the agent's report is longer than 16 KiB
- **THEN** the comment holds its beginning, cut after a whole character, and says that it was cut

#### Scenario: No report
- **WHEN** the act job handed on a patch and no report
- **THEN** the pull request is opened without a comment, and the job succeeds

#### Scenario: GitHub refuses the comment
- **WHEN** GitHub opens the pull request and refuses the comment
- **THEN** the job succeeds, and the run page links the pull request and has a warning with GitHub's own message

### Requirement: A binary change is taken in every repository
A step's patch SHALL apply to the step's commit with the binary files it changes, adds or deletes, whether the
repository's object IDs are SHA-1 or SHA-256.

#### Scenario: Binary files in a SHA-256 repository
- **WHEN** a step's agent changes one binary file and adds another, both of which the policy allows, in a repository whose object IDs are SHA-256
- **THEN** the patch passes, and both files are in the result byte for byte as the agent left them

#### Scenario: Binary files in a SHA-1 repository
- **WHEN** the same happens in a repository whose object IDs are SHA-1
- **THEN** the patch passes, and both files are in the result byte for byte as the agent left them
