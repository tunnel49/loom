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
The act job SHALL pull the image that its step's definition names by the digest recorded on loom's `main`. It SHALL log in
to the registry only to check and pull that image, and SHALL leave no login on its machine
afterwards, whether the pull succeeded or not.

#### Scenario: The pinned image
- **WHEN** the act job runs
- **THEN** it checks and pulls the image whose digest is recorded on loom's `main` for its step's definition, and no login to the registry is left on its machine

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
The sandbox SHALL build and test a Go module with what the agent's image and the workspace hold, from a cold
start and with no network.

#### Scenario: A Go module that uses only the standard library
- **WHEN** the agent asks for the tests in a repository that is such a module
- **THEN** the module is built and its tests run, and the agent gets their results

#### Scenario: A Go module that names a newer toolchain
- **WHEN** the module's `go.mod` suggests a toolchain newer than the image's, and the image's Go is new enough for its `go` line
- **THEN** its tests run with the image's Go, and nothing is downloaded

### Requirement: The agent builds and tests Go itself
In the image for Go, the agent SHALL be able to build, run and test a Go module in its own container, from a cold start
and with no network, also one that needs other modules or whose tests run git.

#### Scenario: The agent tests a Go module
- **WHEN** the agent runs `go test` in its workspace on a module that uses only the standard library, one of whose tests starts a local server
- **THEN** the module is built, its tests run, and the agent gets their results

#### Scenario: The agent runs a Go program twice
- **WHEN** the agent runs the module's program with `go run`, and then again
- **THEN** the program runs both times

#### Scenario: A Go module that needs another module
- **WHEN** the agent runs `go test` on a module that uses another one, which the prepare job handed on
- **THEN** both are built, the tests run, and the agent gets their results

#### Scenario: A test that runs git
- **WHEN** the agent runs a test that makes a git repository in a temporary folder and commits to it
- **THEN** the test passes

#### Scenario: git at the workspace's root
- **WHEN** the agent runs `git init` at the root of its workspace, which the step's definition doesn't make writable
- **THEN** it is refused, and the patch is made as if it hadn't tried

### Requirement: The agent can add folders where the definition opens a folder
When a step's definition makes a folder writable, the agent SHALL be able to add files and folders in it,
whatever it holds. A folder of which the definition makes only some files writable SHALL NOT become
writable through a folder above or below it, nor through a file that the definition opens by its name.

#### Scenario: A new folder
- **WHEN** the definition makes `internal/` writable, it holds only folders, and the agent adds a folder there with a file in it
- **THEN** the patch holds the new file

#### Scenario: A file opened by its name
- **WHEN** the definition makes `/README.md` writable, and the agent changes it and tries to add a file beside it
- **THEN** the patch holds the change to `README.md`, and adding the file is refused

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
get the issue's repository, number, title and text beside the step's instructions. When the issue
can't be read, the run SHALL stop before the agent starts. For a step that needs a signed copy of its Task, the title and
text SHALL come from that copy and not from the issue (spec signed-builds).

#### Scenario: A step on an issue in another repo
- **WHEN** a step runs for an issue in another repository than loom, last written by someone with the role Write in loom
- **THEN** the model gets the step's instructions, and after them the issue's repository, number, title and text

#### Scenario: A step without an issue
- **WHEN** a step runs with no issue given
- **THEN** the model gets the step's instructions and no issue

#### Scenario: An issue that can't be read
- **WHEN** GitHub refuses the issue, or has none of that number
- **THEN** the prepare job fails, its log holds GitHub's own message, and nothing is uploaded

### Requirement: Only an issue from someone with Write in loom reaches the agent
A step that needs no signed copy of its Task (spec signed-builds) SHALL work on an issue only when the last one to write it,
by opening it, changing its text or renaming it, has at least the role Write in loom. The only exception SHALL be an issue of
loom's that `github-actions[bot]`, the name of a workflow's own token, opened and that nobody has changed or renamed
since: there, every workflow is loom's. Otherwise the run SHALL stop before the agent starts.

#### Scenario: An issue from someone with Write
- **WHEN** a step runs for an issue opened by someone with the role Write, Maintain or Admin in loom, and unchanged since
- **THEN** the step works on it

#### Scenario: An issue someone else wrote
- **WHEN** a step runs for an issue opened by someone with a lower role in loom, or none, and unchanged since
- **THEN** the prepare job fails, its log names who wrote the issue and says that they lack Write in loom, and nothing is uploaded

#### Scenario: Someone with Write edits someone else's issue
- **WHEN** someone with Write in loom has changed the text of an issue someone else opened, or renamed it, and nobody has written it since
- **THEN** the step works on it

#### Scenario: Someone else changes the issue
- **WHEN** someone without Write in loom has changed the text of an issue, or renamed it, since someone with Write last wrote it
- **THEN** the prepare job fails, its log names who wrote it last, and nothing is uploaded

#### Scenario: A role that can't be read
- **WHEN** GitHub refuses to say which role the issue's writer has
- **THEN** the prepare job fails, its log holds GitHub's own message, and nothing is uploaded

#### Scenario: An issue that the factory filed
- **WHEN** a step runs for an issue in loom that `github-actions[bot]` opened, and nobody has changed its text or renamed it since
- **THEN** the step works on it

#### Scenario: A stranger's text that a job changed afterwards
- **WHEN** someone without Write in loom has written the text of an issue in loom, and `github-actions[bot]` has then changed the text or renamed the issue
- **THEN** the prepare job fails, its log names who wrote it last, and nothing is uploaded

#### Scenario: A workflow's issue in another repository
- **WHEN** a step runs for an issue in another repository than loom that `github-actions[bot]` opened, and nobody has changed since
- **THEN** the prepare job fails, its log names who wrote it last, and nothing is uploaded

### Requirement: Every step's agent gets loom's prompt
The act job SHALL give a step's agent the prompt on loom's `main` for the kind of result the step hands back, a patch,
findings, an answer or Tasks, in place of Claude Code's built-in system prompt. The agent SHALL get no instructions of Claude
Code's about git or pull requests.

#### Scenario: Loom's prompt
- **WHEN** the act job runs for a step
- **THEN** the model gets loom's prompt beside the step's instructions, and neither Claude Code's built-in system prompt nor its git instructions

#### Scenario: The prompt of a step that hands back findings
- **WHEN** the act job runs for a step whose result is findings
- **THEN** the model gets loom's prompt for findings, and not the one for patches

#### Scenario: The prompt of a step that hands back an answer
- **WHEN** the act job runs for a step whose result is an answer
- **THEN** the model gets loom's prompt for answers, and neither the one for patches nor the one for findings

#### Scenario: The prompt of a step that hands back Tasks
- **WHEN** the act job runs for a step whose result is Tasks
- **THEN** the model gets loom's prompt for Tasks, and none of the other three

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
- **THEN** the model gets the step's instructions, after them the text of `FACTORY.md`, and last the issue

