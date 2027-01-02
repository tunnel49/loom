# Tasks

## 1. The checks together (spec agent-sandbox)

- [ ] 1.1 Scenario "Every check passes"
- [ ] 1.2 Scenario "Two checks fail"
- [ ] 1.3 Scenario "A check that can't be made"
- [ ] 1.4 Scenario "A Step that has no tests run, in the image for Rust"

## 2. Each check (spec agent-sandbox)

- [ ] 2.1 Scenario "A container without gVisor"
- [ ] 2.2 Scenario "The agent is root", for each of the four user ids
- [ ] 2.3 Scenario "The agent can become root"
- [ ] 2.4 Scenario "One capability is left", for each of the five sets
- [ ] 2.5 Scenario "sudo in the container"
- [ ] 2.6 Scenario "Docker's socket in the container"

## 3. Documentation

- [ ] 3.1 `docs/sandbox.md` says under "Inside the act job" what is checked in the agent's container before Claude Code starts, what each check goes by,
  what happens when one fails, and what it takes to add one, with a link to the spec `agent-sandbox`
- [ ] 3.2 `docs/design.md` says, where it says that the agent is taken to be untrusted, that its container is checked before it starts
