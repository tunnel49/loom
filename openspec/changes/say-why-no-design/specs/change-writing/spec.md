## ADDED Requirements

### Requirement: The issue says why there is no design
When the step doesn't succeed for an issue in loom, the flow `propose` SHALL comment there why no design was written: the
agent's reason, as the agent's words, or, when it has none, that the step failed. It SHALL link the step's run, or the run of
the flow's own job when it knows none of the step. The flow SHALL still fail, and its run page SHALL say what it says without
the comment. A flow that wrote a design or is cancelled SHALL write no such comment.

#### Scenario: The agent says why
- **WHEN** the flow `propose` runs for issue 522 in loom, and its step's run fails and hands on the reason "The Task takes two changes."
- **THEN** the issue has one new comment, with that reason as the agent's and a link to the step's run, and the flow fails and says that no change was written, links that run and names its job `act`, as it does without the comment

#### Scenario: The step breaks down
- **WHEN** the step's run fails in its job `act`, fails because its patch is rejected, or is stopped after 2 hours, and hands on no reason
- **THEN** the issue has one new comment, which says that the step failed and that there is no reason from the agent, and links the step's run

#### Scenario: The step can't be started
- **WHEN** GitHub refuses to start the step's run
- **THEN** the issue has one new comment, which says that the step failed and links the run of the flow's job

#### Scenario: The reason can't be read
- **WHEN** the step's run fails, and GitHub keeps refusing to give what it handed on
- **THEN** the issue has the comment that says that there is no reason from the agent, with a link to the step's run, and the flow fails as it does without the comment

#### Scenario: A long reason
- **WHEN** the reason is longer than a comment on GitHub can be, which is 65,536 characters
- **THEN** the issue has one new comment with the beginning of the reason, which says that the rest is in the log of the job `act` and links the step's run

#### Scenario: A design is written
- **WHEN** the step opens pull request 700 for issue 522 in loom and asks for no recording
- **THEN** the flow succeeds, and the issue has no new comment

#### Scenario: Cancelled while the step runs
- **WHEN** the flow is cancelled while its step runs for issue 522 in loom
- **THEN** the issue has no new comment, and the flow ends as cancelled

#### Scenario: An issue in another repository
- **WHEN** the step's run fails for issue 7 in loom-e2e
- **THEN** the flow asks GitHub for no comment, and fails as it does today, without a warning about it

#### Scenario: GitHub refuses the comment about the design
- **WHEN** the step's run fails, and GitHub refuses the comment with "Resource not accessible by integration"
- **THEN** the flow fails, and its run page says what it says without the comment and also has that message

### Requirement: The comment mentions who asked and nobody else
The comment SHALL mention the person who asked for the design: the one who started the run of the flow's job or, when a
workflow started it, the one that the workflow names. When neither is a person's login, it SHALL mention nobody. Nothing in
the agent's text SHALL notify anyone, link or close an issue, show an image or be read as markup, as in an answer to a
discussion.

#### Scenario: Started by hand
- **WHEN** `mona` starts the flow's job by hand, or runs one again that a workflow started for `alice`, and the step fails
- **THEN** the comment mentions `mona` and nobody else

#### Scenario: Started for someone
- **WHEN** `github-actions[bot]` starts the flow's job and names `alice` as who asked, and the step fails
- **THEN** the comment mentions `alice` and nobody else

#### Scenario: Nobody to mention
- **WHEN** `github-actions[bot]` starts the flow's job, and who asked is empty, `tunnel49-loom-merge[bot]`, `alice @bob` or `tunnel49/admins`, and the step fails
- **THEN** the issue has the comment, and it mentions nobody

#### Scenario: A reason that tries to act
- **WHEN** the agent's reason holds `@mallory`, `Closes #1`, `tunnel49/loom#1`, `GH-1`, the address of an issue, an image link, `<!-- loom:answer`, and a line that begins with `- `
- **THEN** the comment shows all of it as text, and has no mention but that of who asked, no link but that to the run, no image, no list, and no mark but its own

### Requirement: One comment for one try
The issue SHALL have one such comment for each run of the flow that ends without a design, also when GitHub's reply is lost or
another job goes on with the flow. It SHALL mention who asked for that flow, whichever job writes it.

#### Scenario: GitHub's reply is lost
- **WHEN** GitHub writes the comment, and its reply to the flow is lost
- **THEN** the issue has the comment once, and the flow fails as it does without the comment

#### Scenario: Another job goes on with the flow
- **WHEN** `mona` starts the flow, its job is lost right after GitHub wrote the comment and before the flow knows it, and a job that `alice` starts for the same issue goes on with the flow
- **THEN** the issue has the comment once, it mentions `mona`, and no second run of the step is started

#### Scenario: A second try
- **WHEN** a flow has ended without a design, and the flow is started again for that issue and ends with the same reason
- **THEN** the issue has two comments, each with a link to its own run of the step