#### Scenario: A repository without a FACTORY.md
- **WHEN** a step whose definition opens `FACTORY.md` runs for an issue in a repository that has none
- **THEN** the model gets the step's instructions and the issue alone, and the job's log says that the repository has no `FACTORY.md`

#### Scenario: A step that doesn't open FACTORY.md
- **WHEN** a step whose definition doesn't open `FACTORY.md` runs for a repository that has one
- **THEN** the model doesn't get its text

#### Scenario: A repository with CLAUDE.md files
- **WHEN** a step's definition opens a `CLAUDE.md` at the root of the repository and another in a folder, and the agent reads a file in that folder
- **THEN** the model gets the text of neither

### Requirement: An issue can name the change to build
The first line under a heading `## Change` in an issue's text SHALL name an OpenSpec change, unless the step needs a signed
copy (spec signed-builds). Every step's agent but those of `propose` and `discuss` SHALL then get its proposal, specs and task
list from the step's commit, word for word and each with its path, in place of the issue unless the step is given the
discussion. When the commit lacks any, the run SHALL stop before the agent starts. Without the heading, they get the issue.

#### Scenario: An issue that names a change
- **WHEN** a step that isn't given the discussion runs for an issue that names a change, and the commit holds that change and others
- **THEN** the model gets the step's instructions, and after them the change's proposal, specs and task list, and neither its design, another change nor the issue's title, text and comments

#### Scenario: A change that isn't in the commit
- **WHEN** a step other than `propose` and `discuss` runs for an issue whose `## Change` names a change that the commit lacks or holds only in part, or none, or the step `implement` runs for one that is archived
- **THEN** the prepare job fails, its log says what the issue names and what is missing, and nothing is uploaded

### Requirement: The log shows what the agent is told
The act job's log SHALL show the whole message the agent starts from: the step's instructions, the
repository's `FACTORY.md` if it gets it, and the change or issue. No line of it SHALL act as a workflow command.

#### Scenario: What the agent is told is in the log
- **WHEN** a step runs for an issue whose text holds a workflow command, in a repository with a `FACTORY.md` that the step opens
- **THEN** the act job's log holds the instructions, the text of `FACTORY.md` and the issue as the agent gets them, and the command doesn't act

### Requirement: The run page says how the agent's run went
When the agent has stopped, the act job SHALL say on the run page how many turns it took, for how long it
ran, how many tokens it used and what they cost at list price, as Claude Code gives them. Tokens read from the
cache SHALL be told apart from the other input. When Claude Code fails, the job's error on the run page SHALL
hold its reason beside its exit status. No line of what comes from Claude Code SHALL act as a workflow command.

#### Scenario: An agent that finished
- **WHEN** Claude Code ends with success and gives 15 turns, 245 seconds, 21,813 input tokens and 206,039 read from the cache, 12,981 output tokens and $0.24
- **THEN** the run page has one notice, which holds all of these figures and nothing of the agent's report

#### Scenario: An agent that failed
- **WHEN** Claude Code reaches its limit of turns, or Anthropic refuses its request, and it exits with status 1
- **THEN** the job fails, its error on the run page holds the exit status and Claude Code's own reason, and the run page has the figures too

#### Scenario: A reason of several lines
- **WHEN** Claude Code's reason has several lines, one of which is a workflow command
- **THEN** the run page shows all of them in the one error, and the command doesn't act

#### Scenario: No figures
- **WHEN** Claude Code stops without giving its figures
- **THEN** the job succeeds or fails as it would have with them, and its log says that there are none

### Requirement: The propose step is told its Task, not the change
The message of the step `propose` SHALL hold the title and text of its issue, whether or not the commit already has the
change that the issue names. The run SHALL stop before the agent starts when the issue names no change.

#### Scenario: A Task whose change isn't there yet
- **WHEN** the step `propose` runs for an issue that names the change `count-words`, which the commit lacks
- **THEN** its agent is told the issue's title and text, with the name of the change

#### Scenario: A Task whose change is there
- **WHEN** the step `propose` runs for an issue that names a change which the commit has
- **THEN** its agent is told the issue's title and text, and not the change's files

#### Scenario: An issue that names no change
- **WHEN** the step `propose` is started for an issue without `## Change`, or with something there that is no change's name
- **THEN** the prepare job fails and says so, and nothing is uploaded

### Requirement: The agent can delete and rename files where the definition opens a folder
In a folder that a step's definition makes writable as a whole, the agent SHALL be able to delete and rename the
commit's files and folders, and to move them to another such folder. In a folder of which the definition makes only
some files writable, it SHALL NOT be able to delete or rename any of the commit's files.

#### Scenario: Files deleted, renamed and moved
- **WHEN** the definition makes `cmd/` and `internal/` writable, and the agent deletes a file in `internal/`, renames another one there and moves a folder from `internal/` to `cmd/`
- **THEN** the patch deletes all of them at their old paths, adds the renamed and the moved files at their new ones with the same content, and holds no other change

#### Scenario: A folder opened in part
- **WHEN** the definition makes `/docs/*.md` writable and `/docs/list.txt` readable, and the agent tries to delete a page in `docs/`, and to rename `docs/list.txt`
- **THEN** both are refused, and the patch holds neither

### Requirement: The agent's home folder has room for a large build
The agent's home folder, where Go keeps its build cache, SHALL hold 2 GB.

#### Scenario: A large build cache
- **WHEN** a command in the agent's container writes 1,500 MB to files in the agent's home folder
- **THEN** the command succeeds, and the files hold all of it

### Requirement: The agent finds its change's specs
When a step's agent is told the OpenSpec change that its issue names, its workspace SHALL also hold that change's
specs, at their paths and as they stand in the commit the step works on. The agent SHALL be able to read them and not
to change them. What else the workspace holds SHALL depend on the step's definition alone.

#### Scenario: The specs of the change to build
- **WHEN** a step whose definition opens nothing under `openspec/changes/` runs for an issue that names a change with two specs, and the commit also holds another change and an archived one
- **THEN** its agent finds the two specs at their paths, word for word, and no other file under `openspec/changes/`

#### Scenario: The agent changes its change's specs
- **WHEN** the agent tries to change one of the specs of its change and to add a file beside it
- **THEN** both are refused, and the patch holds neither

#### Scenario: No change to find
- **WHEN** a step whose definition opens nothing under `openspec/changes/` runs for an issue that names no change, and the commit holds one
- **THEN** its agent finds no file under `openspec/changes/`

### Requirement: The run page says how much of Claude's limits is used
When the agent has stopped, the act job SHALL say on the run page how much of the subscription's 5-hour limit and of its
weekly limit is used, in whole percents, and when each resets, in UTC, as Claude Code last gave them in that run. It SHALL
say so whether or not the agent failed. Whether Claude Code gives them SHALL NOT change how the job ends.

#### Scenario: Both limits
- **WHEN** Claude Code gives 29% of the 5-hour limit, which resets at 1798060800, and 71% of the weekly limit, which resets at 1798264800
- **THEN** the run page has one notice about the limits, which holds 29% with 2026-12-23 21:20 UTC and 71% with 2026-12-26 06:00 UTC, and says which limit is which

