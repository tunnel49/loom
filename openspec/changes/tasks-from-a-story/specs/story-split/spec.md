## Purpose

How the factory turns one of loom's Stories into Tasks: when the flow `split` runs, what it files and writes, and what keeps it
from filing something twice.

## ADDED Requirements

### Requirement: An active Story gets its Tasks
For an open Story in loom that has the label `loom:active`, the flow `split` SHALL run the step `split` once and SHALL file each Task
that it hands back: an issue in loom of the type Task, blocked by what comes before it, and a sub-issue of the Story. For any other
issue it SHALL start no step and write nothing, and SHALL succeed and say why. It SHALL never change the Story's title, text or labels.

#### Scenario: A Story that says enough
- **WHEN** the flow is started for the active Story 471 in loom, and the step hands back two Tasks, the second after the first
- **THEN** one sandbox run was started, for the step `split`, the repository `loom` and the issue 471, and there are two new issues of the type Task without a label, both sub-issues of 471, the second blocked by the first

#### Scenario: After a Task that is there already
- **WHEN** the step hands back a Task that comes after the change that an earlier sub-issue of the Story names
- **THEN** the new Task is blocked by that sub-issue

#### Scenario: Any other issue
- **WHEN** the flow is started for a Story that is closed or lacks the label, for a Task that has it, for a pull request, or for an issue in loom-e2e
- **THEN** no run is started, no issue is filed, no comment is written, and the flow succeeds and says which of them it is

### Requirement: The Story gets one comment
When the flow has filed the Tasks, it SHALL write one comment on the Story, with a link to the step's run, a link to each Task that
it filed, and the numbered list of what is unclear, each with its suggestion. When there is neither a new Task nor something
unclear, it SHALL write no comment, and SHALL succeed and say so.

#### Scenario: Tasks and something unclear
- **WHEN** the step hands back two Tasks and one question with its suggestion
- **THEN** the Story has one new comment, which links both Tasks and holds the question with its suggestion, its title, text and labels are as they were, and the flow succeeds with links to the comment and the step's run

#### Scenario: A Story that is too unclear
- **WHEN** the step hands back no Task and two questions with their suggestions
- **THEN** no issue is filed, and the Story has one new comment, which says that no Task was filed and holds both questions with the numbers 1 and 2

#### Scenario: Nothing left to file
- **WHEN** the flow is started again for a Story whose Tasks were all filed, and the step hands back two empty lists
- **THEN** no issue is filed and no comment is written, and the flow succeeds, says that there was nothing to file, and links the step's run

### Requirement: A filed Task says first what it gives the Story
A filed Task's text SHALL begin with what it gives the Story. After that it SHALL name its change under `## Change`, and say what must
hold, which issues have to be done before it, if any, and when it is done. Nothing in the agent's text SHALL notify anyone, link or
close an issue, show an image or be read as markup, in a Task or in the comment.

#### Scenario: A Task's text
- **WHEN** the step hands back a Task for the change `count-words` that comes after the one filed as 481
- **THEN** its text begins with what it gives the Story, the first line under `## Change` is `count-words`, what must hold and when it is done are lists, and `#481` stands under the heading "Before it"

#### Scenario: Text that tries to act
- **WHEN** what a Task gives, what must hold in it, when it is done, and a question and its suggestion each hold a line `## Change` with `other-change` under it, `Closes #1`, a user's name after an `@`, an image link and `<!-- loom:task story: 1 -->`
- **THEN** the Task and the comment show all of it as text, the Task still names its own change, and neither has a mention, a link to issue 1, an image or a mark from that text

### Requirement: Everything is checked before the first Task is filed
The flow SHALL file nothing and write no comment when a Task's change is named by a sub-issue of the Story, open or closed, or is
in `openspec/changes/` or its archive on loom's `main`, or when a Task comes after a change that neither the step's list nor a
sub-issue names. It SHALL then fail and name the Task and what is wrong.

#### Scenario: A change's name that is taken
- **WHEN** the second of two Tasks has a change that a closed sub-issue of the Story names, that `openspec/changes/` has, or that is in the archive there
- **THEN** no issue is filed and no comment is written, and the flow fails, says which change is taken and by what, and links the step's run

#### Scenario: After a change that nobody knows
- **WHEN** the second of two Tasks comes after a change that neither the list nor a sub-issue names
- **THEN** no issue is filed and no comment is written, and the flow fails and names that change

### Requirement: Nothing is filed twice
However often the flow or a part of it is tried again, each Task and the comment SHALL be on GitHub once. A start SHALL first
finish the Tasks of its Story that an earlier one filed without setting what blocks them or making them sub-issues, and only then
run the step. It SHALL leave alone every issue that isn't its own work: one that has a parent, or that `github-actions[bot]` didn't open.

#### Scenario: GitHub's answer is lost
- **WHEN** GitHub files a Task, sets what blocks it, makes it a sub-issue or writes the comment, and its reply to the flow is lost, for each of the four
- **THEN** each Task and the comment is there once, each Task is a sub-issue with what blocks it, and the flow succeeds

#### Scenario: A start after one that broke off
- **WHEN** a flow filed the first of two Tasks whole and the second without what blocks it and without its parent, then failed, and the flow is started again
- **THEN** the second is a sub-issue of the Story and blocked by the first before the step's run is started, no issue is filed for it again, and the new comment links it

#### Scenario: What only looks unfinished
- **WHEN** the flow is started for the Story 471, and there is an issue with the mark of a Task of 471 that a person opened, one by `github-actions[bot]` whose mark names another Story, and one by it that has another issue as its parent
- **THEN** none of the three is changed

### Requirement: A split that fails says what is there
When the step fails, the flow SHALL file nothing and write no comment, and SHALL fail with the step's reason and a link to its run.
When GitHub refuses a Task or what belongs to it, the flow SHALL file no further one, and SHALL fail with GitHub's own message and
links to the Tasks that it had filed.

#### Scenario: The step fails
- **WHEN** the step's run ends as failed, or succeeds without an artifact `tasks`
- **THEN** no issue is filed and no comment is written, and the flow fails, says why and links the step's run

#### Scenario: GitHub refuses the second Task
- **WHEN** GitHub files the first of three Tasks and refuses the second with "Resource not accessible by integration"
- **THEN** no third issue is filed and no comment is written, and the flow fails with that message and a link to the first Task
