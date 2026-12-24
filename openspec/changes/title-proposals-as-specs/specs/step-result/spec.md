## MODIFIED Requirements

### Requirement: A proposal's pull request leaves its Task open
The pull request of the step `propose` SHALL refer to its Task without closing it. Its title SHALL be `spec: `
and the Task's title. Its description SHALL say that merging it approves the change to be built.

#### Scenario: A Task gets a proposal
- **WHEN** the step `propose` ran on issue 7 of loom-e2e, "Count words", and its patch passed
- **THEN** loom-e2e has a pull request from `propose/7-count-words` to `main` with the title `spec: count words`, whose last line is `Refs tunnel49/loom-e2e#7`, and nothing in its title, description or commit message closes issue 7

#### Scenario: The repo's check of a proposal
- **WHEN** loom's check `pr-title` runs on a pull request that the step `propose` opened for a Task whose title has 70 characters
- **THEN** it passes, and the title starts with `spec: `, ends in `…` and has at most 60 characters