#### Scenario: Limits given more than once
- **WHEN** Claude Code gives the limits twice in a run, with different figures
- **THEN** the run page has one notice about the limits, with the later figures

#### Scenario: Limits of a failed agent
- **WHEN** Claude Code gives the limits and then exits with status 1
- **THEN** the job fails, and the run page has the notice about the limits

#### Scenario: One limit only
- **WHEN** Claude Code gives only one of the two limits
- **THEN** the notice holds that one and doesn't mention the other

#### Scenario: No limits
- **WHEN** Claude Code gives neither limit, or in a form that can't be read
- **THEN** the job succeeds or fails as it would have with them, the run page has no notice about the limits, and the job's log says that there are none

### Requirement: A definition can name its agent's effort
A step's definition SHALL be able to name the effort that its agent makes, as `low`, `medium`, `high`, `xhigh` or `max`, and the
act job SHALL have Claude Code run the agent at that level. For a definition that names none, the act job SHALL leave the
level to Claude Code. A definition with any other level SHALL be refused.

#### Scenario: A definition with an effort
- **WHEN** a step runs whose definition names the effort `xhigh`
- **THEN** Claude Code is started with that level

#### Scenario: A definition without one
- **WHEN** a step runs whose definition names no effort
- **THEN** Claude Code is started without a level

#### Scenario: A level that doesn't exist
- **WHEN** the prepare job runs for a step whose definition names the effort `hgih`
- **THEN** the job fails, its log has that word and the levels there are, and nothing is uploaded

### Requirement: A step after the build finds an archived change
When the commit holds the change that the issue names only in `openspec/changes/archive/`, every step but `implement`,
`propose` and `discuss` SHALL work from it there. When it was archived more than once, the latest SHALL be the one.

#### Scenario: A review of a commit that archives its change
- **WHEN** the step `review` runs for an issue that names a change, and the commit holds that change in the archive alone
- **THEN** the model gets the change's proposal, specs and task list, word for word, each with its path in the archive

#### Scenario: Archived twice
- **WHEN** the archive holds a change of that name from 2026-12-20 and another from 2026-12-23
- **THEN** the model gets the one from 2026-12-23

#### Scenario: Another change with a longer name
- **WHEN** the issue names the change `pull-requests`, and the archive holds only `2026-12-23-merge-pull-requests`
- **THEN** the prepare job fails, and its log says what the issue names and what is missing

### Requirement: The workspace holds only readable and writable paths
The agent's workspace SHALL hold only the files its definition makes readable or writable, at
their repository paths. Every other file SHALL be absent, name included.

#### Scenario: A hidden file
- **WHEN** the definition makes `/internal/` readable and the tree holds `scripts/run.sh`
- **THEN** listing the workspace shows no `scripts/` and reading `scripts/run.sh` fails as not found

### Requirement: The workspace holds the commit's regular files only
The workspace SHALL hold no `.git`, no history or remote, no secret-bearing file (`.env`, keys and
the like), no symlink and no special file, whatever the definition says.

#### Scenario: A commit with a symlink and an .env file
- **WHEN** the commit holds `link -> /etc/passwd` and `.env`, and the definition makes `/` readable
- **THEN** neither is in the workspace

### Requirement: Readable files can't be changed, writable ones can
The agent SHALL be able to read but not change a readable file, and read and change a writable one
and add files beside it, unless the definition opens it by its name. Where both lists match a file, it
SHALL be writable.

#### Scenario: Writing a readable file
- **WHEN** the agent writes into a file that is readable but not writable
- **THEN** the write fails with permission denied

#### Scenario: Writing a writable file
- **WHEN** the agent changes a writable file and adds a file beside it
- **THEN** both changes are in the patch the step hands back

### Requirement: Only a patch leaves the sandbox
Of the files in the workspace, the step SHALL hand back only a patch of the agent's changes, with links recorded as links,
never their targets' content. A step whose result isn't a patch SHALL hand back none of them.

#### Scenario: A link to a secret file
- **WHEN** the agent creates `notes.txt -> /proxy/env`
- **THEN** the patch holds the link and its target as text, and none of the target's content

#### Scenario: A .git folder made by the agent
- **WHEN** the agent of a step whose result is a patch creates a `.git` folder or file in a folder it owns
- **THEN** the step fails before a patch is made

### Requirement: The agent's image comes only from loom's main
The agent's image SHALL be built from loom's `main` by loom's image workflow only, published by
its digest with build provenance that names that repository, branch and workflow.

#### Scenario: The image built on main
- **WHEN** a change to the agent's image lands on loom's `main`
- **THEN** the image is in the registry by its digest, with build provenance that names loom, `main` and the image workflow, which checks out against them

### Requirement: A step can be given its Task's discussion
A step's definition SHALL be able to ask for the discussion. Its agent SHALL then get, after the change if it is told one,
the issue's title and text and every comment, word for word, the oldest first and each with who wrote it, when it was
last written, and its address. It SHALL be told when the title and text were last written, unless they are a signed copy's
(spec signed-builds). A step that doesn't ask SHALL get no comment. One that asks and has no issue SHALL stop before the
agent starts.

#### Scenario: A Task with a discussion
- **WHEN** a step other than `propose` and `discuss` that asks for the discussion runs for an issue that names a change and has two comments by people with Write in loom
- **THEN** the model gets the step's instructions, after them the change's proposal, specs and task list, and last the issue's title and text and the two comments with who wrote them and their addresses, the oldest first

#### Scenario: A Task whose change is to be written
- **WHEN** the step `propose` runs for one of loom's issues that names a change and has a comment by someone with Write in loom, an answer of the factory and another comment by that person, whether or not the commit has that change
- **THEN** the model gets the step's instructions, after them the issue's title and text, and last all three comments with who wrote them, the oldest first, and none of the change's files

#### Scenario: What was written last
- **WHEN** a step that asks for the discussion runs for one of loom's issues with a comment that was changed later and an answer of the factory, and the issue's text or title was changed after both
- **THEN** the model gets the time of the comment's last change, the time of the answer, and the time when the title and text were last written

#### Scenario: An issue that names no change
- **WHEN** a step that asks for the discussion runs for an issue without `## Change` that has a comment by someone with Write in loom
- **THEN** the model gets the issue's title and text once, and after them the comment

#### Scenario: A long discussion
- **WHEN** a step that asks for the discussion runs for an issue with 101 comments by people with Write in loom
- **THEN** the model gets all 101

#### Scenario: Nobody has written anything
- **WHEN** a step that asks for the discussion runs for an issue with no comments
- **THEN** its agent is told that there are none, and the step runs

#### Scenario: A discussion that can't be read
- **WHEN** GitHub refuses the comments, or the role of someone who wrote one
- **THEN** the prepare job fails, its log holds GitHub's own message, and nothing is uploaded

