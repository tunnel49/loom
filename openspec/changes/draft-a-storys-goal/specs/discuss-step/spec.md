## ADDED Requirements

### Requirement: On a Story the discuss step drafts the goal
For a Story, the discuss step's agent SHALL be asked to give the whole goal as what it understood: who gains what, the limits
that people have set, and how we'll see that it worked. It SHALL be asked to make what nobody has said a question with a
suggestion, and never to guess. It SHALL be told that an answer is needed until one has given the goal, and to split nothing
into Tasks and design nothing.

#### Scenario: Told to give the whole goal
- **WHEN** the step `discuss` runs for a Story with a comment by a person, an answer of the factory and a correction by that person
- **THEN** its agent gets all three, and is told to give the whole goal in every answer that isn't empty, as corrected so far, with the three things that make a goal

#### Scenario: Told to ask for what nobody has said
- **WHEN** the step `discuss` runs for a Story that doesn't say who gains what
- **THEN** its agent is told to ask for each part of the goal that nobody has said, and never to fill it in with a guess

#### Scenario: Told when a Story needs an answer
- **WHEN** the step `discuss` runs for a Story
- **THEN** its agent is told to leave all four parts empty only when an earlier answer has given the goal, and to split nothing into Tasks and design nothing

#### Scenario: What is asked on a Task
- **WHEN** the step `discuss` runs for a Task
- **THEN** its agent is told all that it was asked before this requirement, unchanged, and that what is asked about a goal holds when the issue is a Story

### Requirement: Only a person says yes to a Story's goal
For a Story, the discuss step's agent SHALL be told that a comment by `t49-wren`, the account that Claude's sessions write
with, counts as a person's when it begins with "Passed on from the owner:", but never as a yes to the goal. It SHALL be told
that what else that account wrote, and what the factory answered, is a suggestion until a person agrees.

#### Scenario: Something passed on from the owner
- **WHEN** the step `discuss` runs for a Story with a comment by `t49-wren` that begins with "Passed on from the owner:"
- **THEN** its agent gets the comment word for word and as written by `t49-wren`, and is told that such a comment counts as a person's and never as a yes to the goal

#### Scenario: What else Claude's sessions write
- **WHEN** the step `discuss` runs for a Story with a comment by `t49-wren` that begins in another way
- **THEN** its agent gets the comment word for word and as written by `t49-wren`, and is told that it is a suggestion until a person agrees, as the factory's own answers are

## MODIFIED Requirements

### Requirement: The discuss step is told the issue itself
The message of the step `discuss` SHALL hold the title and text of its issue, whatever the issue's type and whatever stands
under `## Change` in it, and never a change in their place. It SHALL name the issue's type when it has one. When GitHub
refuses to give the type, the run SHALL stop before the agent starts.

#### Scenario: A Task whose change isn't written yet
- **WHEN** the step `discuss` runs for an issue that names the change `count-words`, which the commit lacks
- **THEN** its agent is told the issue's title and text, and the step runs

#### Scenario: A Task whose change is there
- **WHEN** the step `discuss` runs for an issue that names a change which the commit has
- **THEN** its agent is told the issue's title and text and not the change's files, and finds those files in its workspace

#### Scenario: An issue without a change to name
- **WHEN** the step `discuss` runs for an issue without `## Change`, or with something there that is no change's name
- **THEN** its agent is told the issue's title and text, and the step runs

#### Scenario: The type of the issue
- **WHEN** the step `discuss` runs for a Story, or for a Task
- **THEN** its agent is told that the issue is of the type `Story`, or of the type `Task`

#### Scenario: An issue without a type
- **WHEN** the step `discuss` runs for an issue that has no type
- **THEN** its agent is told the issue's title and text and no type, and the step runs

#### Scenario: GitHub doesn't give the type
- **WHEN** GitHub gives the issue's text and refuses to give its type
- **THEN** the prepare job fails, its log holds GitHub's own message, and nothing is uploaded
