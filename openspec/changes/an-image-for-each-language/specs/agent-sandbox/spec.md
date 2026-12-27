## ADDED Requirements

### Requirement: A step runs in the image for its repository's language
On loom's `main`, `config/sandbox/agent-image` SHALL name an image for the base, and one for each file that tells a
language, such as `go.mod`. A step SHALL run in the image named for the file that its commit has in the root, whether or
not the step's definition opens that file, and in the base when the commit has none of them there. When it has several, the
step SHALL fail before an agent starts.

#### Scenario: A Go repository
- **WHEN** a step whose definition doesn't open `go.mod` runs for a commit that has `go.mod` in its root
- **THEN** the agent runs in the image named for `go.mod`, and the base is neither checked nor pulled

#### Scenario: A repository without a language
- **WHEN** a step runs for a commit that has `go.mod` in the folder `tools/` and none of the named files in its root
- **THEN** the agent runs in the base, and the image named for `go.mod` is neither checked nor pulled

#### Scenario: Files of two languages
- **WHEN** `config/sandbox/agent-image` names an image for `go.mod` and one for `Cargo.toml`, and a step runs for a commit that has both files in its root
- **THEN** the act job fails, its log names both files, no image is pulled and no agent starts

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
- **THEN** it checks and pulls the image whose digest is recorded on loom's `main` for its step's commit, and no login to the registry is left on its machine

#### Scenario: The registry refuses the login
- **WHEN** the registry refuses the act job's token
- **THEN** the job fails without pulling an image, its log holds the registry's own message, and no login is left on its machine

#### Scenario: No registry token
- **WHEN** the act job is given no token for the registry
- **THEN** the job fails before it calls the registry, and its log names the missing secret

### Requirement: The agent builds and tests Go itself
In a repository with a `go.mod` in its root, the agent SHALL be able to build, run and test a Go module in its own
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
