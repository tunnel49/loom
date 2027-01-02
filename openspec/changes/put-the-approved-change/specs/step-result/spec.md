## MODIFIED Requirements

### Requirement: The finalize job checks the step's patch
After the act job, the finalize job SHALL check the patch that job handed back against the step's
definition on loom's `main`, and SHALL list the files the patch changes on the run page. It SHALL fail,
and say why on the run page, when the patch is rejected, changes nothing or can't be decrypted. An
empty patch of `fix` SHALL pass when the approved change alone changes the pull request (spec approved-change). The job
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
The patch SHALL be applied to a fresh checkout of the commit the step started from, in which the
job has itself put the Task's approved change if there is one (spec approved-change), never to
what the sandbox handed back as its input, and the changed paths and modes of that result SHALL
be what is checked, never the patch's own headers.

#### Scenario: A patch whose headers name another path
- **WHEN** a crafted patch's headers name `internal/a_test.go` but applying it changes `internal/a.go`
- **THEN** the step is checked on `internal/a.go` and rejected by a policy that allows only tests
