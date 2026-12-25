## ADDED Requirements

### Requirement: The flow follows the recording
When the step's run says that a recording was asked for, the flow `propose` SHALL wait for the run of `tunnel49/starling`
that makes it, for at most 30 minutes, and link the page on its own run page. When there is no page in the end, the flow
SHALL succeed all the same, with a warning that says why and links the recording's run if there is one. When no recording
was asked for, the flow SHALL end without waiting and without a warning.

#### Scenario: The design is recorded
- **WHEN** the step opened pull request 8 for issue 7 in loom-e2e and asked for a recording, and the run `loom-e2e#7` in `tunnel49/starling` succeeds
- **THEN** the flow succeeds with links to pull request 8, the step's run and `https://tunnel49.github.io/starling/loom-e2e-7.html`

#### Scenario: The recording fails
- **WHEN** that run ends as failed
- **THEN** the flow succeeds with the link to pull request 8 and a warning that the design wasn't recorded, with a link to that run

#### Scenario: The request was refused
- **WHEN** the step's run says that GitHub refused the request with "Not Found"
- **THEN** the flow succeeds at once, with a warning that holds that message

#### Scenario: No run shows up
- **WHEN** a recording was asked for, and after 30 minutes there is no run for it, or it hasn't ended
- **THEN** the flow succeeds with a warning that says so

#### Scenario: An earlier recording of the same Task
- **WHEN** `tunnel49/starling` has an older run `loom-e2e#7`, from before this step's run
- **THEN** the flow doesn't take it for this recording

#### Scenario: Nothing to record
- **WHEN** the step's run says nothing about a recording
- **THEN** the flow succeeds as soon as it has the pull request, without a warning and without a request to `tunnel49/starling`

#### Scenario: The flow is cancelled while it waits
- **WHEN** the flow is cancelled while the design is recorded
- **THEN** the flow ends as cancelled, and the recording goes on
