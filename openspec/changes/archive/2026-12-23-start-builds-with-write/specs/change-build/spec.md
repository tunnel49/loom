## RENAMED Requirements

- FROM: `### Requirement: An operator starts a build with a form`
- TO: `### Requirement: A form starts a build`

## MODIFIED Requirements

### Requirement: A form starts a build
Loom SHALL have a form that starts a build of an issue in a repository. Anyone with the role Write,
Maintain or Admin in loom SHALL be able to start one, and nobody else. Its run SHALL be titled by the
repository and issue, SHALL last until the build has ended, and SHALL end as the build did, with the
build's result on the run page.

#### Scenario: A build that succeeds
- **WHEN** a build of issue 41 in loom-e2e is started and it succeeds
- **THEN** the run `loom-e2e#41` passes, and its page links the step's run

#### Scenario: A build that fails
- **WHEN** a build fails
- **THEN** its run fails, and its page says why

#### Scenario: Someone with Write starts a build
- **WHEN** someone with the role Write in loom, and no higher one, starts a build
- **THEN** the build is started

#### Scenario: Someone else tries
- **WHEN** someone without the role Write in loom starts a build
- **THEN** GitHub refuses, and there is no run

#### Scenario: Temporal can't be reached
- **WHEN** Temporal can't be reached or refuses the sign-in
- **THEN** the run fails, and its page holds Temporal's own message
