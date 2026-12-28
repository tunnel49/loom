# Tasks

The scenarios are those of the requirement "Only an issue from someone with Write in loom reaches the agent" (spec `agent-sandbox`).

## 1. Who wrote the issue

- [ ] 1.1 Scenario "An issue that the factory wrote", with the Step `propose` on a Task that `github-actions[bot]` filed in loom and nobody
  changed: its agent is given the Task's title and text
- [ ] 1.2 The same scenario, for an issue in loom that someone without Write opened and `github-actions[bot]` then
  changed, and for one that it renamed
- [ ] 1.3 Scenario "Someone else changes what the factory wrote", with the Step `propose` on the Task of 1.1, once for its text and once for its title
- [ ] 1.4 Scenario "A workflow's issue in another repository"
- [ ] 1.5 Scenario "Another App's issue"
- [ ] 1.6 Case: an issue in loom last written by an account with the login `github-actions` that isn't a `Bot` is refused
- [ ] 1.7 The requirement's other five scenarios still hold, with the messages they have today, and so do those on comments and sub-issues

## 2. Documentation

- [ ] 2.1 `docs/sandbox.md` names the exception where it says whose issue is used, under "The issue a step works on", and in the point "Prompt
  sources". It links the spec `openspec/specs/agent-sandbox/spec.md`
- [ ] 2.2 `docs/factory-loop.md` no longer says that someone with Write has to change a filed Task before it is worked on. It says that the Steps
  work on it as it was filed, that what it assumes is still what to check before it is started, and that a change by someone without Write stops
  the next Step
