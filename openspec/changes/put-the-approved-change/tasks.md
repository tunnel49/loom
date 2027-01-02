# Tasks

Scenarios without a spec's name are those of `approved-change`.

## 1. What the agent finds

- [ ] 1.1 Scenario "A new build"
- [ ] 1.2 Scenario "A change that takes a file away"
- [ ] 1.3 Scenario "The pull request has the change already"
- [ ] 1.4 Scenario "The Task was approved again"
- [ ] 1.5 Scenarios "A README that the change gives", "A README that the build wrote" and "A review of a commit on main"
- [ ] 1.6 Scenario "A copy without a change"
- [ ] 1.7 Scenario "A Task that needs no signature"

## 2. When it can't be put in

- [ ] 2.1 Scenario "A change that doesn't fit"
- [ ] 2.2 Scenario "No program"

## 3. What the agent can't change

- [ ] 3.1 Scenario "The agent edits the specifications", for both Steps in both sandboxes
- [ ] 3.2 Scenario "The agent writes about an area"
- [ ] 3.3 Scenario "A patch that changes them all the same"
- [ ] 3.4 Scenario "The agent changes a file in dialekt/" (spec `implement-step`)
- [ ] 3.5 Scenarios "What the agent can change in a Rust repository" and "What the agent finds in a Rust repository" (spec `implement-step`), with a file
  in `dialekt/spec/`

## 4. What the pull request brings

- [ ] 4.1 Scenario "The change and the code"
- [ ] 4.2 Scenario "Approved again while the Step runs"
- [ ] 4.3 Scenario "Not the change that prepare put in", for a change with another SHA-256, a missing change and a missing SHA-256
- [ ] 4.4 Scenario "The agent built nothing"
- [ ] 4.5 Scenario "A fix that needs no code"

## 5. What the agent is told, and when a fix starts

- [ ] 5.1 Scenario "Nothing to copy"
- [ ] 5.2 Scenario "The commit had another change"
- [ ] 5.3 Scenario "Nothing is in place"
- [ ] 5.4 Scenarios "Nothing to fix" and "Only the approval is new" (spec `fix-step`)

## 6. Documentation

- [ ] 6.1 `docs/design.md` says who puts the approved change into the specifications, when, and which approval counts
- [ ] 6.2 `docs/sandbox.md` says the same in detail: what `prepare` and `finalize` each do with the change, what the jobs hand on, what stops a Step, and
  what the agents of `implement` and `fix` can read and change under `dialekt/` in each sandbox
- [ ] 6.3 `docs/factory-loop.md` says what an agent is told of a change that is in place, and that a new approval alone is enough for the flow `fix`
