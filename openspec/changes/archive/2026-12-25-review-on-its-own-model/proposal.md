## Why

When the API refuses a request for safety twice, Claude Code goes on with another model by itself and ends well. Measured
on 2026-12-24 against a fake API with the pinned version 2.1.352: with `claude-fable-5-2` and with `claude-opus-5-6` the
answer then comes from `claude-opus-4-8`. Loom doesn't look at which model answered, so the findings are commented as those
of the reviewer that refused. That spoils what two models are asked the same question for: to see what each one finds.
Loom's own code is about sandboxes and credentials, the kind of content that such refusals are mostly about.

Task: [loom#656](https://github.com/tunnel49/loom/issues/656), part of
[loom#169](https://github.com/tunnel49/loom/issues/169).

## What Changes

- A review stays on the model that its definition names. When that model refuses, the review fails and says so.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `review-step`: adds "A review stays on the model it names".

## Impact

- `internal/act` and `docs/sandbox.md`.
- Claude Code gets the setting [`switchModelsOnFlag`](https://code.claude.com/docs/en/model-config) as `false`, through
  `--settings`, for a step whose result is findings. Measured with 2.1.352: the last line then has `stop_reason`
  `refusal` and `is_error` true, and the exit code is 1.
- A build goes on without that reviewer, with the warning it already gives for a review that failed.
- The other steps' command stays as it is: what they hand back is reviewed whichever model wrote it, and a build that
  stops costs more.
