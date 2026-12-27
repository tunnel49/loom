# Tasks

## 1. What the agent is told (spec split-step)

- [ ] 1.1 Scenarios "Told to go through the Story's cases", "Told when to turn a Story down" and "Told what to ask", which the test of the spec
  `split-step` runs with the change `turn-down-a-story` named, and the spec's other scenarios still pass
- [ ] 1.2 `config/sandbox/split.yaml` and `config/sandbox/prompt-tasks.md` have the texts of the proposal, word for word

## 2. What the step hands back (specs step-result and step-artifacts)

- [ ] 2.1 Scenarios "Tasks and a question" and "Two empty lists", with the Story's cases
- [ ] 2.2 Scenario "The Story is turned down", with and without cases
- [ ] 2.3 Scenario "Tasks in the wrong form", for its new cases: neither a case nor a reason, a case of white space alone, a reason of white space alone without a case, a reason together with a Task, a
  reason together with a question, and an object that lacks `cases` or `turned_down`
- [ ] 2.4 Scenario "Downloading a run's artifacts": the act job uploads a result that turns a Story down encrypted, as it does Tasks

## 3. The flow (spec story-split)

- [ ] 3.1 Scenarios "Tasks and something unclear", "A Story that is too unclear" and "Nothing left to file"
- [ ] 3.2 Scenario "A Story that is turned down", for the comment and for what the job says at its end
- [ ] 3.3 Scenario "A case or a reason that tries to act", for each of the two
- [ ] 3.4 When GitHub refuses the comment on a Story that is turned down, the flow fails with GitHub's message and doesn't say that Tasks were
  filed

## 4. Documentation

- [ ] 4.1 `docs/sandbox.md` is right about what the step `split` hands back, when it turns a Story down, when it asks, what finalize checks and
  shows, and what the artifact `tasks` holds
- [ ] 4.2 `docs/factory-loop.md` says that the comment on the Story begins with the Story's cases, when a Story is turned down,
  what the Story gets then, and that what happens to it is up to a person
