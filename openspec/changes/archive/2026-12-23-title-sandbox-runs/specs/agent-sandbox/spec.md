## ADDED Requirements

### Requirement: A run's title says what it works on
A sandbox run started by hand SHALL be titled by its step, repository and issue. A run of a push
SHALL keep the title GitHub gives it, the commit's.

#### Scenario: A run on an issue
- **WHEN** the step `implement` is started by hand for the repository `loom-e2e` and the issue 41
- **THEN** the run's title is `implement loom-e2e#41`

#### Scenario: A run without an issue
- **WHEN** the step `trial` is started by hand for the repository `loom` with no issue
- **THEN** the run's title is `trial loom`

#### Scenario: A run of a push
- **WHEN** a push to `main` starts a run
- **THEN** the run's title is the commit's title
