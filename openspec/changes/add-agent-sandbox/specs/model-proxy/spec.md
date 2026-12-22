# Spec Delta

## Purpose

Says which model requests the agent's model proxy lets through to Anthropic, with the
credential added outside the sandbox.

## ADDED Requirements

### Requirement: Only the beta features the CLI uses
The proxy SHALL refuse a request with an `anthropic-beta` value that the pinned CLI doesn't send.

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
