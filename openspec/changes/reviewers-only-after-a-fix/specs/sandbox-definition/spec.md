## ADDED Requirements

### Requirement: A definition can limit a reviewer to rounds after a fix
A definition whose result is findings SHALL be able to have `after-fix`, with two whole numbers above zero: in `rounds`, the number of
rounds that the reviewer runs, and in `count-on`, the issue in loom on which they are counted. An `after-fix` that lacks one of them, or
that stands in a definition with another result, SHALL be refused.

#### Scenario: A reviewer for 50 rounds after a fix
- **WHEN** a definition whose result is findings has `after-fix` with `rounds: 50` and `count-on: 1241`
- **THEN** the definition is accepted, and the step gets the same files, model and openings as without it

#### Scenario: An `after-fix` that can't be used
- **WHEN** a definition has an `after-fix` without `rounds`, without `count-on`, or with 0 for one of them, or has a valid one while its result is a patch
- **THEN** the definition is rejected before its agent starts, with a message that names `after-fix`
