## ADDED Requirements

### Requirement: The patch is made in a container of its own
The act job SHALL make the patch in a container other than the agent's, under gVisor, started
once the agent's has stopped. That container SHALL have no network and SHALL be able to read the
workspace but not change it. Nothing in the workspace SHALL change how the patch is made. When the
patch can't be made, the job SHALL fail and upload nothing.

#### Scenario: Files that would change how git works
- **WHEN** the agent adds an ignore file that names one of its new files, and attributes that call for a filter
- **THEN** the patch holds all of them as the agent wrote them, and no filter runs

#### Scenario: A file the agent made unreadable
- **WHEN** the agent adds a file, in a folder of its own, and takes away every permission on both
- **THEN** the patch holds that file with its content

#### Scenario: The patch can't be made
- **WHEN** the container that makes the patch fails
- **THEN** the job fails, its log holds the reason that container gave, and nothing is uploaded
