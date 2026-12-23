# 0022 — Temporal keeps track of a change; GitHub stays the record

Date: 2026-12-23 · Status: proposed. Replaces [ADR 0001](0001-github-as-orchestrator.md) once the
factory opens pull requests through it; until then the agents run as 0001 describes

## Context
[ADR 0001](0001-github-as-orchestrator.md) chose GitHub alone, and named what would make us look
again: pipelines of several steps, labels as fragile bookkeeping, and lost events. The factory now
being built has all three: one change takes several agent steps, each in jobs of its own, and has to
survive any of them ending early ([docs/factory-loop.md](../factory-loop.md)).

GitHub starts scheduled workflows here only a few times a day, so nothing that has to happen on time
can rest on a cron line.

## Decision
- **Temporal Cloud keeps track of each change.** It is bought through Google Cloud Marketplace, and the
  namespace is on Google Cloud in `europe-west3`.
- **GitHub stays the record.** Issues and pull requests say what is wanted and what was done; Temporal
  only holds where a change is.
- **The workflow is written in Go and lives in loom,** in a Go module of its own, because Temporal's SDK
  brings about 75 modules. It is part of Loom and gets no name of its own: Shuttle and jacquard are no
  longer used.
- **One step works without Temporal first.** Temporal then goes in front of that same step, before a
  second step is added.
- **The Worker runs in one GitHub Actions job that stays until the change is built.** If the job dies,
  the next one picks up where it was. No cron line is involved.
- **The workflow reads a step's outcome from GitHub.** One Activity starts the Actions run and returns
  its number, a second reads the run until it has ended, and a third stops it when it takes too long or
  the change is cancelled. The finalize job doesn't report back.
- **One change at a time per repo.** The Workflow ID is the repo's name, so a second start is refused.
  The Worker's workflow keeps the waiting ones in line (`concurrency` with `queue: max`).
- **Agents never reach Temporal.** Its key is in one environment of loom, open to `main` only.
  `sandbox.yaml` doesn't need it.

**The Worker moves to Cloud Run when a change first has to wait longer than a job can, 6 hours.** That
will be the first wait for a person. The workflow and its Activities stay the same; the small program
around them changes.

## Why these
- **Reading the run rather than being called back.** Tried on Temporal's dev server with a fake GitHub:
  a run that is cancelled or lost before finalize is seen at the next read, and a step that takes too
  long is stopped. When finalize reports, the first goes unnoticed until the time limit, and the second
  runs on while the repo counts as free.
- **An Actions job rather than Cloud Run now.** Cloud Run needs a worker pool, an image, somewhere to
  keep and deploy it, two accounts, a stored Temporal key, and a GitHub App with a stored key of its own.
  None of that makes the first step run better.
- **Temporal rather than [Restate](https://github.com/tunnel49/loom/issues/145/artifacts/1).** Temporal's
  Workers fetch their work, so they can run in a job, and its Go SDK and OpenTofu provider are more
  mature. Restate is worth another look when the Worker moves to Cloud Run.

## Consequences
- **With one step, Temporal adds little:** recovery from a dead job, and a clean stop. A plain job could
  do most of that. It is put in now to learn it while the flow is small, and pays off from the second
  step.
- One more service, with an account and a key. The cost is close to nothing: $50 per million Temporal
  Actions with $5 of use free each month, and a step is a few dozen.
- **A step can be started twice.** GitHub can't be told to start a run only once. Before starting again,
  the Activity looks for a run with the same title, which misses one that GitHub hasn't listed yet.
- Fly.io and a bought sandbox, which 0001 mentions, are out: agents run in our own sandbox
  ([docs/sandbox.md](../sandbox.md)).
