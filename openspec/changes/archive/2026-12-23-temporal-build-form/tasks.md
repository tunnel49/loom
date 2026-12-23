# Tasks

The test list, from the spec scenarios, in the order they will be taken.

## 1. The job (spec change-build)

- [x] 1.1 Scenario "A build that succeeds"
- [x] 1.2 Scenario "A build that fails"
- [x] 1.3 Scenario "Temporal can't be reached"
- [x] 1.4 Scenario "The job is run again"
- [x] 1.5 Scenario "The next job is for another issue"
- [x] 1.6 Scenario "Another issue's build is open"

## 2. The workflow file, ci and documentation

- [x] 2.1 `build.yaml`, with the operator check first (scenario "Someone else tries") and one group per
  repository in which every run keeps its place
- [x] 2.2 ci runs Temporal's local server for the tests
- [x] 2.3 Update `CLAUDE.md`, `docs/setup.md` and `docs/factory-loop.md`
