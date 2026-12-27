# Tasks

## 1. What the step is told

- [x] 1.1 Scenario "A Task whose change is to be written" (spec `agent-sandbox`), with the change in the commit and without it,
  on the definition `config/sandbox/propose.yaml` itself
- [x] 1.2 Scenario "Told to follow the discussion" (spec `propose-step`)
- [x] 1.3 Scenario "Told to leave open questions to a person" (spec `propose-step`)
- [x] 1.4 The other scenarios of both specs still hold, and the step `implement` is still told no comment

## 2. Documentation

- [x] 2.1 `docs/sandbox.md` and `docs/factory-loop.md` say that the step `propose` is told the discussion, what counts when it
  and the Task's text differ, and that the agent also writes nothing when a question in it is still open
