# Spec Delta

## Purpose

Keeps what an agent step produces (workspace, patch, facts, transcript, request log) away from
third parties in a public repository, and keeps one run's files from being used in another.

## ADDED Requirements

### Requirement: Every artifact is encrypted
Every artifact a step uploads SHALL be encrypted with a key no one outside the pipeline's
trusted jobs can use; no key SHALL be stored in GitHub.

#### Scenario: Downloading a run's artifacts
- **WHEN** anyone signed in to GitHub downloads a step's artifacts
- **THEN** none of them is plaintext

### Requirement: An artifact opens only in its own run and role
An artifact SHALL be bound to its run, attempt, the step's input and its role (patch, facts,
transcript, log); one used in another run or role SHALL fail to open, failing the step.

#### Scenario: Another run's patch
- **WHEN** finalize is given a patch encrypted in another run or attempt
- **THEN** it fails to open, and the step fails

#### Scenario: A transcript passed off as a patch
- **WHEN** finalize is given the run's transcript in place of its patch
- **THEN** it fails to open as a patch, and the step fails

### Requirement: Only trusted jobs on main can decrypt
Decryption SHALL be possible only to the pipeline's trusted jobs running from `main`, and the
credential for it SHALL exist only in the steps that encrypt or decrypt, outside every container
that runs the agent's or the tree's code.

#### Scenario: A workflow from another branch
- **WHEN** a workflow run from a branch other than `main` asks for the key
- **THEN** it is refused

### Requirement: Nothing from the agent in the job log
The job log SHALL hold only a fixed status from the sandbox and code-running jobs; the agent's
output, `run-tests` output and proxy refusals SHALL go only to encrypted artifacts, and nothing
SHALL act as a workflow command.

#### Scenario: The agent prints a workflow command
- **WHEN** the agent or a test prints `::set-output name=x::y` or `::add-mask::`
- **THEN** the line is not in the job log and no output or mask is set

#### Scenario: No job output from the agent
- **WHEN** a step finishes
- **THEN** the sandbox job sets no job output derived from the agent, and the agent's summary reaches later jobs only inside the encrypted artifacts

### Requirement: No shared cache in a run with an agent
No job in a run that holds a sandbox job SHALL restore or save an Actions cache, and no workflow
holding a secret SHALL restore one.

#### Scenario: A cache written by an escaped agent
- **WHEN** a run holds a sandbox job
- **THEN** none of its jobs restores or saves a cache entry
