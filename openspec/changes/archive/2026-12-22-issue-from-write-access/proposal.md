## Why

A step works on an issue only when someone with Admin or Maintain in loom was the last to write it.
Write in loom is only given to those trusted with loom's code, so it is enough for an issue's text
too. As it is, every issue an agent files must be edited by hand once before a step can work on it.

Task: [loom#365](https://github.com/tunnel49/loom/issues/365), part of
[loom#206](https://github.com/tunnel49/loom/issues/206).

## What Changes

- A step works on an issue when the last one to write it has at least the role Write in loom.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-sandbox`: "Only an issue from someone with Write in loom reaches the agent" takes the place of
  "Only an operator's issue reaches the agent"; a scenario of "A step can work on an issue" names the same
  role.

## Impact

- `internal/prepare/issue.go`, docs. Who may start loom's other agents (ADR 0007) stays as it is.
