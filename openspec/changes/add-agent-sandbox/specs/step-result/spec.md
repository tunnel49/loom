# Spec Delta

## Purpose

Says how an agent step's patch is checked against its definition before anything is pushed, and
how a valid one becomes a pull request.

## ADDED Requirements

### Requirement: Checked on the applied result, against the step's commit
The patch SHALL be applied to a fresh checkout of the commit the step started from, never to
what the sandbox handed back as its input, and the changed paths and modes of that result SHALL
be what is checked, never the patch's own headers.

#### Scenario: A patch whose headers name another path
- **WHEN** a crafted patch's headers name `internal/a_test.go` but applying it changes `internal/a.go`
- **THEN** the step is checked on `internal/a.go` and rejected by a policy that allows only tests

### Requirement: Nothing from the patch is run
Checking and applying the patch SHALL run nothing it contains: no build, hook, filter or script.

#### Scenario: A patch adding a git hook and a filter
- **WHEN** the patch adds `.gitattributes` with a filter and a hooks folder, and the definition names neither
- **THEN** no filter or hook runs, and the patch is rejected

### Requirement: Changes outside the policy are rejected whole
Every added, changed or deleted path SHALL match the policy's `allow` patterns. One that doesn't
SHALL reject the whole patch and fail the step; nothing SHALL be filtered out to push the rest.

#### Scenario: One file outside the policy
- **WHEN** a patch changes three allowed test files and `internal/run/helper.go`, and the policy allows only tests
- **THEN** the step fails, its result names `internal/run/helper.go`, and nothing is pushed

#### Scenario: A deleted file
- **WHEN** the agent deletes a readable file in a folder it owns and the policy doesn't allow that path
- **THEN** the step fails and nothing is pushed

### Requirement: Unsafe entries are rejected
A patch SHALL be rejected when it names `.git` in any path or writes through a link. Symlinks,
submodules and executable bits are checked like any other change, by the policy alone.

#### Scenario: A write through a link
- **WHEN** the step's commit holds a link to a folder and the patch adds a file under it
- **THEN** applying refuses it, nothing is written through the link, and the step fails

#### Scenario: An executable bit
- **WHEN** the patch makes an allowed file and a file outside the policy executable
- **THEN** the step fails naming only the file outside the policy, and nothing is pushed

#### Scenario: A new file under a hidden file's name
- **WHEN** the agent creates a file with the path of a file hidden from it
- **THEN** applying refuses it, the step fails, and its result says the path already exists in the repository

### Requirement: Pushed only to the step's own branch
A valid result SHALL be committed with modes from git and pushed only to the step's own branch,
as a fast-forward of the step's commit; never to `main`, never forced, never `.github/workflows/`.

#### Scenario: The branch moved
- **WHEN** the step's branch has a commit the step didn't start from
- **THEN** the push is refused and the step fails

#### Scenario: A workflow file
- **WHEN** a definition names `/.github/workflows/ci.yaml` and the patch changes it
- **THEN** the push is refused, since the pushing token can't write workflows, and the step fails

### Requirement: The pull request is written from templates
The pull request's title, body and commit message SHALL come from fixed templates; the agent's
summary SHALL appear only in the body, in a code fence it can't close, within a size limit.

#### Scenario: A summary that tries to close its fence
- **WHEN** the agent's summary holds ```` ``` ````, `Closes #1` and an image link
- **THEN** the pull request body shows them as text inside the fence, links no issue and shows no image
