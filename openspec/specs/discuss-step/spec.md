# discuss-step Specification

## Purpose

How the factory answers what people write on an issue: what the step `discuss` is asked and told, and the answer that it
hands back.

## Requirements

### Requirement: The discuss step answers what people wrote on an issue
The discuss step's agent SHALL be asked to answer the discussion on its issue, shortly and in plain language: to reply to
what people asked, to say what it understood and what is still open, and to ask its own questions, each with an option it
suggests. It SHALL be asked for an empty answer when nothing needs one. It SHALL run on Opus 5.6.

#### Scenario: What the discuss agent is asked
- **WHEN** the step `discuss` runs for an issue with a comment by someone with Write in loom
- **THEN** its agent is given the step's instructions, and after them the issue's title and text and the comment, and the model asked is `claude-opus-5-6`

#### Scenario: Told when nothing needs an answer
- **WHEN** the step `discuss` runs for an issue
- **THEN** its agent is told to leave every part empty when nothing needs an answer, as after "thanks" or a remark between people

### Requirement: The discuss step is told the issue itself
The message of the step `discuss` SHALL hold the title and text of its issue, whatever the issue's type and whatever stands
under `## Change` in it, and never a change in their place.

#### Scenario: A Task whose change isn't written yet
- **WHEN** the step `discuss` runs for an issue that names the change `count-words`, which the commit lacks
- **THEN** its agent is told the issue's title and text, and the step runs

#### Scenario: A Task whose change is there
- **WHEN** the step `discuss` runs for an issue that names a change which the commit has
- **THEN** its agent is told the issue's title and text and not the change's files, and finds those files in its workspace

#### Scenario: An issue without a change to name
- **WHEN** the step `discuss` runs for an issue without `## Change`, or with something there that is no change's name
- **THEN** its agent is told the issue's title and text, and the step runs

### Requirement: The discuss step hands back an answer
A step whose result is an answer SHALL hand back that answer and no patch. An answer SHALL hold replies, each with what was
asked, what the agent understood, its questions, each with an option it suggests, and what is still open. Any of the four
may be empty. When all of them are, the answer says that nothing needs one.

#### Scenario: An answer
- **WHEN** the step's agent hands back a reply, something it understood, a question with a suggestion and something open
- **THEN** a job that may use the key gets all of it, word for word, from the act job's artifact, the artifact isn't plaintext, and it holds no patch and no report

#### Scenario: Only questions
- **WHEN** the step's agent hands back two questions, each with a suggestion, and leaves the rest empty
- **THEN** the act job succeeds and hands on the two questions

#### Scenario: Nothing needs an answer
- **WHEN** the step's agent hands back an answer with all four parts empty
- **THEN** the act job succeeds and hands that on

#### Scenario: A question without a suggestion
- **WHEN** the agent hands back a question without a suggestion
- **THEN** it is refused and told why, and can hand back its answer again

#### Scenario: No answer handed back
- **WHEN** the agent stops without having handed back an answer in that form
- **THEN** the act job fails and says so, and nothing is uploaded

### Requirement: The discuss step reads the whole repository and changes nothing
The discuss step's agent SHALL be able to read every file of the commit that a sandbox hands on, and to change none.

#### Scenario: What the discuss agent can change
- **WHEN** the step's agent tries to change a file of the code and one in `docs/`, and to add a file
- **THEN** it can read the two files, both are left as they were, and no file is added
