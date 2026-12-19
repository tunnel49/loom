# Spec Delta

## Purpose

Says what an agent can see, change and reach while its step runs, and what leaves the sandbox
when it is done.

## ADDED Requirements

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
The agent SHALL be able to read but not change a readable file, and read, change and add files
beside a writable one. Where both lists match a file, it SHALL be writable.

#### Scenario: Writing a readable file
- **WHEN** the agent writes into a file that is readable but not writable
- **THEN** the write fails with permission denied

#### Scenario: Writing a writable file
- **WHEN** the agent changes a writable file and adds a file beside it
- **THEN** both changes are in the patch the step hands back

### Requirement: No network but the named proxies
The agent SHALL reach no host but the proxies its definition names (and the model proxy), each
under its own name; any other name SHALL fail to resolve and any other connection SHALL fail.

#### Scenario: A blocked host
- **WHEN** the agent connects to `api.github.com`, `example.com` or an IP address
- **THEN** the connection fails and nothing leaves the sandbox

#### Scenario: A named proxy
- **WHEN** the definition names a proxy and the agent calls it by its name
- **THEN** the request reaches that proxy, which decides what goes further

### Requirement: No credential in the sandbox
The agent's environment and files SHALL hold no token, key or secret, and no route to the job's
OIDC or Actions credentials.

#### Scenario: Looking for credentials
- **WHEN** the agent reads its environment, its home folder and every file it can see
- **THEN** it finds no model token, GitHub token, OIDC request variable or Actions runtime token

### Requirement: The agent can run the tests without seeing hidden files
The agent SHALL be able to ask for the repository's tests to run against its current files with
everything around them, and get back only their output; the run SHALL change nothing in its
workspace or the patch.

#### Scenario: Running the tests
- **WHEN** the agent asks for the tests to run after changing a writable file
- **THEN** it gets the output of a build and test run over the whole tree with its change, and its workspace is unchanged

#### Scenario: A test that writes files
- **WHEN** a test the agent wrote writes into the workspace or creates a cache
- **THEN** none of it reaches the agent's workspace or the patch

### Requirement: The agent's own settings files aren't loaded
Claude Code in the sandbox SHALL load only the managed settings, hooks and MCP servers, never
project ones, so files the agent creates can't change its hooks, permissions or servers.

#### Scenario: The agent adds a hook
- **WHEN** the agent writes `.claude/settings.json` with a hook or `.mcp.json` with a server in a folder it owns, and continues working
- **THEN** that hook never runs and that server is never started

### Requirement: Disallowed edits are refused as the agent works
The agent SHALL be told its allowed changes up front, and an edit or write through its file
tools that the policy doesn't allow SHALL be refused at once with a message.

#### Scenario: Editing outside the policy
- **WHEN** the agent uses its Write tool on a path the policy doesn't allow
- **THEN** the write is refused and the agent is told which patterns are allowed

### Requirement: Only a patch leaves the sandbox
The step SHALL hand back only a patch of the agent's changes, with links recorded as links,
never their targets' content, plus the encrypted transcript and request log.

#### Scenario: A link to a secret file
- **WHEN** the agent creates `notes.txt -> /proxy/env`
- **THEN** the patch holds the link and its target as text, and none of the target's content

#### Scenario: A .git folder made by the agent
- **WHEN** the agent creates a `.git` folder or file in a folder it owns
- **THEN** the step fails before a patch is made

### Requirement: An optional scratch volume, thrown away with the job
When the definition names `scratch` with a size, the agent SHALL get an empty folder `/scratch`
on a file system of that size, which it can write and which nothing else in the step reads.
Nothing on it SHALL reach the patch.

#### Scenario: Using the scratch volume
- **WHEN** the definition names `scratch: 1G` and the agent writes files to `/scratch`
- **THEN** the writes succeed, none of those files is in the patch, and a write past 1G fails with the disk full while the agent's other writes still work

### Requirement: The agent's image comes only from loom's main
The agent's image SHALL be built from loom's `main` by loom's image workflow only, published by
its digest with build provenance that names that repository, branch and workflow. The sandbox
job SHALL run only an image whose provenance it has checked.

#### Scenario: The image built on main
- **WHEN** a change to the agent's image lands on loom's `main`
- **THEN** the image is in the registry by its digest, with build provenance that names loom, `main` and the image workflow, which checks out against them

#### Scenario: An image from elsewhere
- **WHEN** the sandbox job is given an image whose provenance names another repository, branch or workflow, or that has none
- **THEN** it refuses to run it, and no agent starts

### Requirement: Limits bound the agent's run
The agent SHALL run within the definition's limits (time, turns, memory, CPU, processes), and
hitting one SHALL fail only its own step.

#### Scenario: Running too long
- **WHEN** the agent is still working at the step's time limit
- **THEN** the step stops and fails, and nothing is pushed
