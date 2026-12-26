## ADDED Requirements

### Requirement: A proposal links the page of its design
The description of a pull request that the step `propose` opens SHALL have one link to the page of its design, written
out as an address, and SHALL say that the page comes a few minutes later. A pull request whose change has no `design.md`,
and one of any other step, SHALL have no such link.

#### Scenario: A proposal with a design
- **WHEN** the step `propose` opens a pull request for issue 7 in loom-e2e, with a change that has a `design.md`
- **THEN** its description has `https://tunnel49.github.io/starling/loom-e2e-7.html` once, under `## What`, and says that the page comes a few minutes later
- **AND** loom's check `pr-title` passes on it

#### Scenario: A proposal without a design
- **WHEN** the change has no `design.md`
- **THEN** the description has no link to `tunnel49.github.io/starling`

#### Scenario: A pull request that builds a change
- **WHEN** the step `implement` opens a pull request
- **THEN** its description has no link to `tunnel49.github.io/starling`
