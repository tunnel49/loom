## Why

More effort finds more faults in a review, and what an agent makes today is whatever Claude Code picks for its model.
Measured on 2026-12-24 with the pinned version 2.1.352, `claude-opus-5-6` gets `high`, only because that version doesn't know
the model. The next one, 2.1.357, gives it `medium`. So an update of the agent's image would weaken every review, and nothing
would show it. Fable, which is to review as well, gets `medium` in both.

Task: [loom#611](https://github.com/tunnel49/loom/issues/611), part of
[loom#169](https://github.com/tunnel49/loom/issues/169).

## What Changes

- A step's definition can name the effort its agent makes.
- `config/sandbox/review.yaml` names `high`, which is what the review step gets today.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-sandbox`: adds "A definition can name its agent's effort".
- `review-step`: adds "The review step makes a high effort".

## Impact

- `internal/definition`, `internal/act`, `config/sandbox/review.yaml` and `docs/sandbox.md`.
- Claude Code takes the level as `--effort`, one of `low`, `medium`, `high`, `xhigh` and `max`. It passes over one that it
  doesn't know and takes its default, so the definition has to be refused for it.
- The model proxy lets it through already: the level goes in the request's body, and the beta value it comes with is on the
  proxy's list.
- The other steps name no effort, and their command stays as it is.
