## MODIFIED Requirements

### Requirement: The containers' output is only text in the job's log
What the agent's container, the patch's and the model proxy print SHALL be in the act job's log
unchanged, and no line of it SHALL act as a GitHub workflow command. The job's own messages after it
SHALL still act as the commands they are.

#### Scenario: The agent prints a workflow command
- **WHEN** the agent's container prints lines that are GitHub workflow commands, one that sets an error and one that stops the reading of commands among them
- **THEN** the lines are in the job's log as printed, and none of them acts

#### Scenario: The agent makes a folder named like a workflow command
- **WHEN** the container that makes the patch prints the name of a folder the agent made, and a line of that name is a workflow command
- **THEN** the name is in the job's log, and it doesn't act

#### Scenario: The job fails after the agent's output
- **WHEN** the agent's container prints an unfinished line and exits with an error
- **THEN** the job's own message that the command failed is an error on the run page

#### Scenario: The model proxy logs a workflow command
- **WHEN** the model proxy's log holds a workflow command, such as in the path of a request the agent sent
- **THEN** it is in the job's log, and it doesn't act
