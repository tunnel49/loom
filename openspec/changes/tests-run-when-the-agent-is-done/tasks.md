# Tasks

## 1. When the tests run (spec agent-sandbox)

- [ ] 1.1 Scenario "The agent changes files over several turns"
- [ ] 1.2 Scenario "All tests pass"
- [ ] 1.3 Scenario "The agent changed no file"
- [ ] 1.4 Scenario "The tests leave a file behind"
- [ ] 1.5 Scenario "A named folder without a Go module"
- [ ] 1.6 Scenario "A definition that names no folders"

## 2. What the agent hears (spec agent-sandbox)

- [ ] 2.1 Scenario "A test fails", with the words in the proposal
- [ ] 2.2 Scenario "Code that doesn't build"
- [ ] 2.3 Scenario "A long output"
- [ ] 2.4 Scenario "A test that hangs"
- [ ] 2.5 Scenario "The agent needs several tries"
- [ ] 2.6 Scenario "The agent says again that it is done"

## 3. The log (spec agent-sandbox)

- [ ] 3.1 Scenario "A run that fails and one that passes"
- [ ] 3.2 Scenario "A run in which the code doesn't build"

## 4. The Step (spec implement-step)

- [ ] 4.1 Scenario "The agent is done while a test in build/ fails", in the containers
- [ ] 4.2 Scenario "What the agent is told of the tests", with the sentence in the proposal. The comment on `test-folders` in
  `config/sandbox/implement.yaml` says when the tests run now

## 5. Documentation

- [ ] 5.1 `docs/sandbox.md` says when the tests run, what the agent gets and when it gets nothing, and where the log shows each run
