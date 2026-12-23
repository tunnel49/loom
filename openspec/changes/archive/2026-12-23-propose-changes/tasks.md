# Tasks

## 1. What the agent is told (spec agent-sandbox)

- [x] 1.1 Scenario "A Task whose change isn't there yet"
- [x] 1.2 Scenario "A Task whose change is there"
- [x] 1.3 Scenario "An issue that names no change", and that every other step still takes one as it does today

## 2. The step (spec propose-step)

- [x] 2.1 Scenarios "What the propose agent is asked" and "Told to leave decisions"
- [x] 2.2 Scenario "A Task gets its change"
- [x] 2.3 Scenario "What the propose agent can change"

## 3. Its pull request (spec step-result)

- [x] 3.1 Scenario "A Task gets a proposal"
- [x] 3.2 Scenario "The repo's check of a proposal"
- [x] 3.3 Scenario "Two changes at once"
- [x] 3.4 Scenario "A change in the archive"
- [x] 3.5 Scenario "An issue becomes a pull request" still holds for the step `implement`

## 4. Merging (spec factory-merge)

- [x] 4.1 Scenario "A run of the propose step"

## 5. Documentation

- [x] 5.1 `docs/sandbox.md` has a section on the step beside the one on the step that reviews, and `docs/factory-loop.md`
  says where a change can come from
