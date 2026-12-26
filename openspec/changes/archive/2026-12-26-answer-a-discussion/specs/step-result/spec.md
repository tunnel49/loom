## ADDED Requirements

### Requirement: An answer is checked and shown
When a step's result is an answer, the finalize job SHALL check its form, and SHALL show the answer on the run page, or say
there that nothing needs one. It SHALL fail when the form is wrong. It SHALL get no token that can write to a repository,
push nothing, open no pull request and write no comment. No line of an answer SHALL act as a workflow command.

#### Scenario: An answer on the run page
- **WHEN** the step `discuss` hands back a reply, something it understood, a question with a suggestion and something open
- **THEN** the job passes, and the run page shows all of them

#### Scenario: Nothing to answer
- **WHEN** the step hands back an answer with all four parts empty
- **THEN** the job passes, and the run page says that nothing needs an answer

#### Scenario: An answer in the wrong form
- **WHEN** what the act job handed back isn't an answer, lacks one of the four parts, or has a question without a suggestion
- **THEN** the job fails, and the run page says what is wrong

#### Scenario: An answer that holds a workflow command
- **WHEN** a reply holds a line that is a GitHub workflow command
- **THEN** the run page shows the line, and the command doesn't act

#### Scenario: No right to write
- **WHEN** the answer of a step that works on an issue has passed the check
- **THEN** the job doesn't sign in as the App, and there is no new branch, pull request or comment

### Requirement: A run hands on its answer
A run whose result is an answer SHALL hand on, for a later workflow, the checked answer, whether anything needed one, and the
address of the newest comment that its agent was given, as the run's artifact `answer`. That address SHALL be the one that
the prepare job read, whatever the agent says.

#### Scenario: An answer that is handed on
- **WHEN** the finalize job has passed an answer with one question, or one with all four parts empty
- **THEN** the artifact `answer` holds the first word for word and says that an answer was needed, or says of the second that none was, and names the newest comment that the agent was given

#### Scenario: A comment that comes later
- **WHEN** someone with Write in loom comments on the issue after the prepare job has read the discussion
- **THEN** the artifact names the comment before that one

#### Scenario: A comment that was left out
- **WHEN** the newest comment on the issue is by someone without Write in loom, and the one before it by someone with Write
- **THEN** the artifact names the one before it

#### Scenario: No comment to name
- **WHEN** the agent was given no comment
- **THEN** the artifact holds the answer and an empty address
