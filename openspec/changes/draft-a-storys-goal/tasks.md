# Tasks

## 1. Which issues get a round (spec issue-discussion)

- [ ] 1.1 Scenario "A Story gets an answer"
- [ ] 1.2 Scenario "Another type of issue", for a Bug, an issue without a type and a pull request
- [ ] 1.3 Scenario "An issue that isn't active", for a Story as for a Task, closed and without the label
- [ ] 1.4 The spec's other scenarios still hold for a Task

## 2. What the step is told (spec discuss-step)

- [ ] 2.1 Scenario "The type of the issue", for a Story and a Task
- [ ] 2.2 Scenario "An issue without a type"; the message of every other step stays as it is, and GitHub isn't asked for the
  type there
- [ ] 2.3 Scenario "GitHub doesn't give the type"
- [ ] 2.4 Scenarios "Told to give the whole goal", "Told to ask for what nobody has said" and "Told when a Story needs an
  answer", on the definition `config/sandbox/discuss.yaml` itself, which has the proposal's lines word for word
- [ ] 2.5 Scenario "What is asked on a Task"
- [ ] 2.6 Scenarios "Something passed on from the owner" and "What else Claude's sessions write"
- [ ] 2.7 The spec's other scenarios still hold

## 3. Documentation

- [ ] 3.1 `docs/factory-loop.md` says that the flow `discuss` works on Stories too, what the answer on a Story holds, and how a
  round is started there
- [ ] 3.2 `docs/sandbox.md` says that the step `discuss` is told the issue's type, what it is asked on a Story, and what a
  comment by `t49-wren` counts for there
