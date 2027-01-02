# Tasks

## 1. The record (spec step-result)

- [ ] 1.1 Scenario "An issue becomes a pull request", with the workflow in the branch's name
- [ ] 1.2 Scenario "A build in the sandbox rust"
- [ ] 1.3 Scenario "A title that looks like a record"
- [ ] 1.4 Scenario "The sandbox isn't one workflow's", for none and for two

## 2. The fix (spec pull-request-fix)

- [ ] 2.1 Scenario "The texts are edited after the build"
- [ ] 2.2 Scenario "The workflow on record has no sandbox"
- [ ] 2.3 Scenario "A second fix"
- [ ] 2.4 Scenario "The workflow on record is named"
- [ ] 2.5 Scenario "Another workflow is named", for `go` and `cobol`
- [ ] 2.6 Scenario "The workflow on record is gone", for both branches
- [ ] 2.7 Scenario "A pull request without a record"

## 3. The settings and the flows (spec change-build)

- [ ] 3.1 Scenario "Two workflows with the same sandbox", for `rust` and for none, each for a build and a fix
- [ ] 3.2 Scenarios "A fix for a Task about Rust" and "A fix with a named workflow", for a pull request without a record
- [ ] 3.3 Scenario "The next job names another workflow for a fix"

## 4. Documentation

- [ ] 4.1 `docs/sandbox.md`, `docs/design.md` and the comment at the top of `config/build-workflows.yaml` say what decides the sandbox of a
  fix, where the record is, and that each workflow has a sandbox of its own, and no longer that `fix` goes by `## Code` alone
- [ ] 4.2 `docs/factory-loop.md` says in which workflow the flow `fix` runs its step and when it refuses one, and `docs/conventions.md` how
  the branch of a build is named
