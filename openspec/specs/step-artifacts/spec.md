# step-artifacts Specification

## Purpose

Says how a step's jobs hand their files on, and keeps those files away from third parties in a
public repository.

## Requirements

### Requirement: Every artifact is encrypted
Every artifact a step uploads SHALL be encrypted with a key no one outside the pipeline's trusted jobs can use; no key SHALL
be stored in GitHub. There are five exceptions. The one that names the pull request and commit SHALL hold nothing that isn't
public there. The one that counts a review's findings SHALL hold nothing of what they say. Those with a checked answer, checked
Tasks or an agent's reason SHALL hold only what is meant for public issues, and a comment's address.

#### Scenario: Downloading a run's artifacts
- **WHEN** anyone signed in to GitHub downloads a step's artifacts
- **THEN** none of them is plaintext but `pull-request`, which says only what is public on the pull request, `review`, which only counts findings, `answer`, which holds the checked answer and the address of a public comment, `tasks`, which holds the Story's cases, why it is turned down if it is, the checked Tasks and what is unclear, and `no-change`, which holds the reason why the step `propose` wrote nothing

### Requirement: The prepare job hands on the step's commit
The prepare job SHALL upload the files of the commit the step works on, the step's definition
from loom's `main` and the issue the step works on, if any, and SHALL give the SHA-256 of the packed
files as a job output. The commit SHALL be one of the repository the step is started for, the latest
on its `main` unless another is named. When it can't encrypt them it SHALL upload nothing.

#### Scenario: A step's commit
- **WHEN** the prepare job runs for a step and a commit
- **THEN** a job that may use the key gets from its artifact that commit's files, whose SHA-256 is the job's output, and the step's definition

#### Scenario: A step in another repo
- **WHEN** a step is started by hand for another repository than loom, with no commit named
- **THEN** the files handed on are those of the latest commit on that repository's `main`, and the step's definition is still the one on loom's `main`

#### Scenario: Cloud KMS refuses
- **WHEN** Cloud KMS refuses to encrypt for the prepare job
- **THEN** the job fails, its log holds Cloud KMS's own message, and nothing is uploaded

### Requirement: The act job opens the workspace prepare packed
The act job SHALL unpack the files of the commit that the prepare job of the same run packed, and
SHALL unpack nothing when it can't decrypt them or when their SHA-256 isn't the one the prepare job
gave.

#### Scenario: The run's workspace
- **WHEN** the act job runs after the prepare job
- **THEN** it has the files prepare packed, at their paths, with their content and executable bits

#### Scenario: Cloud KMS refuses to decrypt
- **WHEN** Cloud KMS refuses to decrypt for the act job
- **THEN** the job fails, its log holds Cloud KMS's own message, and nothing is unpacked

#### Scenario: Not the files prepare packed
- **WHEN** the SHA-256 of the decrypted files isn't the prepare job's output
- **THEN** the job fails, its log names both SHA-256 values, and nothing is unpacked

### Requirement: The act job hands back the step's patch
When the command of a step whose result is a patch has succeeded, the act job SHALL upload its workspace's changes as a
patch, and the agent's report if any; from `implement` also the last result of the tests that ran by themselves, from `fix` the answers
to the reviewers' threads, and from `propose` and `record` the pull request's title, What and Why. All SHALL be encrypted, and nothing
else of the workspace or the agent's output uploaded. When it can't encrypt them it SHALL upload nothing.

#### Scenario: The step's changes
- **WHEN** the step's command has changed a writable file and stopped
- **THEN** a job that may use the key gets from the act job's artifact a patch with that change, and the artifact isn't plaintext

#### Scenario: Cloud KMS refuses to encrypt the patch
- **WHEN** Cloud KMS refuses to encrypt for the act job
- **THEN** the job fails, its log holds Cloud KMS's own message, and nothing is uploaded

#### Scenario: The agent's report is handed on
- **WHEN** the agent has changed a file and ended with a report
- **THEN** a job that may use the key gets the patch and the report, word for word, from the act job's artifact, and neither is plaintext there

#### Scenario: A fix's answers are handed on
- **WHEN** the agent of the step `fix` has changed a file and handed back a report and answers to two threads
- **THEN** a job that may use the key gets the patch, the report and both answers from the act job's artifact, and none is plaintext there

#### Scenario: The texts for a pull request are handed on
- **WHEN** the agent of the step `propose` or `record` has changed a file and handed back a report, a title, a What and a Why
- **THEN** a job that may use the key gets the patch, the report and the three texts, word for word, from the act job's artifact, and none is plaintext there

#### Scenario: The tests' result is handed on
- **WHEN** the agent of the step `implement` has changed a file, and the tests that then ran by themselves had a result
- **THEN** a job that may use the key gets the patch and that result from the act job's artifact, and neither is plaintext there