#### Scenario: No issue to read
- **WHEN** a step that asks for the discussion is started without an issue
- **THEN** the prepare job fails and says so, and nothing is uploaded

#### Scenario: A signed Task with a discussion
- **WHEN** the step `review-with-history` runs for an approved dialekt Task that was edited after its approval and has a comment by someone with Write in loom
- **THEN** the model gets the approved title, text and change, each once, and last the comment, is told that the title and text are the approved ones, and is told nothing of when the Task was last written

### Requirement: Only what someone with Write in loom wrote in a discussion reaches an agent
A comment that someone without at least the role Write in loom was the last to write SHALL be left out, and the prepare
job's log SHALL name whose it was. The only exceptions SHALL be two kinds of comment on loom's own issues that
`github-actions[bot]` was the last to write: an answer, which begins with `<!-- loom:answer`, and the reason why no design was
written, which begins with `<!-- loom:no-design`. The agent SHALL get both as the factory's, and only the first as an answer.

#### Scenario: Someone without Write
- **WHEN** an issue has a comment by someone with Write in loom, one by someone without it, one by an App, and one by someone with Write that someone without it was the last to change
- **THEN** the model gets the first alone, and the prepare job's log names who wrote the others and none of their text

#### Scenario: The factory's own answer
- **WHEN** a step that asks for the discussion runs for an issue with a comment by someone with Write in loom, an answer of the factory after it, and then another by that person
- **THEN** the model gets all three in that order, the second word for word and as written by the factory

#### Scenario: The factory's reason for no design
- **WHEN** the step `discuss` runs for one of loom's issues with a comment by `github-actions[bot]` that begins with `<!-- loom:no-design`, and after it one by someone with Write in loom
- **THEN** the model gets both in that order, the first word for word and as the factory's reason for writing no design, and not as an answer

#### Scenario: Someone changes the factory's answer
- **WHEN** an answer of the factory was last changed by someone with Write in loom, or by someone without it
- **THEN** the model gets the first as written by that person, and not the second, whose last writer the prepare job's log names

#### Scenario: What only looks like the factory's answer
- **WHEN** an issue of loom's has a comment by `github-actions[bot]` without either mark, one with a mark by someone without Write in loom, and an issue in another repository has one by `github-actions[bot]` with a mark
- **THEN** the model gets none of the three, and the prepare job's log names who wrote them

### Requirement: A run says which models answered
When the agent has stopped, the act job SHALL name on the run page each model that Claude Code says it used. When Claude Code
went on with another model after a refusal, the run page SHALL have a warning that names both, and the report that the job
hands on SHALL start with the sentence `After a refusal, <the other model> went on with the work of <the first model>.` The
agent's own words SHALL follow unchanged.

#### Scenario: One model
- **WHEN** Claude Code ends with success and gives `claude-sonnet-5-5` as the only model it used
- **THEN** the run page names `claude-sonnet-5-5`, has no warning, and the report is the agent's own words alone

#### Scenario: Another model went on
- **WHEN** `claude-sonnet-5-5` refuses, `claude-sonnet-5` goes on, and the agent changes a file and ends with a report
- **THEN** the job succeeds, the run page has a warning that names both models, and the report is `After a refusal, claude-sonnet-5 went on with the work of claude-sonnet-5-5.` and after it the agent's own words

#### Scenario: Another model went on, and there is no report
- **WHEN** another model goes on after a refusal, and the agent changes a file and leaves no report
- **THEN** the job hands on a report that is that sentence alone

#### Scenario: Two models without a refusal
- **WHEN** Claude Code gives two models that it used, and no refusal
- **THEN** the run page names both, and has no warning

#### Scenario: The other model fails too
- **WHEN** another model goes on after a refusal, and Claude Code then fails
- **THEN** the job fails as it does today, and the run page has the warning too

### Requirement: The act job says when Claude's limit stopped its agent
When Claude Code fails and the last limits it gave are a refusal, the job's error on the run page SHALL hold the sentence
"Claude's limit is used up until 2026-12-24T07:00:00Z.", with the time in UTC at which that limit resets. When Claude Code
gave no such time, the sentence SHALL be "Claude's limit is used up.". The error SHALL hold neither in any other case.

#### Scenario: The limit stops the agent
- **WHEN** Claude Code gives a refusal by the 5-hour limit, which resets at 1798095600, and exits with status 1
- **THEN** the job fails, and its error holds "Claude's limit is used up until 2026-12-24T07:00:00Z." beside Claude Code's own reason

#### Scenario: No time
- **WHEN** Claude Code gives a refusal without the time at which the limit resets, or with one that isn't a number, and exits with status 1
- **THEN** the job fails, and its error holds "Claude's limit is used up."

#### Scenario: The agent goes on after a refusal
- **WHEN** Claude Code gives a refusal, later gives the limits as allowed, and then exits with status 1
- **THEN** the job fails, and its error says nothing of the limit

#### Scenario: Extra usage pays
- **WHEN** Claude Code gives a refusal, says with it that the subscription's extra usage pays, and exits with status 1 later for another reason
- **THEN** the job fails with that reason, and its error says nothing of the limit

#### Scenario: The agent finishes after a refusal
- **WHEN** Claude Code gives a refusal and ends with success
- **THEN** the job succeeds, and its run page says nothing of the limit

### Requirement: A step can be given its issue's sub-issues
A step's definition SHALL be able to ask for the sub-issues. Its agent SHALL then get, after the issue, each sub-issue, open or
closed, with its number, its state, its title and its text. Title and text SHALL be left out, and the log SHALL name the writer, when
someone without Write in loom wrote them last. The only exception SHALL be an issue of loom's that `github-actions[bot]`, the
name of a workflow's own token, was the last to write: there, every workflow is loom's.

#### Scenario: Open and closed sub-issues
- **WHEN** a step that asks for them runs for an issue with an open sub-issue and one closed as not planned, both written by someone with Write in loom
- **THEN** the model gets the issue's title and text, and after them both sub-issues with number, title and text, the first as open and the second as closed as not planned

#### Scenario: No sub-issues
- **WHEN** a step that asks for them runs for an issue that has none
- **THEN** its agent is told "The issue has no sub-issues.", and the step runs

#### Scenario: A sub-issue that the factory filed
- **WHEN** a sub-issue in loom was filed by `github-actions[bot]`, and nobody has changed it
- **THEN** the model gets its title and text

#### Scenario: A sub-issue that nobody vouches for
- **WHEN** a sub-issue was last written by someone without Write in loom
- **THEN** the model gets its number and state and neither its title nor its text, and the prepare job's log names who wrote it and nothing of what they wrote

#### Scenario: Sub-issues that can't be read
- **WHEN** GitHub refuses the sub-issues
- **THEN** the prepare job fails, its log holds GitHub's own message, and nothing is uploaded

