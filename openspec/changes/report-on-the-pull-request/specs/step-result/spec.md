## ADDED Requirements

### Requirement: The pull request shows the agent's report
When the agent left a report, the pull request that the step opens SHALL have it in one comment, as the
agent's own words and in a code fence it can't close. A report over 16 KiB SHALL be cut there, after a
whole character, and the comment SHALL say so. The report SHALL be nowhere in the pull request's title, its
description or the commit message. A comment that can't be made SHALL NOT undo the pull request.

#### Scenario: The agent's report is on the pull request
- **WHEN** the step's agent ended with a report and its patch became a pull request
- **THEN** the pull request has one comment, which holds the report, and its title, description and commit hold none of it

#### Scenario: A summary that tries to close its fence
- **WHEN** the agent's report holds ```` ``` ````, `Closes #1` and an image link
- **THEN** it is shown as text inside the fence, links no issue and shows no image

#### Scenario: A long report
- **WHEN** the agent's report is longer than 16 KiB
- **THEN** the comment holds its beginning, cut after a whole character, and says that it was cut

#### Scenario: No report
- **WHEN** the act job handed on a patch and no report
- **THEN** the pull request is opened without a comment, and the job succeeds

#### Scenario: GitHub refuses the comment
- **WHEN** GitHub opens the pull request and refuses the comment
- **THEN** the job succeeds, and the run page links the pull request and has a warning with GitHub's own message
