# Tasks

## 1. What the agent is told (spec agent-sandbox)

- [ ] 1.1 Scenario "A Task whose change isn't there yet"
- [ ] 1.2 Scenario "A Task whose change is there"
- [ ] 1.3 Scenario "An issue that names no change", and that every other step still takes one as it does today

## 2. The step (spec propose-step)

- [ ] 2.1 Scenarios "What the propose agent is asked" and "Told to leave decisions"
- [ ] 2.2 Scenario "A Task gets its change"
- [ ] 2.3 Scenario "What the propose agent can change"

## 3. Its pull request (spec step-result)

- [ ] 3.1 Scenario "A Task gets a proposal"
- [ ] 3.2 Scenario "The repo's check of a proposal"
- [ ] 3.3 Scenario "Two changes at once"
- [ ] 3.4 Scenario "A change in the archive"
- [ ] 3.5 Scenario "An issue becomes a pull request" still holds for the step `implement`

## 4. Merging (spec factory-merge)

- [ ] 4.1 Scenario "A run of the propose step"

## 5. Documentation

- [ ] 5.1 `docs/sandbox.md` has a section on the step beside the one on the step that reviews, and `docs/factory-loop.md`
  says where a change can come from
