## Why

When a step fails, Temporal's page for the build doesn't show where or why. In the
[failed build of loom-e2e#55](https://github.com/tunnel49/loom/actions/runs/51433263589), every bar in the timeline is
green. The bar of the step that failed is called `StepResult` and says "Completed". The reason, "the patch changes
nothing", is only on GitHub, two pages away. Temporal is where a build is followed, so whoever looks there has to search
GitHub for what went wrong. The other bars have the names of functions in the code, such as `StartStep`, which mean
nothing to anyone who doesn't know the code. The page also says "15 retried", though nothing went wrong: the build asks
every 30 seconds whether the step's run has ended, and each "not yet" is a failed try.

Task: [loom#551](https://github.com/tunnel49/loom/issues/551), part of
[loom#453](https://github.com/tunnel49/loom/issues/453).

## What Changes

- In Temporal's timeline, the bar that lasts as long as a step's run has the step's name, and is red when the step failed.
- That bar links the step's run, also while it still runs. The bar that starts the run links what the run works on.
- That bar, and the build's own result, say which job failed and why.
- A build waits for a step's run within a single try, so that only something that went wrong is shown as a retry.
- Every bar has a name that someone who doesn't know the code understands:

| Today | After |
|---|---|
| StartStep • Start implement loom-e2e#55 | Start the GitHub run • implement loom-e2e#55, which links the issue |
| StartStep • Start review loom-e2e#55 | Start the GitHub run • review loom-e2e PR 56, which links the pull request |
| StepResult • Wait for implement loom-e2e#55 | Implement • loom-e2e#55, GitHub run, which links the run |
| StepResult • Wait for review loom-e2e#55 | Review • loom-e2e#55, GitHub run, which links the run |
| OpenedPullRequest • Read which pull request was opened | Find the pull request |
| ReviewCount • Read what the review found | Count the review's findings |
| FindStep • Look for the run of implement loom-e2e#55 | Look for the GitHub run • implement loom-e2e#55 |
| StopStep • Stop implement loom-e2e#55 | Stop the GitHub run • implement loom-e2e#55 |

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `change-build`: "A build runs the step on its issue", "Temporal's page says what a build does" and what the bars of its
  timeline show.

## Impact

- `build/` alone, and `docs/factory-loop.md`.
- The timeline shows each Activity's type and, after it, its summary. A type can have spaces. A Markdown link in the
  summary shows as a link; a summary holds at most 200 bytes, and is set before the Activity starts. Today all steps are waited for with the type `StepResult`, which
  succeeds whatever the run's conclusion is.
- A job's reason is in its annotations of the level `failure`: `GET /repos/{owner}/{repo}/check-runs/{job id}/annotations`,
  where the job's ID comes from `GET /repos/{owner}/{repo}/actions/runs/{run id}/jobs`. GitHub adds one that only says
  "Process completed with exit code 1.", which is no reason. The build's token may read both: `build.yaml` got the
  permission `checks: read` together with this proposal.
- What Temporal shows of another flow follows the same rules: no function's name, and not the word "step", which is ours.
- Temporal bills each Activity, each retry and each heartbeat that reaches it, and a build isn't to cost more than today.
  So the reason is read without an Activity of its own, and heartbeats reach Temporal no more often than every 30 seconds.
- Without heartbeats, Temporal wouldn't notice that the job which waits is lost, and the Activity wouldn't learn that
  its build was cancelled.
- A build that stops a step's run waits for that run to end as cancelled. That isn't a failure of the step.
- An agent that asks a question instead of changing something also ends as "the patch changes nothing". This change
  doesn't tell that apart.
