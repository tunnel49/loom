# Tasks

## 1. What every agent is told (spec agent-sandbox)

- [ ] 1.1 Scenario "The approved Change", with loom's own `prompt.md` and `fix.yaml`
- [ ] 1.2 Case: the prompts for findings, answers and Tasks begin with "You carry out one Step of a software factory" too
- [ ] 1.3 Scenario "Any change to files", with loom's own `review-with-history.yaml`. The scenario "The two reviewers' definitions" (spec
  `review-step`) still holds
- [ ] 1.4 Scenario "A name that code reads", with loom's own `split.yaml`

## 2. What `propose` and `split` are told

- [ ] 2.1 Scenarios "What the propose agent is asked", "Told to leave decisions", "Told to say what changes and why" and "Told loom's definitions of a
  Task and a change", which the test of the spec `propose-step` runs with the change `agents-are-told-our-terms` named, and the spec's other
  scenarios still pass
- [ ] 2.2 Case: `propose` is told "The Task to write the OpenSpec Change count-words for"
- [ ] 2.3 Scenario "Told loom's definitions of a Story and a Task", which the test of the spec `split-step` runs with this change named, and the spec's
  other scenarios still pass

## 3. Nothing but the case of letters

- [ ] 3.1 The files under `config/sandbox/`, and the texts in `internal/prepare`, `internal/act` and `internal/answers` that an agent is told, are the
  same as before when the case of letters is ignored. With case, they differ in the places that the proposal lists and in no other
- [ ] 3.2 The tests that quote these words quote the new ones, also where a test checks that an agent is not told them
