## Why

The factory's agents share one Claude subscription with everything else that uses it. When its 5-hour limit is used up
while a step runs, the agent stops, the step fails and the build ends as failed. Nothing is wrong with the change, and
the same step would work a few hours later. But someone has to notice, wait for the reset and start the build again, and
at night nobody does.

Task: [loom#589](https://github.com/tunnel49/loom/issues/589), part of
[loom#453](https://github.com/tunnel49/loom/issues/453).

## What Changes

- The act job's error says that Claude's limit stopped the agent, and when the limit resets.
- A build waits for that time and then runs the step once more.
- When the limit resets in more than 5 hours, as the weekly one mostly does, the build fails and says when.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-sandbox`: adds "The act job says when Claude's limit stopped its agent".
- `change-build`: modifies "A build starts its step at most once", and adds "A build waits for Claude's limit to reset".

## Impact

- `internal/act`, `build/` and `docs/factory-loop.md`. The two are Go modules of their own, and the sentence in the job's
  error is all they share. A build already reads the errors of a step's failed job. No workflow file changes.
- What Claude Code prints when a limit stops it, one JSON object on one line among the others:
  `{"type":"rate_limit_event","rate_limit_info":{"status":"rejected","resetsAt":1798095600,"rateLimitType":"five_hour"}}`.
  `resetsAt` is in seconds since 1970, and can be missing. `status` is `allowed` or `allowed_warning` otherwise. The line can
  come more than once, and Claude Code can go on after a `rejected` one. No run of the factory has hit the limit yet, so
  this is from the types that Anthropic publishes with its Agent SDK, not from a log.
- GitHub's clock, Temporal's and Anthropic's differ a little, so the build starts the step a minute after the reset.
- The step starts from the beginning: `implement` on the newest commit of `main`, a review on the same commit as before.
  What the stopped agent did is lost.
  It has opened no pull request, since a failed act job hands on nothing.
- Temporal ends a flow after 6 hours today. With the waits a build needs up to 16.
- The job that runs a build ends after 6 hours at the latest. A build that still waits then stays open, and the next job
  for that repository goes on with it, as after any lost job.
- While a build waits, the next one for that repository waits too. It would hit the same limit.
- The flow `review` runs its step as a build does, and waits too. The flow `propose` doesn't: its own spec says that it never
  runs its step again.
