## ADDED Requirements

### Requirement: A fix runs in the workflow that built the pull request
The step `fix` SHALL run in the sandbox of the build workflow on the pull request's record, or in none when that workflow has none. The
record is what stands between `implement/<issue>-` and the first `_` in the name of its branch. The flow SHALL start no step, and say why,
when another workflow was named for it, or when loom's settings don't have the one on record. Without a `_` there is no record: `## Code`
in the issue SHALL decide, and a named workflow SHALL have no effect.

#### Scenario: The texts are edited after the build
- **WHEN** a build with the workflow `rust` has opened pull request 8 from the branch `implement/7-rust_count-words`, issue 7 and the description of pull request 8 then get `go` under `## Code`, and the flow `fix` is started for issue 7 with no workflow named
- **THEN** the step `fix` is started in the sandbox `rust`

#### Scenario: The workflow on record has no sandbox
- **WHEN** the flow `fix` is started with no workflow named for a pull request from the branch `implement/7-go_count-words`, the workflow `go` has no sandbox, and issue 7 has `rust` under `## Code`
- **THEN** the step `fix` is started in no sandbox

#### Scenario: A second fix
- **WHEN** a fix has pushed the commit `beef42` to the pull request from the branch `implement/7-rust_count-words`, and the flow `fix` is started for issue 7 again, with no workflow named
- **THEN** the step `fix` is started on `beef42` in the sandbox `rust`

#### Scenario: The workflow on record is named
- **WHEN** the flow `fix` is started with the workflow `rust` for the pull request from the branch `implement/7-rust_count-words`
- **THEN** the step `fix` is started in the sandbox `rust`

#### Scenario: Another workflow is named
- **WHEN** the flow `fix` is started with the workflow `go`, or with `cobol`, which the settings don't have, for the pull request from the branch `implement/7-rust_count-words`
- **THEN** no step is started, and the flow fails with a message that links the pull request and names `rust` as the workflow that built it and the other as the one that was asked for

#### Scenario: The workflow on record is gone
- **WHEN** the flow `fix` is started with no workflow named for a pull request from the branch `implement/7-cobol_count-words` or `implement/7-_count-words`, and the settings have `go` and `rust`
- **THEN** no step is started, and the flow fails with a message that links the pull request, holds the branch's name, and names `go` and `rust` as the workflows there are

#### Scenario: A pull request without a record
- **WHEN** the flow `fix` is started with no workflow named for a pull request from the branch `implement/7-rust-words`, and issue 7 has no `## Code`
- **THEN** the step `fix` is started in no sandbox
