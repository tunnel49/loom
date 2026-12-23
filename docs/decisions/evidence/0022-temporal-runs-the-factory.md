# Evidence for 0022: why Temporal, and why its Worker runs in Actions

The research behind [0022](../0022-temporal-runs-the-factory.md), 2026-12-23.

## Why not GitHub alone any more
[0001](../0001-github-as-orchestrator.md) named what would make us look again: pipelines of several
steps, labels as fragile bookkeeping, and lost events. The factory being built has all three: one change
takes several agent steps, each in jobs of its own, and has to survive any of them ending early
([factory-loop.md](../../factory-loop.md)). GitHub also starts scheduled workflows here only a few times
a day, so nothing that has to happen on time can rest on a cron line.

## Reading the run, or being called back
Tried on Temporal's dev server with a fake GitHub:

| What happens | The workflow reads the run | finalize reports to Temporal |
|---|---|---|
| The run is cancelled or lost before finalize | Seen at the next read | Unnoticed until the time limit |
| A step takes too long | The run is stopped | It runs on while the repo counts as free |

One Activity starts the Actions run and returns its number, a second reads the run until it has ended,
and a third stops it when it takes too long or the change is cancelled.

GitHub can't be told to start a run only once, so a step can be started twice. Before starting again, the
Activity looks for a run with the same title, which misses one that GitHub hasn't listed yet.

## An Actions job, or Cloud Run
Cloud Run needs a worker pool, an image, somewhere to keep and deploy it, two accounts, a stored Temporal
key, and a GitHub App with a stored key of its own. None of that makes the first step run better. Moving
later leaves the workflow and its Activities as they are; only the small program around them changes.

## Temporal, or Restate
[The comparison](https://github.com/tunnel49/loom/issues/145/artifacts/1): Temporal's Workers fetch their
work, so they can run in a job, and its Go SDK and OpenTofu provider are more mature.

## Cost and gain
- $50 per million Temporal Actions, with $5 of use free each month. A step is a few dozen.
- With one step, Temporal adds little: recovery from a dead job, and a clean stop. It pays off from the
  second step, and goes in earlier to be learned while the flow is small.
- Its Go SDK brings about 75 modules, hence the Go module of its own.

## Not tested
Temporal Cloud itself, the real GitHub, and a Worker in a real Actions job.
