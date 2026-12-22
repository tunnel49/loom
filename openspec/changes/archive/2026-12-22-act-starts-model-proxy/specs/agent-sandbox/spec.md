## MODIFIED Requirements

### Requirement: The act job runs the step in the agent's container
The act job SHALL run the step's command in the agent's container, started from the pinned image,
on a workspace built from the commit and the definition that the prepare job of the same run
packed. Until a step runs an agent, the command is a fixed one of loom's, which changes the files
it may write and asks the model one fixed question. When the command fails, the job SHALL fail.

#### Scenario: A step that opens some files
- **WHEN** the act job runs for a step whose definition makes one file readable and another writable
- **THEN** the command finds those two files in its workspace and no other file of the commit, and changes the writable one

#### Scenario: The command fails
- **WHEN** the command exits with an error
- **THEN** the job fails, its log holds the command's own output, and no patch is handed back
