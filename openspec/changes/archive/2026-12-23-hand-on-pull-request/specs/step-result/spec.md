## ADDED Requirements

### Requirement: The run hands on its pull request
A run that opens a pull request SHALL hand on, for a later workflow, the repository, the pull request's
number, the full ID of the commit it pushed, the step and the number of its issue, as the run's artifact
`pull-request`. The commit SHALL be the one the run made, whatever the branch holds afterwards. A run that opens no pull request SHALL hand on
none of them.

#### Scenario: A run that opens a pull request
- **WHEN** the step `implement` ran on issue 7 of loom-e2e, and the finalize job has opened pull request 8 there
- **THEN** the run's artifact `pull-request` names loom-e2e, 8, the full ID of the commit it pushed, `implement` and 7

#### Scenario: Someone else pushes right after
- **WHEN** someone pushes another commit to the step's branch before the pull request is opened
- **THEN** the artifact names the commit that the run pushed, not the newer one

#### Scenario: A run that opens none
- **WHEN** GitHub refuses the push or the pull request, or the step works on no issue
- **THEN** the run has no artifact `pull-request`
