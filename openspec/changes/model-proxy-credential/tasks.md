# Tasks

The test list, from the spec scenarios, in the order they will be taken. All through the real Envoy.

## 1. The model proxy (spec model-proxy)

- [x] 1.1 Scenario "A messages endpoint": each endpoint, with and without `?beta=true`, with the credential added
- [x] 1.2 Scenario "Another endpoint": one case per form
- [x] 1.3 Scenario "The agent sends its own credential": each header, and `Authorization` sent twice
- [x] 1.4 Scenario "A server that isn't Anthropic's": an unknown authority, and another name
- [x] 1.5 Scenario "A long answer"
- [x] 1.6 Scenario "The proxy can't start"
- [x] 1.7 Scenario "No credential"
- [ ] 1.8 Scenario "A request through the proxy", from the agent's container under gVisor
- [x] 1.9 Case: the token is in no command line, log or Podman secret once the proxy runs

## 2. Documentation

- [ ] 2.1 Update `docs/sandbox.md` (how Claude Code is pointed at the socket, how Envoy runs) and `CLAUDE.md`; move the two requirements and tasks 5.1 to 5.3 out of `add-agent-sandbox`
