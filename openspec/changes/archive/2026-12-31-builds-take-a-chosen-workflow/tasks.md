# Tasks

All scenarios are those of the spec `change-build`.

## 1. A workflow is named

- [x] 1.1 Scenario "Rust is named for a Task that says no kind"
- [x] 1.2 Scenario "Go is named for a Task that says another kind", for both kinds
- [x] 1.3 Scenario "The issue is edited after the start"
- [x] 1.4 Scenario "The flow task builds with a named workflow"
- [x] 1.5 Scenario "The flow task finds that the design is due"
- [x] 1.6 Scenario "A workflow that loom doesn't have", for `build`, and for `task` with either phase due
- [x] 1.7 Scenario "The next build of the same Task"
- [x] 1.8 Scenario "A fix with a named workflow"

## 2. A build that was left

- [x] 2.1 Scenario "The next job names another workflow", for `go` and for none
- [x] 2.2 Scenario "The job with a named workflow is run again"

## 3. No workflow is named

- [x] 3.1 The scenarios of "A build workflow takes Tasks by the kind of code they change" still hold

## 4. Documentation

- [x] 4.1 `docs/sandbox.md` and the comment at the top of `config/build-workflows.yaml` say how a named workflow and `## Code`
  decide a build's sandbox, and that `fix` goes by `## Code` alone. `docs/sandbox.md` also says that the form has no field for the name yet
- [x] 4.2 `docs/design.md` says what decides the sandbox of a build