### Requirement: A step can be given loom's conventions on issues
A step's definition SHALL be able to ask for loom's conventions on issues. Its agent SHALL then get, right after the step's
instructions, the section "Issues" of `docs/conventions.md` on loom's `main`, whole and word for word, and no other section
of it, whichever repository the step works on. When there is no such section, the step SHALL fail before the agent starts. A
step whose definition doesn't ask SHALL get none of it.

#### Scenario: One of loom's own issues
- **WHEN** a step that asks for the conventions runs for an issue in loom, on a commit whose `docs/conventions.md` differs from the one on loom's `main`
- **THEN** the model gets the step's instructions, after them the section "Issues" as loom's `main` has it, then the text of `FACTORY.md` if the step opens it, and last the issue, and its message holds neither the commit's wording nor any other section of the file

#### Scenario: A repository without the conventions
- **WHEN** a step that asks for the conventions runs for an issue in another repository than loom, which has no `docs/conventions.md`
- **THEN** the model gets the section "Issues" as loom's `main` has it, word for word

#### Scenario: The conventions change
- **WHEN** the text of the section "Issues" has changed on loom's `main` since a step's last run, and no other file there has
- **THEN** the model gets the new text in the step's next run, and not the old one

#### Scenario: A step that doesn't ask for the conventions
- **WHEN** a step whose definition doesn't ask for the conventions runs for an issue
- **THEN** the model's message holds nothing of `docs/conventions.md`

#### Scenario: No conventions to give
- **WHEN** a step that asks for the conventions runs, and loom's `main` has no `docs/conventions.md`, or one without a section "Issues"
- **THEN** the run fails before the agent starts, its log says what is missing, and no result is handed back

### Requirement: The agent finds none of the job's tokens
Nothing that a program in the agent's container can read SHALL hold a token of the act job: Claude's, GitHub's, the
registry's or Google's. No process there SHALL have the variables with which a job asks for its identity,
`ACTIONS_ID_TOKEN_REQUEST_TOKEN` and `ACTIONS_ID_TOKEN_REQUEST_URL`, and no file SHALL hold their values. The
`CLAUDE_CODE_OAUTH_TOKEN` that Claude Code needs to start SHALL be a placeholder.

#### Scenario: A program looks for the job's tokens
- **WHEN** the act job has the four tokens and both variables in its environment, and its agent runs a program that searches the environment of every process, the agent's home folder and every other file, as far as it can read them
- **THEN** the program finds none of the tokens, neither variable and neither one's value, and the only `CLAUDE_CODE_OAUTH_TOKEN` it finds in an environment is the placeholder

### Requirement: The Go tests run when the agent says that it is done
A Step's definition SHALL be able to name folders whose Go tests run by themselves when the agent says that it is done, and at no
other time. They SHALL run only if a file has changed since their last run or, before the first, since the agent started. What the
tests themselves leave behind SHALL NOT count as a change. A folder without a `go.mod` SHALL be passed over. When a run gives
nothing to put right, or none takes place, the agent SHALL end and be told nothing.

#### Scenario: The agent changes files over several turns
- **WHEN** a Step's definition names the root, and its agent changes files there in three turns, one of them with Bash, and then says that it is done
- **THEN** no tests run by themselves before it says so, and then they run once

#### Scenario: All tests pass
- **WHEN** the agent has changed a file, says that it is done, all tests pass, they run every line it changed, and the linters find nothing new
- **THEN** the model gets no further request, and the job succeeds and hands back the patch

#### Scenario: The agent changed no file
- **WHEN** the agent only reads files, and says that it is done
- **THEN** no tests run, and the model gets no further request

#### Scenario: The tests leave a file behind
- **WHEN** a run in which a test fails also writes a new file in the repository, and the agent says again that it is done without having changed a file
- **THEN** the tests don't run again, and the agent ends

#### Scenario: A named folder without a Go module
- **WHEN** the definition names the root and `build/`, only the root has a `go.mod`, and the agent has changed a file and says that it is done
- **THEN** the root's tests run and give the result alone

#### Scenario: A definition that names no folders
- **WHEN** a Step runs whose definition names no such folders
- **THEN** no tests run by themselves

### Requirement: The agent hears of tests that fail
When tests that ran by themselves fail, or the code doesn't build, the agent SHALL get the names of what fails and then the output, in
at most 8,000 characters. It SHALL then be asked for its whole report again, with what still fails. It SHALL be able to go on, or to say
again that it is done. An agent that says so without having changed a file SHALL end as if no test had failed. Nothing else SHALL limit how
often the tests run or the agent goes on.

#### Scenario: A test fails
- **WHEN** the agent has changed a function so that a test fails, and says that it is done
- **THEN** the model's next request holds the test's name and its output, and asks for the whole report again, with what still fails

#### Scenario: Code that doesn't build
- **WHEN** the agent leaves a package with code that doesn't build, and says that it is done
- **THEN** the model's next request holds the package's name and the compiler's message, and asks for the whole report again

#### Scenario: A long output
- **WHEN** the output of the failing tests is longer than 8,000 characters
- **THEN** the model gets at most 8,000 characters of the result, with the names first, is told that something is left out, and is still asked for the whole report again

#### Scenario: A test that hangs
- **WHEN** the agent has added a test that never ends, and says that it is done
- **THEN** the test is stopped after 5 minutes, and the model's next request holds its name and that it ran out of time

#### Scenario: The agent needs several tries
- **WHEN** the agent changes a file after a run in which a test fails, a test fails in the next run too, and it changes a file again so that all pass
- **THEN** the tests have run three times, the agent has heard of the first two runs alone, and the job succeeds

#### Scenario: The agent says again that it is done
- **WHEN** a test fails, and the agent says again that it is done without having changed a file
- **THEN** the tests have run once, and the job succeeds and hands back the patch, with the agent's last message as its report

### Requirement: The log shows each run of the tests
The act job's log SHALL have a line for each run of the tests that ran by themselves. The line SHALL name each folder with a `go.mod` that the
run covered, and say that all its tests passed or that it has none, or name the tests that failed, the packages that failed and which of
those didn't build. The agent SHALL NOT get that line.

#### Scenario: A run that fails and one that passes
- **WHEN** a test fails when the agent first says that it is done, and all pass when it says so again after a change
- **THEN** the log has a line that names the failing test and a later one that says that the tests passed, and no request to the model holds the later one

#### Scenario: A run in which the code doesn't build
- **WHEN** a package doesn't build when the agent says that it is done
- **THEN** the log has a line for that run that names the package

#### Scenario: One of two folders fails
- **WHEN** all tests pass in the root, and in `build/` a test fails in one package and another package doesn't build
- **THEN** the log has one line for that run, which says that the tests passed in the root, and names for `build/` the test, both packages, and only the second as one that didn't build

#### Scenario: A folder without tests
- **WHEN** the root has a `go.mod`, its packages build, and none of them has a test
- **THEN** the log's line for that run says that the root has no tests, and not that they passed

