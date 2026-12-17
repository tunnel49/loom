# Spec Delta

## Purpose

Keeps what an agent step produces (workspace, patch, facts, and the output of a step that read
anything non-public) away from third parties in a public repository, and keeps the agent's output
from acting on the workflow.

## ADDED Requirements

### Requirement: Every artifact is encrypted
Every artifact a step uploads SHALL be encrypted with a key no one outside the pipeline's
trusted jobs can use; no key SHALL be stored in GitHub.

#### Scenario: Downloading a run's artifacts
- **WHEN** anyone signed in to GitHub downloads a step's artifacts
- **THEN** none of them is plaintext

### Requirement: Only trusted jobs on main can decrypt
Decryption SHALL be possible only to the pipeline's trusted jobs running from `main`.

#### Scenario: A workflow from another branch
- **WHEN** a workflow run from a branch other than `main` asks for the key
- **THEN** it is refused

### Requirement: Nothing from the agent acts on the workflow
The agent's output and `run-tests` output SHALL reach the job log only as text that no line can
turn into a workflow command; for a step that read anything non-public they SHALL go only to
encrypted artifacts.

#### Scenario: The agent prints a workflow command
- **WHEN** the agent or a test prints `::set-output name=x::y` or `::add-mask::`
- **THEN** the line is in the job log as text, and no output or mask is set

#### Scenario: Output of a step that read anything non-public
- **WHEN** a step that read a private repository finishes
- **THEN** the job log holds none of the agent's or `run-tests`' output, and the encrypted artifacts hold it

#### Scenario: No job output from the agent
- **WHEN** a step finishes
- **THEN** the sandbox job sets no job output derived from the agent, and the agent's summary reaches later jobs only inside the encrypted artifacts
