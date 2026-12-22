## ADDED Requirements

### Requirement: The act job sets up gVisor on its machine
Before it opens the workspace, the act job SHALL set up on its machine what the agent's container
needs: the gVisor release that loom pins, and a group for the workspace's files that the job's
own unprivileged user can give the agent. It SHALL use no other gVisor release.

#### Scenario: A machine that is set up
- **WHEN** a hosted runner has been set up as the act job's machine is
- **THEN** the job's unprivileged user can start the agent's container there under gVisor, and the agent can change the workspace's writable files

#### Scenario: Not the pinned gVisor release
- **WHEN** the gVisor release the job downloads isn't the pinned one
- **THEN** the job fails before it opens the workspace, its log says that the checksum didn't match, and nothing from the download is unpacked or run
