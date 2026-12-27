# Tasks

## 1. The hook (spec agent-sandbox)

- [ ] 1.1 Scenario "A change that keeps the tests passing", also for a file that is added and one that is deleted
- [ ] 1.2 Scenario "A change that breaks a test"
- [ ] 1.3 Scenario "Code that doesn't build"
- [ ] 1.4 Scenario "A turn that changes nothing"
- [ ] 1.5 Scenario "A long output"
- [ ] 1.6 Scenario "A test that hangs"
- [ ] 1.7 Scenario "The agent ends while a test fails"
- [ ] 1.8 Scenario "A definition that names no folders"
- [ ] 1.9 Case: a named folder without a `go.mod` is passed over, and nothing is said of it
- [ ] 1.10 Case: in the agent's container, an agent that breaks a test gets its name and output

## 2. The step (spec implement-step)

- [ ] 2.1 Scenario "The agent breaks a test in build/"
- [ ] 2.2 Scenario "What the agent is told of the tests", with the words in the proposal

## 3. Documentation

- [ ] 3.1 `docs/sandbox.md` says how a definition names the folders, when their tests run and what the agent gets
