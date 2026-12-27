## MODIFIED Requirements

### Requirement: A proposal links the page of its design
The description of a pull request that the step `propose` opens SHALL begin with a link to the page of its design, written out
as an address, and SHALL say there that the page comes a few minutes later. It SHALL have that link once. A pull request whose
change has no `design.md`, and one of any other step, SHALL have no such link.

#### Scenario: A proposal with a design
- **WHEN** the step `propose` opens a pull request for issue 7 in loom-e2e, with a change that has a `design.md`
- **THEN** its description has `https://tunnel49.github.io/starling/loom-e2e-7.html` once, in its first line, which says that the page comes a few minutes later, and `## What` comes after it
- **AND** loom's check `pr-title` passes on it

#### Scenario: A proposal without a design
- **WHEN** the change has no `design.md`
- **THEN** the description has no link to `tunnel49.github.io/starling`

#### Scenario: A pull request that builds a change
- **WHEN** the step `implement` opens a pull request
- **THEN** its description has no link to `tunnel49.github.io/starling`

### Requirement: A proposal's design is recorded on request
When the step `propose` has opened a pull request whose change has a `design.md`, the finalize job SHALL ask
`tunnel49/starling` once to record it, with the repository, the issue, the pull request and its title, the commit it pushed
and the change's name. The run SHALL hand on whether it asked, and GitHub's message when that failed. A request that fails SHALL
leave the pull request and the job's result as they are.

#### Scenario: A proposal with a design
- **WHEN** the step `propose` has opened pull request 690 for issue 652 in `tunnel49/loom`, titled `docs: designs can be heard on a site`, with the change `publish-the-recording` and its `design.md`
- **THEN** GitHub gets one `repository_dispatch` for `tunnel49/starling`, of the type `record-a-design`, with `loom`, 652, 690, that title, the pushed commit's full SHA and `publish-the-recording`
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

### Requirement: The pull request of a design or a record says what and why
The title of a pull request that the step `propose` or `record` opens SHALL be `docs: ` and the title that its agent handed back,
never cut. It SHALL begin in lower case, but for a first word such as HTTP or GitHub, and end without a full stop. The What and the Why SHALL
each begin with the agent's, as one paragraph. In the Why, a paragraph SHALL follow that links the issue and says what merging does.

#### Scenario: A design's What and Why
- **WHEN** the step `propose` ran on issue 7 of loom-e2e, and its agent handed back a What, a Why and a change that has a `design.md`
- **THEN** the description begins with the link to the design's page, has under `## What` the agent's What, and under `## Why` the agent's Why and then the paragraph that links issue 7 and says that merging approves the change

#### Scenario: A record's What and Why
- **WHEN** the step `record` ran on issue 9 of loom-e2e, and its agent handed back a What and a Why
- **THEN** the description has under `## What` the agent's What, and under `## Why` the agent's Why and then the paragraph that links issue 9 and says that merging makes the decision

#### Scenario: A title written as a sentence
- **WHEN** the agent hands back the title `Words in a file are counted.`
- **THEN** the pull request's title is `docs: words in a file are counted`

#### Scenario: A text of several lines
- **WHEN** the agent's What holds a blank line, a line `## Why`, a line `---` and a last line `BREAKING CHANGE: all of it`
- **THEN** all of it is one paragraph under `## What`, no line of the description is `---`, its last paragraph is the template's footer alone, and loom's check `pr-title` passes

