# step-result Specification

## Purpose

Says how an agent step's patch is checked against its definition before anything uses it.

## Requirements

### Requirement: The finalize job checks the step's patch
After the act job, the finalize job SHALL check the patch that job handed back against the step's
definition on loom's `main`, and SHALL list the files the patch changes on the run page. It SHALL fail,
and say why on the run page, when the patch is rejected, changes nothing or can't be decrypted. It
SHALL hold no token that can write to a repository.

#### Scenario: A patch within the policy
- **WHEN** the act job hands back a patch that changes one file and adds another, both allowed by the step's policy
- **THEN** the finalize job passes, and the run page lists the two files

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
