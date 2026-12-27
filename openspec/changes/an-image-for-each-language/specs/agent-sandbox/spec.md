## ADDED Requirements

### Requirement: A step runs in the image for its Task's language
On loom's `main`, `config/sandbox/agent-image` SHALL name an image for each language, with the file that tells the language,
such as `go.mod`. The first SHALL be the default. A step SHALL run in the image for the language that the proposal of its
issue's change names under `## Language`. When it names none, the step SHALL run in the one whose file its commit has in the
root, or in the default when there is no such file.

#### Scenario: A Go repository
- **WHEN** `config/sandbox/agent-image` names an image for Rust and one for Go, Rust's first, and a step whose definition doesn't open `go.mod` runs for a commit that has `go.mod` in its root and an issue whose change names no language
- **THEN** the agent runs in the image for Go, and no other image is checked or pulled

#### Scenario: A repository that tells no language
- **WHEN** `config/sandbox/agent-image` names an image for Go and one for Rust, Go's first, and a step runs for a commit that has `Cargo.toml` in the folder `tools/` and neither file in its root, and an issue whose change names no language
- **THEN** the agent runs in the image for Go, and no other image is checked or pulled

#### Scenario: A change that names its language
- **WHEN** `config/sandbox/agent-image` names an image for Go and one for Rust, and a step runs for an issue whose change has `rust` under `## Language` in its proposal, for a commit that has `go.mod` in its root, alone or beside `Cargo.toml`, or neither of the two
- **THEN** the agent runs in the image for Rust, and no other image is checked or pulled

#### Scenario: A review of a change that is archived
- **WHEN** the same change is in the archive of the commit, and a step that reviews it runs
- **THEN** the agent runs in the image for Rust

### Requirement: A step whose language isn't known doesn't start its agent
When an issue's change names a language that has no image, or names none in a repository whose root tells several, the
step SHALL fail before an agent starts, and say what to write in the proposal. A step that isn't told a change SHALL run
in the default image when the root tells several.

#### Scenario: Several languages and a change that names none
- **WHEN** a commit has `go.mod` and `Cargo.toml` in its root, both have an image, and a step runs for an issue whose change names no language
- **THEN** the prepare job fails, its log names both languages and the heading `## Language`, and nothing is uploaded

#### Scenario: A language that has no image
- **WHEN** a step runs for an issue whose change has `cobol` under `## Language`
- **THEN** the prepare job fails, its log names `cobol` and the languages that have an image, and nothing is uploaded

#### Scenario: Several languages and no change
- **WHEN** the step `propose` runs in a repository with `go.mod` and `Cargo.toml` in its root, both of which have an image, also when the commit has the change that its issue names
- **THEN** the agent runs in the default image

## MODIFIED Requirements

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
