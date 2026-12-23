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

### Requirement: Nothing that makes Anthropic reach out
The proxy SHALL forward a request only if each of its tools is a plain client tool (one with no
`type`, which the agent runs itself) and each image or document in its messages carries its own data
(a `base64` source). It SHALL refuse a request whose body it can't read. The answer to a refused
request SHALL say that Loom's model proxy refused it, and why.

#### Scenario: What Claude Code sends
- **WHEN** a request has client tools, a tool call with any input, and an image and a PDF with their own data in a tool result
- **THEN** Anthropic receives the same request

#### Scenario: A large request
- **WHEN** a request is as large as Anthropic accepts, 32 MB
- **THEN** Anthropic receives all of it

#### Scenario: A server tool
- **WHEN** a request's tools hold a web search, web fetch or code execution tool, or any other with a `type`
- **THEN** the proxy refuses it and nothing reaches Anthropic

#### Scenario: A file by URL
- **WHEN** an image or document in a message, in a tool result or inside another document has a source of type `url`
- **THEN** the proxy refuses it and nothing reaches Anthropic

#### Scenario: A body that can't be read
- **WHEN** a request's body is compressed, isn't JSON or is missing
- **THEN** the proxy refuses it and nothing reaches Anthropic

### Requirement: Only the beta features Claude Code uses
The proxy SHALL refuse a request with an `anthropic-beta` value that the pinned Claude Code doesn't
send, and the answer SHALL name that value.

#### Scenario: Claude Code's beta features
- **WHEN** a request carries the `anthropic-beta` values that the pinned Claude Code sends
- **THEN** Anthropic receives it with the same values

#### Scenario: An answer the model refused to give
- **WHEN** the model refuses to answer and Claude Code asks again, with the beta value it uses for that
- **THEN** Anthropic receives the new request, and the step goes on

#### Scenario: A large file
- **WHEN** the agent reads a large file and Claude Code has its tokens counted
- **THEN** Anthropic receives that request

#### Scenario: An unknown beta feature
- **WHEN** a request carries another value, alone, after known ones or in a second `anthropic-beta` header
- **THEN** the proxy refuses it, names the value, and nothing reaches Anthropic

#### Scenario: An MCP server
- **WHEN** a request names an MCP server for Anthropic to connect to, with the beta value that takes
- **THEN** the proxy refuses it and nothing reaches Anthropic

### Requirement: Claude Code in the agent's container reaches the model
While the step's agent runs, the act job SHALL run the model proxy with the subscription token,
and Claude Code in the agent's container SHALL reach the model through it with no setup of its own.
The job SHALL give the token to nothing but the proxy.

#### Scenario: The step's command asks the model
- **WHEN** Claude Code sends the agent's requests to the model
- **THEN** Anthropic receives them with the subscription token, the model's answers are in the job's log, and the token is neither in the agent's container nor in the log

#### Scenario: Anthropic refuses the token
- **WHEN** Anthropic answers that the token is invalid
- **THEN** the job fails, its log holds Anthropic's own message, and no patch is handed back

#### Scenario: The job has no token
- **WHEN** the act job is given no subscription token
- **THEN** the job fails before the agent's container starts, and its log names the missing secret
