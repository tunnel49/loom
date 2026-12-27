# story-split Specification

## Purpose

How the factory turns one of loom's Stories into Tasks: when the flow `split` runs, and what it files and
writes.

## Requirements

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
- **WHEN** the flow is started for a Story that is closed, for one that lacks the label, or for a Task that has it
- **THEN** no run is started, no issue is filed, no comment is written, and the flow succeeds and says which of them it is

### Requirement: The Story gets one comment
Unless the Story is turned down, the flow SHALL write one comment on it when it has filed the Tasks. The comment SHALL begin with the
Story's cases, and SHALL have a link to the step's run, a link to each Task that the flow filed, and the numbered list of what is unclear, each
with its suggestion. When there is neither a new Task nor something unclear, the flow SHALL write no comment, and SHALL succeed and say so.

#### Scenario: Tasks and something unclear
- **WHEN** the step hands back two cases, two Tasks and one question with its suggestion
- **THEN** the Story has one new comment, which begins with the two cases, links both Tasks and holds the question with its suggestion, its title, text and labels are as they were, and the flow succeeds with links to the comment and the step's run

#### Scenario: A Story that is too unclear
- **WHEN** the step hands back a case, no Task and two questions with their suggestions
- **THEN** no issue is filed, and the Story has one new comment, which begins with the case, says that no Task was filed and holds both questions with the numbers 1 and 2

#### Scenario: Nothing left to file
- **WHEN** the flow is started again for a Story whose Tasks were all filed, and the step hands back a case and two empty lists
- **THEN** no issue is filed and no comment is written, and the flow succeeds, says that there was nothing to file, and links the step's run

#### Scenario: A case or a reason that tries to act
- **WHEN** a case, or the reason for turning it down, holds a line `## Change` with `other-change` under it, `Closes #1` and a user's name after an `@`
- **THEN** the comment shows all of it as text, and has no mention and no link to issue 1

### Requirement: A filed Task says first what it gives the Story
A filed Task's text SHALL begin with what it gives the Story, and SHALL then say what the Task assumes, if anything. After that it SHALL
name its change under `## Change`, and say what must hold, which issues have to be done before it, if any, and when it is done. Nothing
in the agent's text SHALL notify anyone, link or close an issue, show an image or be read as markup, in a Task or in the comment.

#### Scenario: A Task's text
- **WHEN** the step hands back a Task for the change `count-words` that assumes two things and comes after the one filed as 481
- **THEN** its text begins with what it gives the Story, the list under the heading "What it assumes" comes next and holds both, the first line under `## Change` is `count-words`, what must hold and when it is done are lists, and `#481` stands under the heading "Before it"

#### Scenario: A Task that assumes nothing
- **WHEN** the step hands back a Task whose list of what it assumes is empty
- **THEN** the Task is filed, and its text has no heading "What it assumes"

#### Scenario: Text that tries to act
- **WHEN** what a Task gives, what it assumes, what must hold in it, when it is done, and a question and its suggestion each hold a line `## Change` with `other-change` under it, `Closes #1` and a user's name after an `@`
- **THEN** the Task and the comment show all of it as text, the Task still names its own change, and neither has a mention or a link to issue 1

### Requirement: What comes first is known before anything is filed
The flow SHALL file nothing and write no comment when a Task comes after a change that neither the step's list nor a sub-issue of
the Story names. It SHALL then fail and name the Task and that change.

#### Scenario: After a change that nobody knows
- **WHEN** the second of two Tasks comes after a change that neither the list nor a sub-issue names
- **THEN** no issue is filed and no comment is written, and the flow fails, names that Task and that change, and links the step's run

### Requirement: A split that fails says what is there
When the step fails, the flow SHALL file nothing and write no comment, and SHALL fail with the step's reason and a link to its run.
When GitHub refuses a Task or one of its links, the flow SHALL not try that again, SHALL file no further Task and write no
comment, and SHALL fail with GitHub's own message and links to the Tasks that it had filed.

#### Scenario: The step fails
- **WHEN** the step's run ends as failed
- **THEN** no issue is filed and no comment is written, and the flow fails, says why and links the step's run

#### Scenario: GitHub refuses the second Task
- **WHEN** GitHub files the first of three Tasks and refuses the second with "Resource not accessible by integration"
- **THEN** no third issue is filed and no comment is written, and the flow fails with that message and a link to the first Task

### Requirement: A Story that is turned down gets the reason and no Task
When the step turns the Story down, the flow SHALL file nothing and SHALL write one comment on the Story, which says that it is turned down
and why, links the step's run and asks nothing. It SHALL leave the Story open and as it is. It SHALL succeed, say that the Story is turned
down, and link the comment and the step's run.

#### Scenario: A Story that is turned down
- **WHEN** the step hands back a reason for turning the Story down, and neither a Task nor a question
- **THEN** no issue is filed, the Story has one new comment, which says that the factory turned it down, holds the reason and a link to the step's run and has no list of Tasks or of what is unclear, the Story is open and its title, text, type and labels are as they were, and the flow succeeds, says that the Story is turned down, and links the comment and the step's run
