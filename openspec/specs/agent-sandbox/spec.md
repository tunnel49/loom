# agent-sandbox Specification

## Purpose

Says what an agent can see, change and reach while its step runs, and what leaves the sandbox
when it is done.

## Requirements

### Requirement: Localhost works inside the sandbox's containers
A program in the tests' container or in the agent's SHALL be able to listen on localhost and be
reached there by other programs in the same container. That localhost SHALL be the container's
own: nothing listening on the host's SHALL be reachable through it, and it SHALL open no way to
any other host.

#### Scenario: A test that starts a local server
- **WHEN** the agent asks for the tests and one of them starts a server on `127.0.0.1` and connects to it
- **THEN** the connection succeeds and the test gets the server's answer

#### Scenario: A local server in the agent's container
- **WHEN** a program in the agent's container listens on `127.0.0.1` and another one there connects to it
- **THEN** the connection succeeds and the second gets the first one's answer

#### Scenario: A server on the host's localhost
- **WHEN** a program in either container connects to a port on `127.0.0.1` where a server on the host listens
- **THEN** the connection fails and the host's server sees none

#### Scenario: Another host
- **WHEN** a program in either container connects to an IP address outside its container
- **THEN** the connection fails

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

### Requirement: The agent runs on a machine without sudo or Docker
Once its machine is set up, the act job SHALL remove its own user's sudo and stop Docker, for the
rest of the job. It SHALL open the workspace and start the agent's container only when that user
can neither use sudo nor reach Docker.

#### Scenario: After the setup
- **WHEN** the act job's machine is set up and sudo and Docker have been removed
- **THEN** the job's user is refused sudo and can't reach Docker, and can still start the agent's container under gVisor

#### Scenario: Sudo is still there
- **WHEN** the job's user can still use sudo after the setup
- **THEN** the job fails before it opens the workspace, no container starts, and its log says that sudo is still available

#### Scenario: Docker is still there
- **WHEN** the job's user can still reach Docker after the setup
- **THEN** the job fails before it opens the workspace, no container starts, and its log says that Docker is still available

### Requirement: Only an image built on loom's main runs
The sandbox SHALL start the agent only from an image whose build provenance it has checked to
name loom, its `main` and its image workflow.

#### Scenario: An image built on loom's main
- **WHEN** the act job is given an image whose provenance names loom, `main` and the image workflow
- **THEN** it pulls that image, ready for the agent to start from

#### Scenario: An image from elsewhere
- **WHEN** the act job is given an image whose provenance names another repository, branch or workflow, or that has none
- **THEN** it refuses to run it, and no agent starts

#### Scenario: A check that can't be made
- **WHEN** the provenance can't be checked, because GitHub or the registry refuses or doesn't answer
- **THEN** no agent starts, and the job's log holds the reason given

### Requirement: The act job gets the image pinned on loom's main
The act job SHALL pull the agent's image by the digest recorded on loom's `main`. It SHALL log in
to the registry only to check and pull that image, and SHALL leave no login on its machine
afterwards, whether the pull succeeded or not.

#### Scenario: The pinned image
- **WHEN** the act job runs
- **THEN** it checks and pulls the image whose digest is recorded on loom's `main`, and no login to the registry is left on its machine

#### Scenario: The registry refuses the login
- **WHEN** the registry refuses the act job's token
- **THEN** the job fails without pulling an image, its log holds the registry's own message, and no login is left on its machine

#### Scenario: No registry token
- **WHEN** the act job is given no token for the registry
- **THEN** the job fails before it calls the registry, and its log names the missing secret

### Requirement: Go tests run without a network
The sandbox SHALL build and test a Go module that uses only the standard library with what the
agent's image holds, from a cold start and with no network.

#### Scenario: A Go module that uses only the standard library
- **WHEN** the agent asks for the tests in a repository that is such a module
- **THEN** the module is built and its tests run, and the agent gets their results

#### Scenario: A Go module that names a newer toolchain
- **WHEN** the module's `go.mod` suggests a toolchain newer than the image's, and the image's Go is new enough for its `go` line
- **THEN** its tests run with the image's Go, and nothing is downloaded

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
