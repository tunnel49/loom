## ADDED Requirements

### Requirement: Rust has a build workflow
Loom's settings SHALL hold a build workflow that takes the kind of code `rust` and runs its steps in the sandbox `rust`.

#### Scenario: A Task about Rust in loom's own settings
- **WHEN** a build starts with the settings on loom's `main`, for a Task whose issue has `rust` under `## Code`
- **THEN** the step `implement` is started in the sandbox `rust`
