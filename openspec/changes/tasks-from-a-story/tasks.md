# Tasks

## 1. What the agent is told (specs agent-sandbox and split-step)

- [ ] 1.1 The spec `split-step` runs as a test, as `propose-step` does, with the change `tasks-from-a-story` named
- [ ] 1.2 Scenarios "Open and closed sub-issues" and "No sub-issues"
- [ ] 1.3 Scenarios "A sub-issue that the factory filed" and "A sub-issue that nobody vouches for", for each of its three
- [ ] 1.4 Scenario "Sub-issues that can't be read", for both
- [ ] 1.5 Scenario "The prompt of a step that hands back Tasks"

## 2. What the step hands back (specs step-result and step-artifacts)

- [ ] 2.1 Scenarios "Tasks and a question" and "Two empty lists", with the conditions in `finalize.yaml` as they are and
  `tasks.json` in `UPLOAD_DIR`
- [ ] 2.2 Scenario "Tasks in the wrong form", for each of its cases
- [ ] 2.3 Scenario "Downloading a run's artifacts", for the Tasks that the act job uploads

## 3. The flow (spec story-split)

- [ ] 3.1 Scenario "A Story that says enough", started by the name `split` as the form does
- [ ] 3.2 Scenarios "After a Task that is there already" and "Any other issue", for each of its five
- [ ] 3.3 Scenarios "Tasks and something unclear", "A Story that is too unclear" and "Nothing left to file"
- [ ] 3.4 Scenarios "A Task's text" and "Text that tries to act"
- [ ] 3.5 Scenarios "A change's name that is taken", for each of the three, and "After a change that nobody knows"
- [ ] 3.6 Scenario "GitHub's answer is lost", for each of the four
- [ ] 3.7 Scenarios "A start after one that broke off" and "What only looks unfinished", for each of its three
- [ ] 3.8 Scenarios "The step fails", for both, and "GitHub refuses the second Task"

## 4. Documentation

- [ ] 4.1 `docs/sandbox.md` has a section on the step beside those on the other steps, and is right about the kinds of result, their
  prompts, tools and artifacts, and about what of an issue an agent is told
- [ ] 4.2 `docs/factory-loop.md` says what the flow `split` does, how to start it from the form, what the Story gets and what to do
  after a start that broke off, and links the spec `story-split`
