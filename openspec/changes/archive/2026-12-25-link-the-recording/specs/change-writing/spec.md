## ADDED Requirements

### Requirement: The Task links the page of its design
When the design of a Task in loom has been recorded, the flow `propose` SHALL comment the page's address on the Task's
issue, once for all recordings of that Task. It SHALL leave the issue's title and text as they are. When the comment can't
be made, the flow SHALL succeed with a warning that holds GitHub's message.

#### Scenario: The first recording
- **WHEN** the design of issue 654 in loom has been recorded for pull request 700
- **THEN** the issue has a new comment with `https://tunnel49.github.io/starling/loom-654.html` and a link to pull request 700, and its text is unchanged

#### Scenario: The design is recorded again
- **WHEN** the issue has the flow's comment with that address, and its design is recorded again
- **THEN** the issue gets no second comment

#### Scenario: A person has written the address
- **WHEN** a person's comment has the address, and the flow has made none
- **THEN** the flow makes its comment

#### Scenario: The recording failed
- **WHEN** the design wasn't recorded
- **THEN** the issue gets no comment

#### Scenario: A Task in another repository
- **WHEN** the design of a Task in loom-e2e has been recorded
- **THEN** the flow asks GitHub for no comment and gives no warning about it

#### Scenario: GitHub refuses the comment
- **WHEN** GitHub answers the comment with 403 and "Resource not accessible by integration"
- **THEN** the flow succeeds with its links, and with a warning that holds that message
