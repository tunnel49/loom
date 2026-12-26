## ADDED Requirements

### Requirement: The act job hands back a step's issues
When the agent of a step whose result is issues has ended well, the act job SHALL upload what it handed back: the stories,
decisions and tasks to file, and what it left. It SHALL be encrypted, and there SHALL be no patch and no report beside it. When
the agent handed back nothing in that form, the job SHALL fail and upload nothing.

#### Scenario: Issues are handed on
- **WHEN** the step's agent hands back a story, a decision, a task with its change and what blocks it, and something it left
- **THEN** a job that may use the key gets all of it, word for word, from the act job's artifact, the artifact isn't plaintext, and it holds no patch and no report

#### Scenario: Nothing is settled
- **WHEN** the step's agent hands back no issue and one thing it left
- **THEN** the act job succeeds and hands that on

#### Scenario: A task without its change
- **WHEN** the agent hands back a task that names no change
- **THEN** it is refused and told why, and can hand back its issues again

#### Scenario: No issues handed back
- **WHEN** the agent stops without having handed back anything in that form
- **THEN** the act job fails and says so, and nothing is uploaded
