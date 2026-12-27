## Why

When the API refuses a request for safety twice, Claude Code goes on with an older model by itself and ends well. The steps
that write something keep that, since a build that stops halfway costs more. But what an older model finished looks like
any other build. Only the act job's log shows it, and GitHub deletes that after some time. So nobody can count such builds,
or see whether what they made is worse, which is what would show that keeping the switch was wrong. None of 144 sandbox runs
until 2026-12-25 switched, so the first one is to be noticed when it comes.

Task: [loom#706](https://github.com/tunnel49/loom/issues/706), part of
[loom#169](https://github.com/tunnel49/loom/issues/169).

## What Changes

- The run page names the models that answered.
- When the agent's work went on with another model after a refusal, the run page has a warning, and the agent's report starts
  with a sentence that says so. Finalize already puts the report on the pull request.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-sandbox`: adds "A run says which models answered".

## Impact

- `internal/act` and `docs/sandbox.md`. Finalize and the workflow files stay as they are.
- Claude Code's last line has `modelUsage`, an object with a key for each model that was asked, such as `claude-sonnet-5-5`.
- For each switch it prints a line of its own with `type` `system`, `subtype` `model_refusal_fallback`, `original_model` and
  `fallback_model`. Measured with 2.1.352 against a fake API: Sonnet 5.5 goes on with Sonnet 5, and Opus 5.6 and Fable 5.2 with
  Opus 4.8. A line with `subtype` `model_refusal_no_fallback` is a refusal without a switch, and isn't one of these.
- More than one model in `modelUsage` alone is no sign of a switch: Claude Code can ask a small model for something of its own.
- The sentence is the same each time but for the models, so that a search on GitHub finds every such pull request.
- A review doesn't switch, by the change `review-on-its-own-model`. Neither change needs the other.
