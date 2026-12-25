## ADDED Requirements

### Requirement: A proposal's design is recorded on request
When the step `propose` has opened a pull request whose change has a `design.md`, the finalize job SHALL ask
`tunnel49/starling` once to record it, with the repository, the issue, the pull request, the commit it pushed and the
change's name. The run SHALL hand on whether it asked, and GitHub's message when that failed. A request that fails SHALL
leave the pull request and the job's result as they are.

#### Scenario: A proposal with a design
- **WHEN** the step `propose` has opened pull request 690 for issue 652 in `tunnel49/loom`, with the change `publish-the-recording` and its `design.md`
- **THEN** GitHub gets one `repository_dispatch` for `tunnel49/starling`, of the type `record-a-design`, with `loom`, 652, 690, the pushed commit's full SHA and `publish-the-recording`
- **AND** the run's artifact `pull-request` says that a recording was asked for

#### Scenario: A proposal without a design
- **WHEN** the change of the pull request has no `design.md`
- **THEN** GitHub gets no request, the job succeeds without a warning, and the artifact says nothing about a recording

#### Scenario: GitHub refuses the request
- **WHEN** GitHub answers the request with 404 and "Not Found"
- **THEN** the job shows a warning with that message, the artifact holds it, and the pull request stays open

#### Scenario: Another step
- **WHEN** the step `implement` has opened a pull request
- **THEN** no recording is asked for
