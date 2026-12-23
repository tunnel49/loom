# Tasks

The test list, from the spec scenarios.

## 1. The modules (spec step-artifacts)

- [x] 1.1 Scenario "A commit that needs another module"
- [x] 1.2 Scenario "A module that isn't the one in go.sum"
- [x] 1.3 Scenario "A module that can't be had"
- [x] 1.4 Scenario "A step that doesn't open go.mod"

## 2. The agent's container (spec agent-sandbox)

- [ ] 2.1 Scenario "A test that runs git"
- [ ] 2.2 Scenario "A Go module that needs another module"
- [ ] 2.3 Scenario "git at the workspace's root"

## 3. The implement step (spec implement-step)

- [ ] 3.1 Scenario "What the agent finds"
- [ ] 3.2 Scenario "The agent tests all of loom": tried by hand with this change's definition and image. The
  one test that failed there for want of a network now says that it needs gVisor.

## 4. Documentation

- [ ] 4.1 `docs/sandbox.md`
