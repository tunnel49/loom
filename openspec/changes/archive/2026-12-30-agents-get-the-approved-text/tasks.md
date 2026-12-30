# Tasks

Scenarios without a spec's name are those of `signed-builds`. The tests use the stand-in for GitHub, with the edited issue on it, and files with the
approved copy.

## 1. What the agents are told

- [x] 1.1 Scenario "The title and the text were edited", for `implement`, `fix` and each reviewer that loom has
- [x] 1.2 Scenario "Someone without Write was the last to edit"
- [x] 1.3 Scenario "A fix of a signed Task"
- [x] 1.4 Scenario "A signed Task with a discussion" (spec `agent-sandbox`)
- [x] 1.5 Scenario "A signed Task without a change"
- [x] 1.6 Scenario "The approved text names an OpenSpec change"
- [x] 1.7 Scenario "The title of the pull request"

## 2. When there is no copy

- [x] 2.1 Scenario "No signed copy"
- [x] 2.2 Scenario "Not told whether a copy is needed"
- [x] 2.3 Scenario "A Step that needs no signed copy"; the other scenarios of the requirements that change in `agent-sandbox` still hold

## 3. Documentation

- [x] 3.1 `docs/design.md` says where the text comes from that an agent is told, with and without a signed Task, and whose last edit counts
- [x] 3.2 `docs/sandbox.md` says the same, where it tells of the issue a step works on, the step `fix`, the pull request's Why and the prompt's sources
- [x] 3.3 `docs/factory-loop.md` says what the agent of a signed Task is told, where it tells what an agent is told