### Requirement: The patch is made in a container of its own
The act job SHALL make the patch in a container other than the agent's, under gVisor, started
once the agent's has stopped. That container SHALL have no network and SHALL be able to read the
workspace but not change it. Nothing in the workspace SHALL change how the patch is made. When the
patch can't be made, the job SHALL fail and upload nothing.

#### Scenario: Files that would change how git works
- **WHEN** the agent adds an ignore file that names one of its new files, and attributes that call for a filter
- **THEN** the patch holds all of them as the agent wrote them, and no filter runs

#### Scenario: A file the agent made unreadable
- **WHEN** the agent adds a file, in a folder of its own, and takes away every permission on both
- **THEN** the patch holds that file with its content

#### Scenario: The patch can't be made
- **WHEN** the container that makes the patch fails
- **THEN** the job fails, its log holds the reason that container gave, and nothing is uploaded

### Requirement: The containers' output is only text in the job's log
What the agent's container, the patch's and the model proxy print SHALL be in the act job's log
unchanged, and no line of it SHALL act as a GitHub workflow command. The job's own messages after it
SHALL still act as the commands they are.

#### Scenario: The agent prints a workflow command
- **WHEN** the agent's container prints lines that are GitHub workflow commands, one that sets an error and one that stops the reading of commands among them
- **THEN** the lines are in the job's log as printed, and none of them acts

#### Scenario: The agent makes a folder named like a workflow command
- **WHEN** the container that makes the patch prints the name of a folder the agent made, and a line of that name is a workflow command
- **THEN** the name is in the job's log, and it doesn't act

#### Scenario: The job fails after the agent's output
- **WHEN** the agent's container prints an unfinished line and exits with an error
- **THEN** the job's own message that the command failed is an error on the run page

#### Scenario: The model proxy logs a workflow command
- **WHEN** the model proxy's log holds a workflow command, such as in the path of a request the agent sent
- **THEN** it is in the job's log, and it doesn't act

### Requirement: A short Cloud KMS outage doesn't cost a run
A step's jobs SHALL call Cloud KMS again when it is unavailable or doesn't answer, and SHALL give up within
a minute. They SHALL NOT call it again when it refuses.

#### Scenario: Cloud KMS is unavailable for a moment
- **GIVEN** Cloud KMS answers `503` to the first two calls and works after that
- **WHEN** a file is encrypted, or a file encrypted earlier is decrypted
- **THEN** it succeeds

#### Scenario: Cloud KMS stays unavailable
- **GIVEN** Cloud KMS answers `503` to every call
- **WHEN** a file is encrypted or decrypted
- **THEN** it fails within a minute, with Cloud KMS's own status and message

#### Scenario: Cloud KMS refuses a call
- **GIVEN** Cloud KMS answers `403`
- **WHEN** a file is encrypted or decrypted
- **THEN** it fails after one call, with Cloud KMS's own status and message

#### Scenario: Cloud KMS never answers
- **GIVEN** Cloud KMS takes a call and never answers it
- **WHEN** a file is encrypted or decrypted
- **THEN** it fails within a minute, and says that Cloud KMS didn't answer

### Requirement: The Go modules a commit needs come with it
Unless the step's definition asks for Rust packages, the prepare job SHALL hand on, beside the commit's files and for every
`go.mod` in the commit that the definition opens, the Go modules that it names and the code of its module needs, each
checked against the `go.sum` beside it. When it can't, it SHALL upload nothing.

#### Scenario: A commit that needs another module
- **WHEN** the prepare job runs for a step that opens `go.mod`, and a commit whose code uses another module
- **THEN** that module's code is among the files handed on, where Go finds it with no network

#### Scenario: A commit with two Go modules
- **WHEN** the prepare job runs for a step that opens `go.mod` and `build/go.mod`, and a commit where the code of each uses another module
- **THEN** what each needs is among the files handed on, where Go finds it with no network from that module's folder

#### Scenario: A step that opens one of two Go modules
- **WHEN** the prepare job runs for a step that opens `go.mod` and not `build/go.mod`, and a commit that has both
- **THEN** it hands on what the module in the root needs, and downloads nothing for the one in `build/`

#### Scenario: A module that isn't the one in go.sum
- **WHEN** a module that the commit needs isn't the one its `go.sum` names
- **THEN** the job fails, its log holds Go's own message, and nothing is uploaded

#### Scenario: A module that can't be had
- **WHEN** a module that the commit needs can't be downloaded
- **THEN** the job fails, its log holds Go's own message, and nothing is uploaded

#### Scenario: A step that doesn't open go.mod
- **WHEN** the prepare job runs for a step that doesn't open `go.mod`
- **THEN** it downloads no module, and hands on the commit's files alone

