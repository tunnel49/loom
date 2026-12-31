# Tasks

## 1. Lines that no test runs (spec agent-sandbox)

- [x] 1.1 Scenario "A new line without a test", with the words in the proposal
- [x] 1.2 Scenario "The agent adds the test"
- [x] 1.3 Scenario "Old code without a test"
- [x] 1.4 Scenario "The tests run once for both"
- [x] 1.5 Scenario "A line in build/ while a test in the root fails"
- [x] 1.6 Scenario "Code that can't be measured"
- [x] 1.7 Scenario "A repository without a list of linters"
- [x] 1.8 Scenario "All tests pass" still passes
- [x] 1.9 Scenario "A test that needs gVisor", with the words in the proposal
- [x] 1.10 Scenario "No test skipped itself"

## 2. What the linters find (spec agent-sandbox)

- [x] 2.1 Scenario "A new finding", with the words in the proposal
- [x] 2.2 Scenario "A finding that was there before"
- [x] 2.3 Scenario "A function that was too complex and has grown"
- [x] 2.4 Scenario "A finding in build/"

## 3. Ending with something left (spec agent-sandbox)

- [x] 3.1 Scenario "The agent leaves some of it"
- [x] 3.2 Scenario "More than fits"
- [x] 3.3 Scenario "An image without golangci-lint"
- [x] 3.4 Scenario "golangci-lint fails", also when it runs out of time
- [x] 3.5 Scenario "The numbers of two runs"

## 4. golangci-lint in the image (spec agent-sandbox)

- [x] 4.1 Scenario "The linters' tests in the agent's container"
- [x] 4.2 Scenario "The image and the list name another version"
- [x] 4.3 Scenario "Another file in the place of golangci-lint"

## 5. The Step (spec implement-step)

- [x] 5.1 Scenario "The agent is done with an untested line and a finding", in the containers
- [x] 5.2 Scenario "What the agent is told of the tests", with the words in the proposal

## 6. Documentation

- [x] 6.1 `docs/sandbox.md` says what the agent is told beside failing tests, in which repositories, how it tells what only ci can run, and what the
  log counts. It names golangci-lint among what the image for Go holds, how it is checked, and that a newer version is taken in `images/agent/` and
  `config/golangci.yaml` together
