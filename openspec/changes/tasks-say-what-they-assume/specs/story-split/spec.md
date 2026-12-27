## MODIFIED Requirements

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
