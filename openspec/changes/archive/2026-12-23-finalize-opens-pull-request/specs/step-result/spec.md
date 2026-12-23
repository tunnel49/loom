# Spec Delta

## MODIFIED Requirements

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

## ADDED Requirements

### Requirement: A step on an issue ends in a pull request
When the patch of a step that works on an issue has passed, the finalize job SHALL push it as one commit
on the step's commit to the step's own branch, open a pull request from there to `main` that closes the
issue, and link it on the run page. The commit's author SHALL be the App the job signs in as. A step that
works on no issue SHALL push nothing.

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