### Requirement: What loom tells an agent has our terms as the glossary has them
What loom itself tells a Step's agent SHALL write loom's terms as `docs/glossary.md` does: the prompt, the Step's instructions, the lines around the
issue, and what a form says of its parts. A word that is also a term SHALL have a capital only where the term is meant. OpenSpec's own words, and
names that code reads, SHALL stay as they are.

#### Scenario: The approved Change
- **WHEN** the Step `fix` runs for an issue that names a Change
- **THEN** its agent is told `You carry out one Step of a software factory`, `The OpenSpec Change to build`, `The Change below is already built in this repository` and, in its form, `something other than the approved Change`

#### Scenario: Any change to files
- **WHEN** the Step `review-with-history` runs for an issue that names a Change
- **THEN** its agent is told `Review the change in change.diff` and `the agent that wrote the change never saw`, both in lower case, and `the Change is what was approved` and `which the Change above was written for`, both with a capital

#### Scenario: A name that code reads
- **WHEN** the Step `split` runs for a Story
- **THEN** its agent is told `change: a name for its OpenSpec Change`, and its form still names that part `change`

### Requirement: Every Step's agent can check OpenSpec files
The agent's image SHALL have the command `openspec` on its `PATH`. In the agent's container, with no network, nothing writable but the workspace,
`/tmp` and the home folder, and the last two empty at the start, `openspec validate --all --strict` SHALL accept and refuse the same as
`scripts/openspec.sh validate --all --strict` does in loom's ci on the same files.

#### Scenario: Loom's own specs and Changes
- **WHEN** `openspec validate --all --strict` runs in the agent's container under gVisor, with all of loom's `openspec/` folder in the workspace
- **THEN** it succeeds

#### Scenario: A requirement that is too long
- **WHEN** the same runs on the same files and one more spec, which is valid but for a requirement with a text of 600 characters
- **THEN** it fails, and its output names that spec and has OpenSpec's message that the text is longer than 500 characters

### Requirement: The image has the OpenSpec that ci runs
Deno, OpenSpec and every package below it SHALL have the same versions and hashes in the agent's image as in loom's ci. When the image is built,
everything that is fetched for them SHALL be checked against those hashes, and neither npm nor npx SHALL be used for it.

#### Scenario: The image and ci differ
- **WHEN** a commit pins another version or hash of Deno in `scripts/openspec.sh` than in `images/agent/`, or another version or hash of OpenSpec or of a package below it in `config/openspec/`
- **THEN** loom's Go tests fail, and the failure names the files that differ

#### Scenario: A download that isn't the pinned one
- **WHEN** the image is built, and Deno's download or a package's has another hash than the one pinned in `images/agent/`
- **THEN** the build fails

### Requirement: The image holds the pinned jq
`jq` SHALL be on the `PATH` in the agent's container for every Step, as part of the agent's image. The image SHALL be built only
with the `jq` whose SHA-256 loom pins.

#### Scenario: Another file in the place of jq
- **WHEN** the agent's image is built, and the file that the build gets as `jq` has another SHA-256 than the pinned one
- **THEN** the build fails, and there is no image

### Requirement: The image holds Temporal's server
The image for Go SHALL hold Temporal's local server, and `LOOM_TEMPORAL` SHALL name its program in the container of every agent that works in it.

#### Scenario: The agent starts Temporal's program
- **WHEN** the agent runs the program that `LOOM_TEMPORAL` names, with `--version`, in its container under gVisor
- **THEN** it answers with its version

### Requirement: The image has the Temporal that ci runs
Temporal's server SHALL have the same version and SHA-256 in the agent's image as in `.github/workflows/ci.yaml`. The image SHALL be built only
with a download that has that SHA-256.

#### Scenario: The image and ci pin another Temporal
- **WHEN** a commit pins another version or another SHA-256 of Temporal's server in `images/agent/` than in `.github/workflows/ci.yaml`
- **THEN** loom's Go tests fail, and the failure names both places and what differs

#### Scenario: Another file in the place of Temporal's server
- **WHEN** the agent's image is built, and the download of Temporal's server has another SHA-256 than the pinned one
- **THEN** the build fails, and there is no image

### Requirement: A reviewer can write anywhere in its copy
The agents of the Steps `review`, `review-general` and `review-with-history` SHALL be able to change, add and delete files
and folders anywhere in their copy of the repository, also in its root and in folders that hold only folders. They SHALL be
told so, and that the copy is thrown away. Only their findings SHALL leave the sandbox. They SHALL find the files that they
would find if the copy were only readable.

#### Scenario: A review that writes in its copy
- **WHEN** the agent of the Step `review` changes a file, deletes another file and a folder, adds a file in the root, and adds a folder with a file in a folder that holds only folders
- **THEN** none of it is refused, and the Step hands back its findings and nothing else

#### Scenario: The three reviewers' definitions
- **WHEN** the definition of each of the three on loom's `main` is used to review a commit that holds files at several depths, a link, an `.env` file and a key
- **THEN** it is accepted, the workspace holds `change.diff` and every file of the commit but the link, the `.env` file and the key, and every file and folder there is writable

#### Scenario: What a reviewer is told about its copy
- **WHEN** a Step whose result is findings starts its agent with the prompt on loom's `main`
- **THEN** the agent is told that it can write anywhere in its copy and that the copy is thrown away, and not that it can't change the copy

### Requirement: A reviewer is told the result of the commit's tests
When the reviewed commit's message holds the result of its tests with the ID of the commit's own tree, the agent of each Step whose result is
findings SHALL be told it before the Change or issue: the folders tested, and what passed and failed there. It SHALL also be told where the
tests ran, that some skip themselves there, and what the factory changed afterwards. In any other case, and for a commit on `main`, it SHALL
be told nothing about a test run, and the review SHALL go on.

#### Scenario: The tests passed
- **WHEN** `review`, `review-general` and `review-with-history` each run for a commit that `implement` built, whose tests passed in the root and in `build/`, and whose Change finalize archived
- **THEN** all three agents are told the same, before the Change: that all tests passed in both folders, that they ran in the building agent's sandbox, where tests that lack something such as gVisor skip themselves, and that the factory changed `openspec/specs/` and `openspec/changes/archive/` after the run

#### Scenario: Some tests failed
- **WHEN** a review runs for a commit whose message says that all tests passed in the root, and that in `build/` the test `TestFlowName` failed and a package didn't build
- **THEN** the agent is told both names, that they are in `build/`, that the package didn't build, and that all passed in the root

#### Scenario: The Change wasn't archived
- **WHEN** a review runs for a commit with a result whose Change finalize didn't archive
- **THEN** the agent is told the result, and not that the factory changed anything after the run

#### Scenario: A commit without a result
- **WHEN** a review runs for a commit whose message holds no result, such as one that a person wrote
- **THEN** the agent is told the Step's instructions, `FACTORY.md` if there is one, and the Change or issue, and nothing about a test run

#### Scenario: A later commit
- **WHEN** a review runs for a commit without a result, whose parent is a commit that `implement` built and that has one
- **THEN** the agent is told nothing about a test run

