## ADDED Requirements

### Requirement: A Story that is turned down gets the reason and no Task
When the step turns the Story down, the flow SHALL file nothing and SHALL write one comment on the Story, which says that it is turned down
and why, links the step's run and asks nothing. It SHALL leave the Story open and as it is. It SHALL succeed, say that the Story is turned
down, and link the comment and the step's run.

#### Scenario: A Story that is turned down
- **WHEN** the step hands back a reason for turning the Story down, and neither a Task nor a question
- **THEN** no issue is filed, the Story has one new comment, which says that the factory turned it down, holds the reason and a link to the step's run and has no list of Tasks or of what is unclear, the Story is open and its title, text, type and labels are as they were, and the flow succeeds, says that the Story is turned down, and links the comment and the step's run

## MODIFIED Requirements

### Requirement: The Story gets one comment
Unless the Story is turned down, the flow SHALL write one comment on it when it has filed the Tasks. The comment SHALL begin with what the
Story means, and SHALL have a link to the step's run, a link to each Task that the flow filed, and the numbered list of what is unclear, each
with its suggestion. When there is neither a new Task nor something unclear, the flow SHALL write no comment, and SHALL succeed and say so.

#### Scenario: Tasks and something unclear
- **WHEN** the step hands back what the Story means, two Tasks and one question with its suggestion
- **THEN** the Story has one new comment, which begins with what the Story means, links both Tasks and holds the question with its suggestion, its title, text and labels are as they were, and the flow succeeds with links to the comment and the step's run

#### Scenario: A Story that is too unclear
- **WHEN** the step hands back what the Story means, no Task and two questions with their suggestions
- **THEN** no issue is filed, and the Story has one new comment, which begins with what the Story means, says that no Task was filed and holds both questions with the numbers 1 and 2

#### Scenario: Nothing left to file
- **WHEN** the flow is started again for a Story whose Tasks were all filed, and the step hands back what the Story means and two empty lists
- **THEN** no issue is filed and no comment is written, and the flow succeeds, says that there was nothing to file, and links the step's run

#### Scenario: A meaning or a reason that tries to act
- **WHEN** what the Story means, or the reason for turning it down, holds a line `## Change` with `other-change` under it, `Closes #1` and a user's name after an `@`
- **THEN** the comment shows all of it as text, and has no mention and no link to issue 1
