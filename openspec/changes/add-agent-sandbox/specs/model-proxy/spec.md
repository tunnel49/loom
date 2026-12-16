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
The proxy SHALL refuse a request holding a server tool, `mcp_servers`, or a content source that
isn't inline data, at any depth, however the JSON is written.

#### Scenario: A server tool
- **WHEN** a request's tools hold a web search, web fetch or code execution tool
- **THEN** the proxy refuses it and nothing reaches Anthropic

#### Scenario: An escaped field name
- **WHEN** a request holds `"mcp_servers"`, or a key twice
- **THEN** the proxy refuses it

#### Scenario: A URL source inside a tool result
- **WHEN** a tool result holds an image or document whose source is a URL or a file
- **THEN** the proxy refuses it

### Requirement: Only known fields, sent as checked
The proxy SHALL refuse a request with an unknown field or block type, invalid UTF-8, a
compressed body, a model outside its allow-list or `max_tokens` over its ceiling, and SHALL
forward exactly the request it checked.

#### Scenario: A new field
- **WHEN** a request holds a top-level field the proxy doesn't know
- **THEN** the proxy refuses it with a message naming the field

#### Scenario: A compressed body
- **WHEN** a request has `content-encoding: gzip`
- **THEN** the proxy refuses it

#### Scenario: A checked request
- **WHEN** a request passes every check
- **THEN** Anthropic receives the same fields and values the proxy checked

### Requirement: A run's model use is bounded
The proxy SHALL enforce a request rate and a request cap per run, failing closed, and log every
request (method, path, model, size, status) to the run's encrypted request log.

#### Scenario: Past the cap
- **WHEN** the agent sends a request after the run's cap is reached
- **THEN** the proxy refuses it and the refusal is in the request log
