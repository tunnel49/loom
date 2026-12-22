## ADDED Requirements

### Requirement: A step's definition says what its agent does
A step's definition on loom's `main` SHALL hold the instructions its agent gets. The prepare job
SHALL fail for a step whose definition holds none, and hand nothing on.

#### Scenario: A step without instructions
- **WHEN** the prepare job runs for a step whose definition holds no instructions
- **THEN** the job fails, its log names the step and says that it has no instructions, and nothing is uploaded

## MODIFIED Requirements

### Requirement: The act job runs the step in the agent's container
The act job SHALL run Claude Code, unattended, on the step's instructions in the agent's container,
started from the pinned image, on a workspace built from the commit and the definition that the
prepare job of the same run packed. The number of the agent's turns SHALL be limited. The job's log
SHALL show what the agent did. When Claude Code fails or reaches the limit, the job SHALL fail.

#### Scenario: A step that opens some files
- **WHEN** the act job runs for a step whose definition makes one file readable and another writable
- **THEN** the agent finds those two files in its workspace and no other file of the commit, and can change the writable one

#### Scenario: The agent works on its instructions
- **WHEN** the act job runs for a step whose instructions ask for a change to a writable file
- **THEN** the model gets those instructions, the change it asks for with one of Claude Code's tools is made without anyone being asked, and the job's log shows it

#### Scenario: An agent that never finishes
- **WHEN** the model keeps asking for one more thing
- **THEN** the agent is stopped at the limit, the job fails, its log says that the limit was reached, and no patch is handed back

#### Scenario: The command fails
- **WHEN** Claude Code exits with an error
- **THEN** the job fails, its log holds Claude Code's own output, and no patch is handed back
