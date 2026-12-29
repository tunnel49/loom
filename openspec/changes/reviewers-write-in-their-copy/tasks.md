# Tasks

## 1. Which definitions are accepted (spec sandbox-definition)

- [ ] 1.1 Scenario "Every path writable in a review", for each way to write it that is refused today: `/`, `**`, `/*` and `*`
- [ ] 1.2 Scenario "Every path writable with another result", for a patch, an answer and Tasks
- [ ] 1.3 Scenario "Every path allowed"
- [ ] 1.4 Scenario "A general loosening" still holds

## 2. What a reviewer can do and is told (specs agent-sandbox and review-step)

- [ ] 2.1 Scenario "A review that writes in its copy", in the containers for real
- [ ] 2.2 Scenario "The three reviewers' definitions", with the files in `config/sandbox/`
- [ ] 2.3 Scenario "What a reviewer is told about its copy", with loom's own `prompt-findings.md`, which has the paragraph of the proposal word for word
- [ ] 2.4 Scenario "What the review agent finds", which the test of the spec `review-step` runs with the Change `reviewers-write-in-their-copy`
  named, and the spec's other scenarios still pass
- [ ] 2.5 Scenario "What a general review is given"

## 3. What stays

- [ ] 3.1 Scenarios "What the discuss agent can change" (spec `discuss-step`) and "What the split agent can change" (spec `split-step`) still pass, with
  the definitions and prompts of both Steps unchanged
- [ ] 3.2 Scenario "A .git folder made by the agent" (spec `agent-sandbox`) still holds for a Step whose result is a patch

## 4. Documentation

- [ ] 4.1 `docs/sandbox.md` says that a reviewer can write anywhere in its copy and that only its findings are handed back, and that only a definition whose
  result is findings may make every path writable. It no longer says that a reviewer can write only in `/tmp`, that `review` changes nothing, or
  that no definition can open everything for writing
