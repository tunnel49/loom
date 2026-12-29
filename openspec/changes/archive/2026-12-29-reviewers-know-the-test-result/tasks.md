# Tasks

## 1. The log's line (spec agent-sandbox)

- [x] 1.1 Scenarios "A run that fails and one that passes" and "A run in which the code doesn't build"
- [x] 1.2 Scenario "One of two folders fails"
- [x] 1.3 Scenario "A folder without tests"

## 2. From the test run to the commit (specs step-artifacts and step-result)

- [x] 2.1 Scenario "The tests' result is handed on", also when the sign-in to Google Cloud runs out while the agent works
- [x] 2.2 Scenarios "All tests passed" and "Several runs"
- [x] 2.3 Scenario "Handed on with a failing test"
- [x] 2.4 Scenario "The last run was stopped"
- [x] 2.5 Scenario "Nothing was tested"
- [x] 2.6 Scenario "The agent prints a result of its own"
- [x] 2.7 Scenario "The Change is archived after the run"
- [x] 2.8 Scenario "A test's name that tries to act"
- [x] 2.9 Scenario "The result can't be read"
- [x] 2.10 Scenario "Another Step"
- [x] 2.11 Scenarios "The repo's check of the title and description" and "A long issue title" still pass

## 3. What a reviewer is told (spec agent-sandbox)

- [x] 3.1 Scenario "The tests passed", with the words in the proposal
- [x] 3.2 Scenario "Some tests failed"
- [x] 3.3 Scenario "The Change wasn't archived"
- [x] 3.4 Scenario "A commit without a result"
- [x] 3.5 Scenarios "A later commit" and "A commit that was changed under the same message"
- [x] 3.6 Scenario "A commit on main that carries a result"
- [x] 3.7 Scenario "A result that is garbled"

## 4. Documentation

- [x] 4.1 `docs/sandbox.md` says what the log's line names, how the result gets from the test run to a reviewer, what a reviewer is told, and when it is
  told nothing
