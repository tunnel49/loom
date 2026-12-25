## Why

The spec runner runs every scenario of a spec. Most specs hold old scenarios in prose, 50 of them in `agent-sandbox`
alone, and one that can't run fails. So a new scenario in such a spec can't run until all the old ones are rewritten.

Task: [loom#495](https://github.com/tunnel49/loom/issues/495), part of
[loom#284](https://github.com/tunnel49/loom/issues/284).

## What Changes

- A file `old-scenarios.md` beside a spec's `spec.md` lists the spec's old scenarios. The runner passes over those, and
  reports each one as skipped.
- Every other scenario runs, so a new one that can't run fails. A spec without the file runs whole, as today.
- A name on the list that the spec doesn't have fails the run. The list then always shows what is left to rewrite.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `spec-runner`: adds the requirement "Old scenarios are passed over".

## Impact

- `internal/specrun`, with the standard library alone.
- The list is Markdown. Each line that starts with `- ` holds one scenario's name, and the rest of the file is text.
- An old scenario's name counts wherever the scenario stands: in the spec, or in a change that the test names and that
  copies it with its requirement.
- `openspec/` is closed to the agent, so an agent can't put a scenario on the list. No list is added here: each comes
  with the first change to a spec whose scenarios are to run.
- `TestSpec` in `internal/specrun` names this change, so that ci runs these scenarios on the pull request that builds
  it. The sentences they add need definitions there. The files of a change aren't in the agent's workspace, so
  plain Go tests show the same, as in `internal/specrun/specrun_test.go`.
