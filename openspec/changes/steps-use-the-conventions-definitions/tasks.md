# Tasks

## 1. What a step can be given (spec agent-sandbox)

- [ ] 1.1 Scenario "One of loom's own issues"
- [ ] 1.2 Scenario "A repository without the conventions"
- [ ] 1.3 Scenario "The conventions change"
- [ ] 1.4 Scenario "A step that doesn't ask for the conventions"
- [ ] 1.5 Scenario "No conventions to give", for a file without the section and for no file

## 2. What the two steps are told (specs split-step and propose-step)

- [ ] 2.1 `config/sandbox/split.yaml` and `config/sandbox/propose.yaml` ask for the conventions and have the texts of the proposal, word for word
- [ ] 2.2 Scenarios "What the split agent is asked" and "Told loom's definitions of a Story and a Task", which the test of the spec `split-step`
  runs with the change `steps-use-the-conventions-definitions` named, and the spec's other scenarios still pass
- [ ] 2.3 Scenario "Told loom's definitions of a Task and a change", which the test of the spec `propose-step` runs with this change named, and the
  spec's other scenarios still pass
- [ ] 2.4 Case: with both definitions and the `docs/conventions.md` of this repository as they are, each step's agent is told that file's section
  "Issues" word for word, for an issue in `tunnel49/loom` and for one in `tunnel49/loom-e2e`

## 3. Documentation

- [ ] 3.1 `docs/sandbox.md` says how a definition asks for the conventions on issues, where they come from and when the step fails, and that `split`
  and `propose` are told them
- [ ] 3.2 `docs/factory-loop.md` is right about what an agent is told
- [ ] 3.3 The introduction of `docs/conventions.md` says that the steps `split` and `propose` are told its section "Issues" and find it by that
  heading. The section itself stays as it is
