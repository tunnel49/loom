## ADDED Requirements

### Requirement: A build's branch records its workflow
The finalize job SHALL name the branch of the step `implement` `implement/<issue>-<workflow>_<title>`, with the build workflow that loom's
settings have for the sandbox the step ran in, or for none when it ran in none. When the settings don't have exactly one such workflow,
the job SHALL push nothing, fail, and say so on the run page.

#### Scenario: A build in the sandbox rust
- **WHEN** the step `implement` ran in the sandbox `rust` on issue 7 of loom-e2e, "Count words", its patch passed, and in loom's settings the workflow `rust` has that sandbox
- **THEN** the pull request comes from the branch `implement/7-rust_count-words`

#### Scenario: A title that looks like a record
- **WHEN** the step `implement` ran in no sandbox on issue 7, "rust_count words", its patch passed, and in loom's settings the workflow `go` has no sandbox
- **THEN** the pull request comes from the branch `implement/7-go_rust-count-words`

#### Scenario: The sandbox isn't one workflow's
- **WHEN** the step `implement` ran in the sandbox `rust`, its patch passed, and no workflow in loom's settings has that sandbox, or two have it
- **THEN** the job fails, nothing is pushed, no pull request is opened, and the run page names the sandbox and `config/build-workflows.yaml`

## MODIFIED Requirements

### Requirement: A step on an issue ends in a pull request
When the patch of a step that works on an issue has passed, the finalize job SHALL push it as one commit
on the step's commit to the step's own branch, open a pull request from there to `main`, and link it on the run
page. The pull request SHALL close the issue, unless the step is `propose`. The commit's author SHALL be the App
the job signs in as. The step `fix` SHALL open none, and add to the one it fixes instead. A step that works on no issue
SHALL push nothing.

#### Scenario: An issue becomes a pull request
- **WHEN** the step `implement` ran in no sandbox on issue 7 of loom-e2e, "Count words", its patch passed, and in loom's settings the workflow `go` has no sandbox
- **THEN** loom-e2e has a branch `implement/7-go_count-words` with one commit on the step's commit, holding the patch's changes, and a pull request from it to `main` that closes issue 7, linked on the run page

#### Scenario: GitHub refuses the pull request
- **WHEN** GitHub refuses to open the pull request
- **THEN** the job fails, and the run page holds GitHub's own message and names the branch that was pushed