#### Scenario: A commit that was changed under the same message
- **WHEN** someone has changed a file in the commit that `implement` built and kept its message, and a review runs for the new commit
- **THEN** the agent is told nothing about a test run

#### Scenario: A commit on main that carries a result
- **WHEN** a review runs for a commit on `main` whose message holds a result with the ID of the commit's own tree
- **THEN** the agent is told nothing about a test run

#### Scenario: A result that is garbled
- **WHEN** a review runs for a commit whose message names the commit's own tree, and the result there can't be read
- **THEN** the agent is told nothing about a test run, the review hands back its findings, and the log of the job `prepare` says that the result couldn't be read

### Requirement: The agent builds and tests Rust itself
In the image for Rust, the agent SHALL be able to build, test, lint and format a Rust workspace in its own container with `cargo`, from a cold
start and with no network. Packages of crates.io SHALL come from the folder `vendor/` at the workspace's root. The Rust
that runs SHALL be the image's. `git`, `openspec` and `jq` SHALL be on the `PATH` there too.

#### Scenario: A Rust workspace without other packages
- **WHEN** the agent runs `cargo test` in a Rust workspace of two packages, one of which uses the other, that needs no package from outside and has no `vendor/`
- **THEN** both are built, their tests run, and the agent gets the results

#### Scenario: A Rust workspace with packages in vendor/
- **WHEN** the agent runs `cargo test` in a Rust workspace that uses a package of crates.io, which is in `vendor/`
- **THEN** both are built, the tests run, and the agent gets their results

#### Scenario: The agent lints Rust code
- **WHEN** the agent runs `cargo clippy` in a workspace with a package in `vendor/`, whose own code has something that only `clippy` warns about
- **THEN** the agent gets that warning

#### Scenario: The agent checks the format of Rust code
- **WHEN** the agent runs `cargo fmt --check` in a workspace with a package in `vendor/`, once with its own code formatted and once not
- **THEN** the command succeeds the first time, and the second time it fails and shows what would change

#### Scenario: A workspace that names another Rust
- **WHEN** the agent runs `cargo test` in a workspace whose `rust-toolchain.toml` names a newer Rust than the image's
- **THEN** the tests run with the image's Rust, and nothing is downloaded

#### Scenario: The other tools in the image for Rust
- **WHEN** the agent runs `git`, `jq` and `openspec validate --all --strict` in the image for Rust, with all of loom's `openspec/` folder in the workspace
- **THEN** each of them succeeds

### Requirement: What Cargo builds stays out of the workspace
Cargo SHALL put what it builds in the agent's home folder and not in the workspace, so that none of it can reach the
patch.

#### Scenario: A build where the agent can write
- **WHEN** the agent runs `cargo test` in a Rust workspace that has its `Cargo.lock` and in which the agent may change everything
- **THEN** the tests run, and the workspace holds the same files as before

### Requirement: The image for Rust has the Rust that loom pins
The image for Rust SHALL be built only with the archive of Rust whose SHA-256 loom pins.

#### Scenario: Another file in the place of Rust
- **WHEN** the image for Rust is built, and the file that the build gets as Rust's archive has another SHA-256 than the pinned one
- **THEN** the build fails, and there is no image

### Requirement: The agent hears of changed lines that no test runs
In a repository with a `config/golangci.yaml`, the tests that run by themselves SHALL also measure which lines they run, in the same run.
For each folder whose tests all passed, the agent SHALL be told of each line it has changed since it started that the command of the spec
`untested-lines` names, in that command's words. When the command fails for another reason, the agent SHALL be told that reason.

#### Scenario: A new line without a test
- **WHEN** the agent adds a function to `internal/tally/tally.go`, no test runs its `return` on line 14, and the agent says that it is done
- **THEN** the model's next request holds `internal/tally/tally.go:14: ` with the line's text, names no other line, and asks for the whole report again, with what is left

#### Scenario: The agent adds the test
- **WHEN** the agent then adds a test that runs this line, and says again that it is done
- **THEN** the tests run a second time, the model gets no further request, and the job succeeds and hands back the function and the test

#### Scenario: Old code without a test
- **WHEN** the agent changes a line that a test runs, in a file with another line that no test runs and that it leaves as it was
- **THEN** the agent is told of neither line

#### Scenario: The tests run once for both
- **WHEN** the agent says that it is done, and a test notes each of its runs outside of the repository
- **THEN** the test has run once, and the agent is told of the lines that the tests of that run didn't reach

#### Scenario: A line in build/ while a test in the root fails
- **WHEN** a test fails in the root, all pass in `build/`, and no test runs a line that the agent added to `internal/tally/tally.go` and one that it added to `build/job.go`
- **THEN** the model's next request holds the failing test's name and the line of `build/job.go`, with its path from the repository's root, and not the line of `internal/tally/tally.go`

#### Scenario: Code that can't be measured
- **WHEN** the agent changes `internal/tally/tally.go` and adds a `//line` comment to another file of the package that gives code there the name `tally.go`
- **THEN** the model's next request says which file has the comment

#### Scenario: A repository without a list of linters
- **WHEN** a repository has a `go.mod` and no `config/golangci.yaml`, all tests pass, and the agent has added a line that no test runs and one that ignores an error
- **THEN** the agent is told of neither, and the model gets no further request

### Requirement: The agent can tell what only ci can run
When the agent is told of lines that no test runs, it SHALL also be told which tests of that folder skipped themselves in its container, with
their packages and the reasons they gave. It SHALL be told that a line that one of them runs needs no other test when ci runs that test,
and is to be named in its report.

#### Scenario: A test that needs gVisor
- **WHEN** no test but `TestStepInItsContainer` in `internal/act` runs a line that the agent changed, and that test skips itself with the reason `no gVisor set up`
- **THEN** the model's next request holds the line, and after it that test's name, its package and its reason, and says that ci has gVisor and that the line needs no other test if this one runs it

#### Scenario: No test skipped itself
- **WHEN** the agent is told of a line in a folder in which no test skipped itself
- **THEN** it is told nothing about tests that skip themselves

### Requirement: The agent hears of what the linters find in what it changed
In a repository with a `config/golangci.yaml`, golangci-lint SHALL run with that file in each folder whose tests all passed. The agent
SHALL be told each finding that wasn't there when it started, with the file's path from the repository's root, the line, the text and
the linter. A finding that was there, with the same linter and text in the same file, SHALL NOT be told, also when its line has moved.

#### Scenario: A new finding
- **WHEN** the agent adds a call of `os.WriteFile` on line 9 of `internal/tally/tally.go` that ignores its error, and says that it is done
- **THEN** the model's next request holds `internal/tally/tally.go:9`, the finding's text and `errcheck`, and asks for the whole report again, with what is left

#### Scenario: A finding that was there before
- **WHEN** a file has an ignored error when the agent starts, and the agent adds a tested function above it
- **THEN** the agent is told nothing of the ignored error

