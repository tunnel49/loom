## ADDED Requirements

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

#### Scenario: An unknown beta feature
- **WHEN** a request carries another value, alone, after known ones or in a second `anthropic-beta` header
- **THEN** the proxy refuses it, names the value, and nothing reaches Anthropic

#### Scenario: An MCP server
- **WHEN** a request names an MCP server for Anthropic to connect to, with the beta value that takes
- **THEN** the proxy refuses it and nothing reaches Anthropic
