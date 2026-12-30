# Tasks

Scenarios without a spec's name are those of `signed-builds`. Tests use the stand-ins for GitHub and Temporal that `build/` has, with the edited issue on
GitHub and a file with the approved text.

## 1. The sandbox of a signed Task

- [ ] 1.1 Scenario "The kind was edited after the approval", for the flow `build` and for `task` when a build is due
- [ ] 1.2 Scenario "A fix after the kind was edited"
- [ ] 1.3 Scenario "The approved text says no kind"
- [ ] 1.4 Scenario "No workflow takes the approved kind"
- [ ] 1.5 Scenario "A Task that needs no signed copy"

## 2. A flow that an earlier job left

- [ ] 2.1 Scenario "The flow that was left is for another Task"
- [ ] 2.2 Scenario "The Task was approved again before the job is run again"
- [ ] 2.3 Scenario "The flow that was left has no copy"

## 3. When there is no copy

- [ ] 3.1 Scenario "The copy is missing", for `build`, `fix` and `task`
- [ ] 3.2 Scenario "The job isn't told whether a copy is needed", for `build`, `fix` and `task`
- [ ] 3.3 Scenario "The flow task finds that a build is due"
- [ ] 3.4 Scenario "The flow task finds that the design is due" still holds

## 4. What stays

- [ ] 4.1 Scenario "An issue that can't be read" (spec `change-build`); the requirement's other scenarios still hold

## 5. Documentation

- [ ] 5.1 `docs/sandbox.md`, where it tells how a build workflow gets its Tasks, and the comment in `config/build-workflows.yaml` say which text the kind
  is read from, with and without a signed Task
- [ ] 5.2 `docs/factory-loop.md`, where it tells of a Task that isn't signed, says that `task` stops before it starts a Step when a build is due, and that a
  flow keeps to the approval it was started with
- [ ] 5.3 `docs/design.md`, where it tells of the signature, says that the approved text picks the sandbox too
