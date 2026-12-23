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

### Requirement: Scripts in the commit stay executable
A file that is executable in the step's commit SHALL be executable in the agent's workspace, whether the
agent may change it or only read it.

#### Scenario: A script in the commit
- **WHEN** the step's definition opens a script that is executable in the commit
- **THEN** the agent can run it, and can change it only if the definition makes it writable

### Requirement: Go tests run without a network
The sandbox SHALL build and test a Go module that uses only the standard library with what the
agent's image holds, from a cold start and with no network.

#### Scenario: A Go module that uses only the standard library
- **WHEN** the agent asks for the tests in a repository that is such a module
- **THEN** the module is built and its tests run, and the agent gets their results

#### Scenario: A Go module that names a newer toolchain
- **WHEN** the module's `go.mod` suggests a toolchain newer than the image's, and the image's Go is new enough for its `go` line
- **THEN** its tests run with the image's Go, and nothing is downloaded

### Requirement: The agent builds and tests Go itself
The agent SHALL be able to build, run and test a Go module that uses only the standard library in
its own container, from a cold start and with no network.

#### Scenario: The agent tests a Go module
- **WHEN** the agent runs `go test` in its workspace on such a module, one of whose tests starts a local server
- **THEN** the module is built, its tests run, and the agent gets their results

#### Scenario: The agent runs a Go program twice
- **WHEN** the agent runs the module's program with `go run`, and then again
- **THEN** the program runs both times

### Requirement: The agent can add folders where the definition opens a folder
When a step's definition makes a folder writable, the agent SHALL be able to add files and folders in it,
whatever it holds. A folder of which the definition makes only some files writable SHALL NOT become
writable through a folder above or below it.

#### Scenario: A new folder
- **WHEN** the definition makes `internal/` writable, it holds only folders, and the agent adds a folder there with a file in it
- **THEN** the patch holds the new file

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

### Requirement: A command that hangs is stopped
A command that the agent runs SHALL be stopped when it passes its time limit. The agent SHALL be told so
and go on, and the step SHALL NOT wait for the command when the agent is done.

#### Scenario: A command that hangs
- **WHEN** a command that the agent runs doesn't end within its time limit
- **THEN** it is stopped, the agent is told that it timed out and goes on, and the patch is made as soon as the agent is done, with nothing that the command would have changed later

### Requirement: A step's definition says what its agent does
A step's definition on loom's `main` SHALL hold the instructions its agent gets. The prepare job
SHALL fail for a step whose definition holds none, and hand nothing on.

#### Scenario: A step without instructions
- **WHEN** the prepare job runs for a step whose definition holds no instructions
- **THEN** the job fails, its log names the step and says that it has no instructions, and nothing is uploaded

### Requirement: A step can work on an issue
A step SHALL be able to work on an issue in a repository of loom's organization. Its agent SHALL then
get the issue's work package word for word, beside the step's instructions, and nothing else of the issue.
The work package is the newest version of the issue's artifact of type `generic` with the name
`Work package`. The prepare job's log SHALL say which version of which artifact that is. When the issue can't
be read, the run SHALL stop before the agent starts.

#### Scenario: A step on an issue in another repo
- **WHEN** a step runs for an issue in another repository than loom, which has a text, a work package by someone with the role Write in loom, and other artifacts
- **THEN** the model gets the step's instructions, and after them the work package, and neither the issue's title and text nor its other artifacts

#### Scenario: The version a run worked from
- **WHEN** a step runs for an issue whose work package has two versions
- **THEN** the model gets the newest one, and the prepare job's log says the artifact's number, the version and who wrote it

#### Scenario: A step without an issue
- **WHEN** a step runs with no issue given
- **THEN** the model gets the step's instructions and no issue

#### Scenario: An issue that can't be read
- **WHEN** GitHub refuses the issue, or has none of that number
- **THEN** the prepare job fails, its log holds GitHub's own message, and nothing is uploaded

### Requirement: Every step's agent gets loom's prompt
The act job SHALL give every step's agent the same prompt, the one on loom's `main`, in place of
Claude Code's built-in system prompt. The agent SHALL get no instructions of Claude Code's about git
or pull requests.

#### Scenario: Loom's prompt
- **WHEN** the act job runs for a step
- **THEN** the model gets loom's prompt beside the step's instructions, and neither Claude Code's built-in system prompt nor its git instructions

### Requirement: A run's title says what it works on
A sandbox run started by hand SHALL be titled by its step, repository and issue. A run of a push
SHALL keep the title GitHub gives it, the commit's.

#### Scenario: A run on an issue
- **WHEN** the step `implement` is started by hand for the repository `loom-e2e` and the issue 41
- **THEN** the run's title is `implement loom-e2e#41`

