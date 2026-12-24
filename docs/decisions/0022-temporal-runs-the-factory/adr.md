The first point below is replaced by [0030](../0030-every-step-runs-in-a-flow/adr.md), 2026-12-23, and the point on
the Workflow ID by [0035](../0035-a-lock-in-temporal-keeps-one-build-per-repo/adr.md), 2026-12-24. The rest holds.

# Temporal keeps track of a change, and GitHub stays the record

**Decided:** Temporal Cloud holds where each change is in the factory. Issues and pull requests still say
what is wanted and what was done. This replaces [0001](../0001-github-as-orchestrator/adr.md); until the factory
opens pull requests through Temporal, the agents run as 0001 describes.

**For your change**
- One step works without Temporal first. Temporal then goes in front of that step, before a second one.
- The workflow is written in Go, in loom, in a Go module of its own.
- The Worker runs in one GitHub Actions job that stays until the change is built.
- The workflow reads from GitHub whether a step's run has ended. The finalize job doesn't report to it.
- The Workflow ID is the repo's name, so a repo has one change at a time.
- Temporal's key is in Google Secret Manager, as [weave's 0012](https://github.com/tunnel49/weave/blob/main/docs/decisions/0012-secrets-in-google-secret-manager/adr.md)
  says. Only the job that runs the Worker reads it, on `main`. No agent and no job of a step gets it.
- The namespace is on Google Cloud in `europe-west3`, bought through its Marketplace.

**Turned down**
- GitHub alone: a change now takes several steps, and labels and events are too fragile to track it.
- finalize reporting back: a run that dies before finalize goes unnoticed until the time limit.
- The Worker on Cloud Run now: more to set up, and the first step runs no better.
- Restate: its Go SDK and OpenTofu provider are less mature.

**Look again when** a change first has to wait longer than a job can (6 hours). The Worker then moves to
Cloud Run, and Restate is worth another look.

**Evidence:** [tried on Temporal's dev server](evidence.md), 2026-12-23.
