## Why

Nothing looks at the factory's pull requests before a person does. In a trial on 62 of our merged pull
requests, the question "when this change first runs for real, what will fail?" found 26 of the 51 defects that
later showed up live, and 20 of the 21 findings it called blocking were real.

Task: [loom#448](https://github.com/tunnel49/loom/issues/448), part of
[loom#169](https://github.com/tunnel49/loom/issues/169). The build that runs the step after `implement` is
[loom#449](https://github.com/tunnel49/loom/issues/449).

## What Changes

- A step `review` in the sandbox. Its agent reads one commit and what it changed, and hands back findings in place
  of a patch. It can change nothing.
- A step's definition can say that its result is findings, and which model its agent runs on.
- Finalize checks the findings' form, shows them on the run page and hands on how many there are of each weight.

## Capabilities

### New Capabilities

- `review-step`: what the review step's agent is asked for, what it sees, and what it hands back.

### Modified Capabilities

- `step-result`: adds "Findings are checked and shown" and "A run hands on what its review counted".
- `step-artifacts`: modifies "Every artifact is encrypted" and "The act job hands back the step's patch", which holds
  for a step whose result is a patch.
- `agent-sandbox`: modifies "Every step's agent gets loom's prompt". The one there is speaks of a patch and a report,
  which a review has neither of.

## Impact

- `internal/definition`, `internal/prepare`, `internal/act`, `internal/finalize`, `config/sandbox/`, `sandbox.yaml`
  and `finalize.yaml`. The artifact `patch` is now called `result`, since it can hold either.
- The findings are on the public run page and in the act job's public log. So the step is for loom-e2e's changes only,
  until it is settled where loom's findings go.
- `docs/sandbox.md` and `docs/factory-loop.md`.