#### Scenario: A run without an issue
- **WHEN** the step `trial` is started by hand for the repository `loom` with no issue
- **THEN** the run's title is `trial loom`

#### Scenario: A run of a push
- **WHEN** a push to `main` starts a run
- **THEN** the run's title is the commit's title

### Requirement: The agent is told about the repository by its FACTORY.md alone
When a step's definition opens the repository's `FACTORY.md`, its agent SHALL get that file's text beside
the step's instructions. A repository without one SHALL NOT stop the step. No `CLAUDE.md` in the
repository SHALL be given to the agent, whatever the step's definition opens.

#### Scenario: A repository with a FACTORY.md
- **WHEN** a step whose definition opens `FACTORY.md` runs for an issue in a repository that has one
- **THEN** the model gets the step's instructions, after them the text of `FACTORY.md`, and last the work package

#### Scenario: A repository without a FACTORY.md
- **WHEN** a step whose definition opens `FACTORY.md` runs for an issue in a repository that has none
- **THEN** the model gets the step's instructions and the work package alone, and the job's log says that the repository has no `FACTORY.md`

#### Scenario: A step that doesn't open FACTORY.md
- **WHEN** a step whose definition doesn't open `FACTORY.md` runs for a repository that has one
- **THEN** the model doesn't get its text

#### Scenario: A repository with CLAUDE.md files
- **WHEN** a step's definition opens a `CLAUDE.md` at the root of the repository and another in a folder, and the agent reads a file in that folder
- **THEN** the model gets the text of neither

### Requirement: Only a work package from someone with Write in loom reaches the agent
A step SHALL work on an issue only when the one who wrote the newest version of its work package, by
making it, changing its text or renaming it, has at least the role Write in loom. Otherwise the run SHALL
stop before the agent starts.

#### Scenario: A package from someone with Write
- **WHEN** a step runs for an issue whose work package was made by someone with the role Write, Maintain or Admin in loom, and is unchanged since
- **THEN** the step works on it

#### Scenario: A package someone else wrote
- **WHEN** a step runs for an issue whose work package was made by someone with a lower role in loom, or none, and is unchanged since
- **THEN** the prepare job fails, its log names who wrote it and says that they lack Write in loom, and nothing is uploaded

#### Scenario: Someone with Write revises someone else's package
- **WHEN** someone with Write in loom has written the newest version of a work package that someone else made
- **THEN** the step works on it

#### Scenario: Someone else revises the package
- **WHEN** someone without Write in loom has written the newest version of a work package that someone with Write made
- **THEN** the prepare job fails, its log names who wrote that version, and nothing is uploaded

#### Scenario: A role that can't be read
- **WHEN** GitHub refuses to say which role the package's writer has
- **THEN** the prepare job fails, its log holds GitHub's own message, and nothing is uploaded

### Requirement: A work package has a fixed structure
A step SHALL work on an issue only when it has exactly one work package, and the package's headings of the
first two levels are `# Work package`, `## Goal`, `## Scenarios` or `## Done when`, `## Tasks` and `## Limits`, in
that order and no others. Only `## Limits` MAY have nothing under it, and `## Tasks` SHALL hold a list of
items to do, `- [ ]`, with none ticked. Otherwise the run SHALL stop before the agent
starts. A line in a code block is no heading.

#### Scenario: An issue without one work package
- **WHEN** a step runs for an issue that has no work package, or several
- **THEN** the prepare job fails, its log says how many the issue has, and nothing is uploaded

#### Scenario: A package with other headings
- **WHEN** a step runs for an issue whose work package lacks one of the headings, has another one, or has them in another order
- **THEN** the prepare job fails, its log says which headings a package has and which this one has, and nothing is uploaded

#### Scenario: A section with nothing in it
- **WHEN** a step runs for an issue whose work package has nothing under its goal, its scenarios or its `## Done when`
- **THEN** the prepare job fails, its log names that heading, and nothing is uploaded

#### Scenario: A task list that can't be worked on
- **WHEN** a step runs for an issue whose work package has no open item under `## Tasks`, or an item that is ticked
- **THEN** the prepare job fails, its log says which it is, and nothing is uploaded

#### Scenario: A package with outcomes instead of scenarios
- **WHEN** a step runs for an issue whose work package has `## Done when` in place of `## Scenarios`
- **THEN** the step works on it

#### Scenario: A package without limits
- **WHEN** a step runs for an issue whose work package has nothing under `## Limits`
- **THEN** the step works on it

#### Scenario: A code block with headings
- **WHEN** a code block in the work package holds a line that looks like a heading
- **THEN** the step works on it, and the model gets the whole code block
