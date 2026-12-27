# Tasks

## 1. What the agent is told (spec split-step)

- [ ] 1.1 Scenarios "Told to say what a Task assumes" and "Told what to ask", which the test of the spec `split-step` runs with the change
  `tasks-say-what-they-assume` named, and the spec's other scenarios still pass
- [ ] 1.2 `config/sandbox/split.yaml` and `config/sandbox/prompt-tasks.md` have the texts of the proposal, word for word

## 2. What the step hands back (spec step-result, which stays as it is)

- [ ] 2.1 Scenario "Tasks and a question", with one Task that assumes something and one with an empty list: `tasks.json` holds both word for
  word
- [ ] 2.2 Scenario "Tasks in the wrong form", for a Task that lacks `assumes` and for one with an empty text in it

## 3. The filed Task (spec story-split)

- [ ] 3.1 Scenarios "A Task's text" and "A Task that assumes nothing"
- [ ] 3.2 Scenario "Text that tries to act", with what the Task assumes

## 4. Documentation

- [ ] 4.1 `docs/sandbox.md` is right about the parts of a Task that the step `split` hands back, and about what it asks and what it assumes
- [ ] 4.2 `docs/factory-loop.md` says that a filed Task shows what it assumes, that this is what to check and correct before the Task is
  worked on, and that the comment on the Story asks only what a person has to answer
