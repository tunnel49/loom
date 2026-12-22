# Tasks

The test list, from the spec scenarios, in the order they will be taken.

## 1. The step's instructions (spec agent-sandbox)

- [x] 1.1 Scenario "A step without instructions"

## 2. The agent (specs agent-sandbox, model-proxy)

- [x] 2.1 Scenario "The agent works on its instructions": the step's instructions reach Claude Code
- [x] 2.2 Scenario "Claude Code's beta features" (spec model-proxy, unchanged): the one it sends when it logs every step
- [x] 2.3 Scenarios "The agent works on its instructions" and "The step's command asks the model", in the containers for real, with the pinned Claude Code and a stand-in for Anthropic
- [x] 2.4 Scenario "Anthropic refuses the token", the same way
- [x] 2.5 Scenario "An agent that never finishes", the same way

## 3. The trial step and documentation

- [x] 3.1 `config/sandbox/trial.yaml` gives its agent a small change to make
- [x] 3.2 Update `docs/sandbox.md`, `CLAUDE.md` and the workflow's header
