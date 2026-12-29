## ADDED Requirements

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