#### Scenario: A function that was too complex and has grown
- **WHEN** a function has a cognitive complexity of 37 when the agent starts, and of 47 when it says that it is done
- **THEN** the agent is told of the function, with `gocognit`

#### Scenario: A finding in build/
- **WHEN** the agent ignores an error on line 12 of `build/job.go`, and `build/` has a `go.mod` of its own
- **THEN** the agent is told of `build/job.go:12` once

### Requirement: The agent can end with lines and findings left
What the agent is told after a run SHALL have at most 8,000 characters, with failing tests first, then lines, then findings, and SHALL say when
something is left out. The agent SHALL be able to go on, or to say again that it is done, and SHALL then end if it has changed no file. When
the lines or the findings can't be looked up, the agent SHALL be told the rest, and SHALL NOT be held back for it.

#### Scenario: The agent leaves some of it
- **WHEN** the agent is told of a line and a finding, and says again that it is done without having changed a file
- **THEN** the tests have run once, and the job succeeds and hands back the patch, with the agent's last message as its report

#### Scenario: More than fits
- **WHEN** no test runs 300 lines that the agent changed, and the linters find 100 things in them
- **THEN** the model gets at most 8,000 characters, with lines first, is told that something is left out, and is still asked for the whole report again

#### Scenario: An image without golangci-lint
- **WHEN** the agent's image has no `golangci-lint`, and no test runs a line that the agent changed
- **THEN** the agent is told of the line and nothing of linters, and the log says that golangci-lint is missing

#### Scenario: golangci-lint fails
- **WHEN** golangci-lint ends with an error of its own, or is stopped after 2 minutes, and all tests pass and run every changed line
- **THEN** the model gets no further request, the job succeeds, and the log says for that folder that the linters gave no result, and why

### Requirement: The log counts what the agent was told of
In a repository with a `config/golangci.yaml`, the act job's log SHALL say for each run and each folder whose tests all passed how many
changed lines no test ran and how many new findings the linters had, also when there are none, or that one of the two couldn't be looked
up. This SHALL be apart from the line on the tests, and the agent SHALL NOT get it.

#### Scenario: The numbers of two runs
- **WHEN** the agent is told of 3 lines and 2 findings in the root, puts right all but 1 line, says that it is done, and then says so again
- **THEN** the log has 3 lines and 2 findings for the root's first run, and 1 line and no finding for its second, and no request to the model holds these counts from the log

### Requirement: The agent's image has the golangci-lint that loom's list names
The image for Go SHALL have `golangci-lint` on its `PATH`, in the version that `config/golangci.yaml` names. It SHALL work in the agent's
container, from a cold start and with no network. The image SHALL be built only with the
release of golangci-lint whose SHA-256 loom pins.

#### Scenario: The linters' tests in the agent's container
- **WHEN** `go test ./internal/golangci` runs in the agent's container under gVisor, with loom's repository in the workspace as the Step `implement` opens it
- **THEN** every test passes and none skips itself, and `golangci-lint version` there names the version in `config/golangci.yaml`

#### Scenario: The image and the list name another version
- **WHEN** a commit names another version of golangci-lint in `images/agent/` than in `config/golangci.yaml`
- **THEN** loom's Go tests fail, and the failure names both files and both versions

#### Scenario: Another file in the place of golangci-lint
- **WHEN** the image is built, and the file that the build gets as golangci-lint's release has another SHA-256 than the pinned one
- **THEN** the build fails, and there is no image

### Requirement: A reviewer can be given the last fix
The definition of a Step whose result is findings SHALL be able to ask for the last fix, with `last-fix: true`. Its agent SHALL then
find, beside `change.diff` with the whole change, `fix.diff` with what the reviewed commit changed from its parent. When no open pull
request that the factory opened for the issue ends in that commit, the run SHALL stop before the agent starts. A Step that doesn't ask
SHALL get what it got before.

#### Scenario: The fix beside the whole change
- **WHEN** a reviewer that asks for the last fix runs for the newest commit of the factory's open pull request, whose first commit changed only `internal/greet/greet.go` and whose second, the fix, changed only `docs/notes.md`
- **THEN** its agent finds the change to `docs/notes.md` alone in `fix.diff`, and the changes to both files in `change.diff`

#### Scenario: A reviewer that doesn't ask for the last fix
- **WHEN** `review`, `review-general` and `review-with-history` run for a commit of the Step `fix` on a pull request with an open finding
- **THEN** none of their agents finds a `fix.diff` or is told the finding

#### Scenario: No pull request of the factory's ends in the commit
- **WHEN** a reviewer that asks for the last fix runs for a commit that isn't the newest of an open pull request that the factory opened for the issue, or runs without an issue
- **THEN** the prepare job fails, its log says so, and nothing is uploaded

### Requirement: A reviewer given the last fix is told the findings that were open
An agent given the last fix SHALL be told, after all else it is told of the Task, each finding in a thread that the factory's own App
started on the pull request and that was open when the fix began: its file and line, its text, and the ID of the thread's first comment. It
SHALL be told neither what that fix's agent answered nor which findings are closed by now. When none was open, it SHALL be told so.

#### Scenario: Findings from before and after the fix
- **WHEN** a reviewer that asks for the last fix runs for a pull request with four findings of the reviewers: one that this fix closed, one that it left open, one that an earlier fix answered and closed, and one that another reviewer has made on the new commit
- **THEN** its agent is told the first two, each with its file, line, text and ID, and nothing of the other two

#### Scenario: What the fixes' agents answered
- **WHEN** an earlier fix answered a finding as for a person and left it open, and the last fix answered that finding and another one as fixed and closed both
- **THEN** the agent is told both findings and the earlier fix's answer, and neither the last fix's answers nor that the findings are closed

#### Scenario: A finding whose line the fix changed
- **WHEN** the fix changed the code under a finding, so that GitHub gives it no line of the newest commit
- **THEN** the agent is told the finding with the line it stood on, and that the line is one of an older commit

#### Scenario: No finding was open
- **WHEN** a reviewer that asks for the last fix runs after a fix for a failed check, on a pull request where no finding was open
- **THEN** its agent is told that none was open when the fix began, and the review hands back its findings

#### Scenario: GitHub refuses the findings
- **WHEN** GitHub refuses the pull request, its threads or the role of someone who wrote in one
- **THEN** the prepare job fails, its log holds GitHub's own message, and nothing is uploaded

### Requirement: Only what someone with Write in loom wrote beside a finding reaches a reviewer
Of what others than the factory's own App wrote in the threads that a reviewer is told, it SHALL be told only what someone with at
least the role Write in loom was the last to write, word for word and with who wrote it. The prepare job's log SHALL name whose the rest was.

#### Scenario: Others wrote in a finding's thread
- **WHEN** in the thread of a finding that was open when the fix began, there is an answer by someone with Write in loom, one by someone without it, one by another App, and one by someone with Write that someone without it was the last to change
- **THEN** the agent is told the finding and the first answer, and the prepare job's log names who wrote the other three and none of their text
