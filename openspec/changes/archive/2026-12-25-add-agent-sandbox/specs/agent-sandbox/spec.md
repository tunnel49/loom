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
never their targets' content.

#### Scenario: A link to a secret file
- **WHEN** the agent creates `notes.txt -> /proxy/env`
- **THEN** the patch holds the link and its target as text, and none of the target's content

#### Scenario: A .git folder made by the agent
- **WHEN** the agent creates a `.git` folder or file in a folder it owns
- **THEN** the step fails before a patch is made

### Requirement: The agent's image comes only from loom's main
The agent's image SHALL be built from loom's `main` by loom's image workflow only, published by
its digest with build provenance that names that repository, branch and workflow.

#### Scenario: The image built on main
- **WHEN** a change to the agent's image lands on loom's `main`
- **THEN** the image is in the registry by its digest, with build provenance that names loom, `main` and the image workflow, which checks out against them
