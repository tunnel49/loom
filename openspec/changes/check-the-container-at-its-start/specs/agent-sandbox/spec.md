## ADDED Requirements

### Requirement: The agent starts only in a container that passes every check
Just before Claude Code starts, the act job SHALL check the container it starts in, from inside and as the agent, for every Step and in either
image. Claude Code SHALL start only when every check passes. Otherwise the job SHALL fail and hand back nothing. A check that can't be made
SHALL count as failed. All checks SHALL run, and the job's log SHALL say of each, by its name, whether it passed, and if not, what was found. It
SHALL show nothing else of the container.

#### Scenario: Every check passes
- **WHEN** the kernel's release in the agent's container is `4.19.0-gvisor`, the agent is user 64000 in the groups 64000 and 0 with `no_new_privs` on and no capabilities, and there is neither a program `sudo` nor Docker's socket
- **THEN** the log says that the checks for gVisor, root, capabilities, sudo and Docker passed, and after that Claude Code starts in that container and is told its instructions

#### Scenario: Two checks fail
- **WHEN** the container doesn't run under gVisor and has a program `sudo`, and the other checks pass
- **THEN** Claude Code doesn't start, the job fails, and its log names both checks as failed, each with its reason, and the other three as passed, and holds nothing of the container's environment but the path of `sudo`

#### Scenario: A check that can't be made
- **WHEN** the agent's user ids and capabilities can't be read in its container
- **THEN** Claude Code doesn't start, the job fails, and its log says that the checks for root and capabilities failed because these couldn't be read

#### Scenario: A Step that has no tests run, in the image for Rust
- **WHEN** the act job runs for a Step whose definition names the image for Rust and no folders with tests
- **THEN** the container is checked as for any other Step before Claude Code starts

### Requirement: The agent's container runs under gVisor
The check for gVisor SHALL pass only when the kernel's release in the agent's container, which `uname -r` gives, ends in `-gvisor`.

#### Scenario: A container without gVisor
- **WHEN** the kernel's release in the agent's container is `6.17.0-1010-azure`
- **THEN** Claude Code doesn't start, the job fails, and its log says that the container doesn't run under gVisor, and names that release

### Requirement: The agent isn't root and can't become it
The check for root SHALL fail when one of the agent's user ids (real, effective, saved or file system) is 0, or when `no_new_privs` is off for it,
since a setuid program in the image could then make it root. Group 0 SHALL NOT count as root: it is the workspace group.

#### Scenario: The agent is root
- **WHEN** one of the agent's four user ids in its container is 0
- **THEN** Claude Code doesn't start, the job fails, and its log says that the agent is root

#### Scenario: The agent can become root
- **WHEN** the agent is user 64000 in its container, and `no_new_privs` is off
- **THEN** Claude Code doesn't start, the job fails, and its log says that the agent can become root, since `no_new_privs` is off

### Requirement: The agent has no capabilities
The check for capabilities SHALL pass only when all five of the agent's capability sets are empty: inheritable, permitted, effective, bounding and
ambient.

#### Scenario: One capability is left
- **WHEN** one of the agent's five capability sets is `0000000000002000`, which is `CAP_NET_RAW`, and the other four are empty
- **THEN** Claude Code doesn't start, the job fails, and its log says that the agent has capabilities, and names that set and its value

### Requirement: The agent's container holds neither sudo nor Docker
The check for sudo SHALL fail when a program `sudo` is on the agent's `PATH`, whether or not it would work. The check for Docker SHALL fail when
Docker's socket, `/var/run/docker.sock`, is in the container, whether or not it answers.

#### Scenario: sudo in the container
- **WHEN** there is a program `sudo` in a folder on the agent's `PATH`
- **THEN** Claude Code doesn't start, the job fails, and its log says that the agent reaches sudo, and names the program's path

#### Scenario: Docker's socket in the container
- **WHEN** `/var/run/docker.sock` is in the agent's container
- **THEN** Claude Code doesn't start, the job fails, and its log says that the agent reaches Docker, and names that path
