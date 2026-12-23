## Why

When a step fails, Temporal's page for the build doesn't show where or why. In the
[failed build of loom-e2e#55](https://github.com/tunnel49/loom/actions/runs/51433263589), every bar in the timeline is
green. The bar of the step that failed is called `StepResult` and says "Completed". The reason, "the patch changes
nothing", is only on GitHub, two pages away. Temporal is where a build is followed, so whoever looks there has to search
GitHub for what went wrong.

Task: [loom#551](https://github.com/tunnel49/loom/issues/551), part of
[loom#453](https://github.com/tunnel49/loom/issues/453).

## What Changes

- In Temporal's timeline, the bar that lasts as long as a step's run has the step's name, and is red when the step failed.
- That bar, and the build's own result, say which job failed and why.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `change-build`: "A build runs the step on its issue" and "Temporal's page says what a build does".

## Impact

- `build/` alone, and `docs/factory-loop.md`.
- The timeline shows each Activity's type and summary. Today all steps are waited for with the type `StepResult`, which
  succeeds whatever the run's conclusion is.
- A job's reason is in its annotations of the level `failure`: `GET /repos/{owner}/{repo}/check-runs/{job id}/annotations`,
  where the job's ID comes from `GET /repos/{owner}/{repo}/actions/runs/{run id}/jobs`. GitHub adds one that only says
  "Process completed with exit code 1.", which is no reason. The build's token may read both: `build.yaml` got the
  permission `checks: read` together with this proposal.
- Temporal bills each Activity, so the reason is read without one of its own.
- A build that stops a step's run waits for that run to end as cancelled. That isn't a failure of the step.
- An agent that asks a question instead of changing something also ends as "the patch changes nothing". This change
  doesn't tell that apart.
