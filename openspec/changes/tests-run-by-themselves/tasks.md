# Tasks

## 1. Tests that run by themselves (spec agent-sandbox)

- [ ] 1.1 Scenario "A definition that names no folders"
- [ ] 1.2 Scenario "Tests that pass"
- [ ] 1.3 Scenario "An agent that breaks a test", also with a failing subtest, which is named without the test it belongs to
- [ ] 1.4 Scenario "Code that doesn't build"
- [ ] 1.5 Scenario "Many failures", with long output, and with names alone that are too long
- [ ] 1.6 Scenario "A folder without a Go module", and one where no named folder has one: nothing runs and nothing is said
- [ ] 1.7 Case: in the containers, an agent that breaks a test is sent back and puts it right, and one whose tests pass causes no
  request more

## 2. What failed before (spec agent-sandbox)

- [ ] 2.1 Scenario "A test that failed before"
- [ ] 2.2 Scenario "One from before and one of the agent's"
- [ ] 2.3 Scenario "A package that didn't build before", also for one that stopped before all its tests had run

## 3. Coming to an end (spec agent-sandbox)

- [ ] 3.1 Scenario "A test that never passes", and in the containers
- [ ] 3.2 Case: more than 20 failing tests, and a subtest whose name looks like a workflow command
- [ ] 3.3 Scenario "Few turns left", and with 100 turns used the agent is still sent back
- [ ] 3.4 Scenario "The agent is stopped after it was sent back"
- [ ] 3.5 Scenario "A test that hangs"
- [ ] 3.6 Scenario "Tests that don't finish at the end"
- [ ] 3.7 Scenario "Tests that don't finish before the agent starts", also when Go gives no result for any package
- [ ] 3.8 Scenario "An agent that takes long"

## 4. The step (spec implement-step)

- [ ] 4.1 Scenario "The agent breaks a test in build/"
- [ ] 4.2 Scenario "What the agent is told of the tests", with the words in the proposal
- [ ] 4.3 Scenario "The other steps"
- [ ] 4.4 Scenario "The two definitions" (spec `fix-step`) still holds: `fix` and `implement` open and allow the same, and differ in
  these folders

## 5. Documentation

- [ ] 5.1 `docs/sandbox.md` says how a definition names the folders, when their tests run, what sends the agent back, what
  ends that, and what the run page then says. Where it says how `fix` differs from `implement`, and how the agent learns about
  builds, it is right again
