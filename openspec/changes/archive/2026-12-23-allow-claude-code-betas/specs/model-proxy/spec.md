## MODIFIED Requirements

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
