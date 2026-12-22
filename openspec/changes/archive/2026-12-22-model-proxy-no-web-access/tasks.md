# Tasks

The test list, from the spec scenarios, in the order they will be taken. All through the real Envoy.

## 1. What the proxy forwards (spec model-proxy)

- [x] 1.1 Scenario "A server tool": web search, web fetch, code execution, an unknown type, and one after a client tool
- [x] 1.2 Scenario "A file by URL": in a message, in a tool result, inside another document
- [x] 1.3 Scenario "A body that can't be read": compressed, not JSON, missing
- [x] 1.4 Scenario "What Claude Code sends", unchanged at Anthropic
- [x] 1.5 Scenario "A large request"
- [x] 1.6 Scenario "An unknown beta feature": alone, after known ones, in a second header
- [x] 1.7 Scenario "An MCP server"
- [x] 1.8 Scenario "Claude Code's beta features"

## 2. Documentation

- [x] 2.1 Update `docs/sandbox.md` and `CLAUDE.md`; move the two requirements and tasks 5.4 to 5.7 out of `add-agent-sandbox`
