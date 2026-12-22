# Tasks

The test list, from the spec scenarios, in the order they will be taken.

## 1. Claude Code reaches the model (spec model-proxy)

- [x] 1.1 Scenario "The step's command asks the model", in its containers for real, with stand-ins for Claude Code and Anthropic
- [x] 1.2 Scenario "The job has no token"
- [x] 1.3 Scenario "Anthropic refuses the token"

## 2. The job around it (specs step-artifacts, agent-sandbox)

- [x] 2.1 Scenario "The model proxy logs a workflow command"
- [x] 2.2 The proxy stops before the patch is made, also when the command fails, and leaves nothing on the machine

## 3. The workflow and documentation

- [x] 3.1 `.github/workflows/sandbox.yaml` gives act the secret, and runs when the proxy's code changes
- [x] 3.2 Update `docs/sandbox.md`, `docs/setup.md` and `CLAUDE.md`
