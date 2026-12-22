# model-proxy Specification

## Purpose

Says which model requests the agent's model proxy lets through to Anthropic, with the
credential added outside the sandbox.

## Requirements

### Requirement: The credential is added outside the sandbox
The model proxy SHALL add the model credential to each request it forwards. The credential
SHALL never be readable inside the agent's container, and a credential the agent sends SHALL never
reach Anthropic. The proxy SHALL send the credential only to a server that proves it is
Anthropic's.

#### Scenario: A request through the proxy
- **WHEN** the agent, in its container with no network, sends a model request with no credential
- **THEN** Anthropic receives it with the subscription token, and the agent gets Anthropic's answer

#### Scenario: The agent sends its own credential
- **WHEN** the agent sends a request with its own `Authorization` or `x-api-key` header, or a cookie
- **THEN** Anthropic receives only the proxy's credential

#### Scenario: A server that isn't Anthropic's
- **WHEN** the server that answers for Anthropic has no valid certificate for `api.anthropic.com`
- **THEN** it receives no request and no credential, and the agent gets an error

### Requirement: Only the messages endpoints
The proxy SHALL forward only `POST /v1/messages` and `POST /v1/messages/count_tokens`, with no
query but `beta=true`.

#### Scenario: A messages endpoint
- **WHEN** the agent sends `POST` to either of the two, with or without `?beta=true`
- **THEN** Anthropic receives it at the same path and query

#### Scenario: Another endpoint
- **WHEN** the agent sends `GET /v1/files`, `GET /v1/messages`, `POST /v1/messages/batches`, another query, or a path with `//`, `%2F` or `..`
- **THEN** the proxy refuses it, the answer says that Loom's model proxy did, and nothing reaches Anthropic

### Requirement: Answers are streamed
The proxy SHALL pass each part of an answer on as Anthropic sends it, for as long as the answer
takes.

#### Scenario: A long answer
- **WHEN** Anthropic streams an answer for longer than the proxy's usual time limit for a request
- **THEN** the agent gets the first part while the rest is still to come, and then all of it

### Requirement: A proxy that can't start fails the step
When the proxy can't start, the step SHALL fail before the agent starts, with the proxy's own
message in its log.

#### Scenario: The proxy can't start
- **WHEN** the proxy stops before it accepts requests
- **THEN** starting it fails, and the log holds the reason it gave

#### Scenario: No credential
- **WHEN** the proxy is given no model credential
- **THEN** starting it fails, with a message that names the missing secret
