# Tasks

The test list, from the spec scenarios, in the order they will be taken.

## 1. The issue reaches the agent (specs agent-sandbox, step-artifacts)

- [x] 1.1 Scenario "A step on an issue in another repo": prepare hands the issue on, encrypted
- [ ] 1.2 Scenarios "A step on an issue in another repo" and "A step without an issue": what Claude Code is told
- [ ] 1.3 Scenario "An issue that can't be read": refused; no such issue; not a number

## 2. Only an operator's issue (spec agent-sandbox)

- [ ] 2.1 Scenario "An issue someone else wrote"
- [ ] 2.2 Scenario "An operator edits someone else's issue": its text; its title
- [ ] 2.3 Scenario "Someone else changes an operator's issue": its text; its title; a writer GitHub no longer knows
- [ ] 2.4 Scenario "A role that can't be read"

## 3. The workflow and documentation

- [ ] 3.1 Scenario "A step in another repo": the form's fields and the checkout
- [ ] 3.2 Update `docs/sandbox.md`, `docs/usage.md`, `CLAUDE.md` and the workflow's header
