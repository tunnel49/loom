## ADDED Requirements

### Requirement: A step runs in the image for its Task's language
On loom's `main`, `config/sandbox/agent-image` SHALL name an image for the base and one for each language, with the file
that tells the language, such as `go.mod`. A step SHALL run in the image for the language that the proposal of its issue's
change names under `## Language`. When it names none, the step SHALL run in the one whose file its commit has in the root,
or in the base when there is no such file.

#### Scenario: A Go repository
- **WHEN** a step whose definition doesn't open `go.mod` runs for a commit that has `go.mod` in its root, and its issue's change names no language
- **THEN** the agent runs in the image for Go, and the base is neither checked nor pulled

#### Scenario: A repository without a language
- **WHEN** a step runs for a commit that has `go.mod` in the folder `tools/` and no file that tells a language in its root, and its issue's change names no language
- **THEN** the agent runs in the base, and the image for Go is neither checked nor pulled

#### Scenario: A change that names its language
- **WHEN** `config/sandbox/agent-image` names an image for Go and one for Rust, and a step runs for an issue whose change has `rust` under `## Language` in its proposal, for a commit that has `go.mod` in its root, alone or beside `Cargo.toml`, or neither of the two
- **THEN** the agent runs in the image for Rust, and no other image is checked or pulled

#### Scenario: A review of a change that is archived
- **WHEN** the same change is in the archive of the commit, and a step that reviews it runs
- **THEN** the agent runs in the image for Rust

### Requirement: A step whose language isn't known doesn't start its agent
When an issue's change names a language that has no image, or names none in a repository whose root tells several, the
step SHALL fail before an agent starts, and say what to write in the proposal. A step whose issue names no change, or that
is told its issue in place of the change, SHALL run in the base when the root tells several.

#### Scenario: Several languages and a change that names none
- **WHEN** a commit has `go.mod` and `Cargo.toml` in its root, both have an image, and a step runs for an issue whose change names no language
- **THEN** the prepare job fails, its log names both languages and the heading `## Language`, and nothing is uploaded

#### Scenario: A language that has no image
- **WHEN** a step runs for an issue whose change has `cobol` under `## Language`
- **THEN** the prepare job fails, its log names `cobol` and the languages that have an image, and nothing is uploaded

#### Scenario: Several languages and no change
- **WHEN** the step `propose` runs in a repository with `go.mod` and `Cargo.toml` in its root, both of which have an image, also when the commit has the change that its issue names
- **THEN** the agent runs in the base

### Requirement: The agent's images share one base
The base SHALL hold Claude Code, git and the user that the agent runs as. The image for a language SHALL hold all
that the base holds, and the language's tools. Claude Code SHALL have the same version in every image.

#### Scenario: The base
- **WHEN** the base is built from loom's `images/agent/`
- **THEN** the agent's container started from it runs git and the Claude Code that `images/agent/` pins, and finds no `go`

#### Scenario: The image for Go
- **WHEN** the image for Go is built from loom's `images/agent/`
- **THEN** the agent's container started from it runs git, the same version of Claude Code as the base, and `go`

## MODIFIED Requirements

### Requirement: Only an image built on loom's main runs
The sandbox SHALL start the agent only from an image whose build provenance it has checked to
name loom, its `main` and its image workflow. That SHALL hold for the base and for the image of every language.

#### Scenario: An image built on loom's main
- **WHEN** the act job is given an image whose provenance names loom, `main` and the image workflow
- **THEN** it pulls that image, ready for the agent to start from

#### Scenario: An image from elsewhere
- **WHEN** the act job is given an image, the base or the one for a language, whose provenance names another repository, branch or workflow, or that has none
- **THEN** it refuses to run it, and no agent starts

#### Scenario: A check that can't be made
- **WHEN** the provenance can't be checked, because GitHub or the registry refuses or doesn't answer
- **THEN** no agent starts, and the job's log holds the reason given

### Requirement: The act job gets the image pinned on loom's main
The act job SHALL pull the image that its step runs in by the digest recorded on loom's `main`. It SHALL log in
to the registry only to check and pull that image, and SHALL leave no login on its machine
afterwards, whether the pull succeeded or not.

#### Scenario: The pinned image
- **WHEN** the act job runs
- **THEN** it checks and pulls the image that is recorded on loom's `main` for its step's language, by its digest, and no login to the registry is left on its machine

#### Scenario: The registry refuses the login
- **WHEN** the registry refuses the act job's token
- **THEN** the job fails without pulling an image, its log holds the registry's own message, and no login is left on its machine

#### Scenario: No registry token
- **WHEN** the act job is given no token for the registry
- **THEN** the job fails before it calls the registry, and its log names the missing secret

### Requirement: The agent builds and tests Go itself
In the image for Go, the agent SHALL be able to build, run and test a Go module in its own
container, from a cold start and with no network, also one that needs other modules or whose tests run git.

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
