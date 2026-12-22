# agent-sandbox Specification

## Purpose

Says what an agent can see, change and reach while its step runs, and what leaves the sandbox
when it is done.

## Requirements

### Requirement: Localhost works inside the sandbox's containers
A program in the tests' container or in the agent's SHALL be able to listen on localhost and be
reached there by other programs in the same container. That localhost SHALL be the container's
own: nothing listening on the host's SHALL be reachable through it, and it SHALL open no way to
any other host.

#### Scenario: A test that starts a local server
- **WHEN** the agent asks for the tests and one of them starts a server on `127.0.0.1` and connects to it
- **THEN** the connection succeeds and the test gets the server's answer

#### Scenario: A local server in the agent's container
- **WHEN** a program in the agent's container listens on `127.0.0.1` and another one there connects to it
- **THEN** the connection succeeds and the second gets the first one's answer

#### Scenario: A server on the host's localhost
- **WHEN** a program in either container connects to a port on `127.0.0.1` where a server on the host listens
- **THEN** the connection fails and the host's server sees none

#### Scenario: Another host
- **WHEN** a program in either container connects to an IP address outside its container
- **THEN** the connection fails