### Requirement: A long run's result isn't lost
The act job SHALL hand on what a step made however long its agent worked, also when the job's sign-in to Google Cloud has
run out by then. When Cloud KMS refuses to encrypt for the job, the job SHALL fail before the agent starts.

#### Scenario: The sign-in runs out while the agent works
- **WHEN** Cloud KMS works until the agent starts and answers `401` to every call after that, and the agent changes a file and ends with a report
- **THEN** the job succeeds, and a job that may use the key gets the patch and the report, word for word, from the act job's artifact

#### Scenario: The sign-in runs out during a review
- **WHEN** Cloud KMS works until the agent starts and answers `401` to every call after that, and the step's result is findings
- **THEN** the job succeeds, and a job that may use the key gets the findings from the act job's artifact

#### Scenario: Cloud KMS refuses before the agent starts
- **WHEN** Cloud KMS decrypts for the act job and refuses to encrypt for it
- **THEN** the job fails, its log holds Cloud KMS's own message, no agent was started, and nothing is uploaded

### Requirement: The Rust packages a commit needs come with it
When the step's definition asks for them with `packages: cargo`, the prepare job SHALL hand on, beside the commit's
files, the packages from outside the repository that the `Cargo.lock` in its root names, each checked against its hash
there. They SHALL come from crates.io alone. When the job can't hand on every file of them, it SHALL upload nothing.

#### Scenario: A commit that needs a package
- **WHEN** the prepare job runs for a step whose definition asks for Rust packages, and a commit whose `Cargo.lock` names a package from crates.io
- **THEN** that package's files are among the files handed on, under `vendor/` in the root

#### Scenario: A commit that needs no package
- **WHEN** the `Cargo.lock` of the commit names only the repository's own crates
- **THEN** the job succeeds, and hands on the commit's files alone

#### Scenario: A package from somewhere else
- **WHEN** the `Cargo.lock` of the commit names a package from a git address, or from another registry than crates.io
- **THEN** the job fails, its log names that source, no package is fetched, and nothing is uploaded

#### Scenario: A Cargo.lock that isn't written as Cargo writes it
- **WHEN** the `Cargo.lock` of the commit holds the line `"source" = "\u0067it+https://example.com/a"`, which Cargo reads as a git address
- **THEN** the job fails, its log holds that line and its number, no package is fetched, and nothing is uploaded

#### Scenario: A package that isn't the one in Cargo.lock
- **WHEN** Cargo refuses a package because its hash isn't the one in `Cargo.lock`
- **THEN** the job fails, its log holds Cargo's own message, and nothing is uploaded

#### Scenario: A package that can't be had
- **WHEN** a package can't be downloaded, or `Cargo.lock` doesn't fit the `Cargo.toml` files of the commit
- **THEN** the job fails, its log holds Cargo's own message, and nothing is uploaded

#### Scenario: A package with a file named like a secret
- **WHEN** a package that the commit needs holds the file `tests/server.pem`
- **THEN** the job fails, its log names that file with its path under `vendor/`, and nothing is uploaded

#### Scenario: A definition that doesn't ask for them
- **WHEN** the prepare job runs for a step that opens every file and doesn't ask for Rust packages, and a commit with a `Cargo.lock` and no `go.mod`
- **THEN** it fetches no package, and hands on the commit's files alone

#### Scenario: A repository with Go and Rust
- **WHEN** the prepare job runs for a commit with a `go.mod` and a `Cargo.lock` in its root that each need a package, once for a step that asks for Rust packages and once for one that opens `go.mod` and doesn't ask
- **THEN** the first gets the Rust package under `vendor/` and no Go module, and the second the Go module and no Rust package

### Requirement: A commit doesn't decide how its Rust packages are fetched
The commit's Cargo settings and the Rust toolchain that it names SHALL have no effect on where the prepare job gets packages
from, nor on what runs in that job. The packages SHALL take the place of whatever the commit has at `vendor`, and the job
SHALL change nothing outside the commit's folder on its account.

#### Scenario: A commit with its own settings
- **WHEN** the commit's `.cargo/config.toml` names another place for the packages of crates.io, and its `rust-toolchain.toml` names a toolchain that the runner doesn't have
- **THEN** the prepare job starts Cargo where it finds neither file and with the runner's own toolchain named, and hands on both files unchanged beside the packages

#### Scenario: A commit whose vendor is a link
- **WHEN** the commit needs a package, and its `vendor` is a link to a folder outside the commit that holds a file
- **THEN** the package's files are handed on under `vendor/`, and the folder outside holds that file and nothing new

#### Scenario: A commit with a vendor folder of its own
- **WHEN** the commit needs a package, and has a folder `vendor/` with a changed copy of that package and another file
- **THEN** the package is handed on as crates.io has it, and the other file isn't handed on
