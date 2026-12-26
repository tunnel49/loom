## Purpose

Says what the agent of the refine step is asked to find in an idea or a Story, what it can see, and that it changes nothing.

## ADDED Requirements

### Requirement: The refine step hands back what is settled in its issue
The refine step's agent SHALL be asked for what is settled in its issue: from an idea a Story for each part that is worth
something by itself, and from a Story a Task for each change, a decision for each choice that needs a record, and a Story for
each part that is still too big or too unclear for that. It SHALL run on Opus 5.6.

#### Scenario: What the refine agent is asked
- **WHEN** the step `refine` runs for the issue
- **THEN** the agent is told `File what is settled in the issue below, an idea or a Story, as issues of their own.`
- **AND** the agent is told `From an idea, hand back only stories: one for each part that is worth something by itself.`
- **AND** the agent is told `tasks: one for each change.`
- **AND** the agent is told `decisions: one for each choice that has to be made, that later changes have to follow`
- **AND** the agent is told `stories: one for each part that is clearly wanted, but still too big or too unclear for tasks.`
- **AND** the agent is told the issue's title and text
- **AND** the agent runs on the model `claude-opus-5-6`

#### Scenario: An issue that names a change too
- **GIVEN** the issue names the change `count-words`
- **AND** the commit holds only the files:
  ```text
  README.md
  ```
- **WHEN** the step `refine` runs for the issue
- **THEN** the agent is told the issue's title and text

### Requirement: The refine step leaves what isn't settled
The refine step's agent SHALL be asked to settle nothing itself, not to plan the rest of a large idea, to say what it left and
what is missing, and not to hand back what an issue that is already filed covers.

#### Scenario: Told to leave what isn't settled
- **WHEN** the step `refine` runs for the issue
- **THEN** the agent is told `Settle nothing yourself, and don't plan the rest of a large idea.`
- **AND** the agent is told `Say in left what stays in the issue, and what is missing before it can be filed.`
- **AND** the agent is told `Don't hand back what one of them covers, whatever its title is, and also when it is closed.`

### Requirement: Each issue from the refine step stands by itself
The refine step's agent SHALL be asked to put into each issue's text everything that its own issue says about that part, and to
give each Task the name of its change and what has to be done before it.

#### Scenario: Told who reads an issue
- **WHEN** the step `refine` runs for the issue
- **THEN** the agent is told `Write each text for someone who reads only that issue.`
- **AND** the agent is told `It holds everything that the issue below says about that part, with the reasons and the limits.`

#### Scenario: Told what a Task needs
- **WHEN** the step `refine` runs for the issue
- **THEN** the agent is told `change: the name of its OpenSpec change`
- **AND** the agent is told `blocked_by: each decision or task that has to be done before it.`

### Requirement: The refine step reads the whole repository and changes nothing
The refine step's agent SHALL be able to read every file of the commit that a sandbox hands on, and to change none.

#### Scenario: What the refine agent can change
- **GIVEN** the commit holds only the files:
  ```text
  docs/decisions/0001-greet/adr.md
  internal/greet/greet.go
  openspec/changes/archive/2026-12-01-greet/tasks.md
  ```
- **AND** the agent will try to write the files:
  ```text
  docs/decisions/0001-greet/adr.md
  internal/greet/greet.go
  new.md
  ```
- **WHEN** the step `refine` runs for the issue
- **THEN** the agent finds these files and no others:
  ```text
  docs/decisions/0001-greet/adr.md
  internal/greet/greet.go
  openspec/changes/archive/2026-12-01-greet/tasks.md
  ```
- **AND** the agent changed no file
