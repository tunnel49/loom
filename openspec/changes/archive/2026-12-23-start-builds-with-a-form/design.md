## Context

A Worker has to run somewhere while a build is open. A build of one step takes minutes, and a GitHub
Actions job may run for 6 hours.

## Goals / Non-Goals

**Goals:** a build from a form to its end, with nothing to host and no stored credential for
GitHub or Google Cloud.

**Non-Goals:** waits longer than a job, such as a person's review; those need a Worker elsewhere, with
the same workflow. Starting builds from an issue's label.

## Decisions

1. **The Worker and the start of the build are one job.** Alternatives: a Worker on Cloud Run, which
   needs an image, a pool, accounts and an App before the first build runs; or short jobs started by
   events, but the end of a run that a job's own token started doesn't seem to start another.
2. **The repository's name is the Workflow ID and the task queue.** Temporal then refuses a second
   build of a repository whatever starts it, and a job works on its own repository's builds only.
3. **The step runs on the branch the build runs on,** which is `main` for a build from the form.
4. **A fault can't run up a bill.** Temporal gives the Worker at most one Activity a second for each
   repository, and ends a build after 6 hours. Temporal has no spending limit, and its own rate limit
   is 500 a second.
5. **The key is read in a step of its own,** which hides it in the log and hands it to the two steps
   that need it. The Google sign-in lasts an hour and a build may last longer, so it isn't read again.
6. **The tests run against Temporal's local server.** Temporal's in-process test
   environment has no Workflow IDs and no second Worker, which is what these scenarios are about.

## Risks / Trade-offs

- A job may pick up a build that older code started. When the workflow's code has changed in between,
  Temporal can refuse to go on. → Terminate that build in Temporal and start it again.
- Cancelling the job doesn't stop the build. → Cancel the step's own run in GitHub, or the build in
  Temporal.
