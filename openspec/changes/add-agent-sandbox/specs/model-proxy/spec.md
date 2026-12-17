# Spec Delta

## Purpose

Says which model requests the agent's model proxy lets through to Anthropic, with the
credential added outside the sandbox.

## ADDED Requirements

### Requirement: The credential is added outside the sandbox
The model proxy SHALL add the model credential to each request it forwards; the credential
SHALL never be readable inside the sandbox, and a credential the agent sends SHALL never reach
Anthropic.

#### Scenario: A request through the proxy
- **WHEN** the agent sends a model request with no credential
- **THEN** Anthropic receives it with the subscription token, and the agent never sees the token

#### Scenario: The agent sends its own credential
- **WHEN** the agent sends a request with its own `Authorization` or `x-api-key` header
- **THEN** Anthropic receives only the proxy's credential

### Requirement: Only the messages endpoints
The proxy SHALL forward only `POST /v1/messages` and `POST /v1/messages/count_tokens`, with no
query but `beta=true`, and only allowed headers.

#### Scenario: Another endpoint
- **WHEN** the agent sends `GET /v1/files`, `POST /v1/messages/batches`, or a path with `//`, `%2F` or `..`
- **THEN** the proxy refuses it and nothing reaches Anthropic

#### Scenario: An unknown beta header
- **WHEN** a request carries an `anthropic-beta` value the pinned CLI doesn't send
- **THEN** the proxy refuses it

### Requirement: Nothing that makes Anthropic reach out
The proxy SHALL refuse a request that defines a server tool, has `mcp_servers`, or has a content
`source` of type `url`.

#### Scenario: A server tool
- **WHEN** a request's tools hold a web search, web fetch or code execution tool
- **THEN** the proxy refuses it and nothing reaches Anthropic

#### Scenario: An MCP server
- **WHEN** a request has an `mcp_servers` field
- **THEN** the proxy refuses it and nothing reaches Anthropic

#### Scenario: A URL source inside a tool result
- **WHEN** a tool result holds an image or document whose source is a URL
- **THEN** the proxy refuses it
