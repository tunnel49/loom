# Tasks

The test list, from the spec scenarios, in the order they will be taken.

## 1. The patch's container (spec step-artifacts)

- [ ] 1.1 Case: under gVisor for real, a changed file and an added one are both in the patch
- [ ] 1.2 Scenario "Files that would change how git works"
- [ ] 1.3 Scenario "A file the agent made unreadable"
- [ ] 1.4 Case: the container has no network, both folders are read-only and DirectFS is off
- [ ] 1.5 Case: the scenarios "A link to a secret file" and "A .git folder made by the agent" of `add-agent-sandbox` still hold

## 2. The act job (spec step-artifacts)

- [ ] 2.1 Case: the job pulls both images before the step's command, and makes the patch after it
- [ ] 2.2 Scenario "The patch can't be made"

## 3. Documentation

- [ ] 3.1 Update `docs/sandbox.md` (one container, not two), D4 of `add-agent-sandbox` and `CLAUDE.md`
