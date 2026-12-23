## Context

finalize leaves the checked patch in the index of its checkout. `result.Push` commits and pushes an
index, and nothing calls it yet. Google Cloud and GitHub both know the job by its environment, `finalize`.

## Goals / Non-Goals

**Goals:** an issue with one scenario becomes a pull request that can be merged as it is.

**Non-Goals:** passing on the agent's report, repairing a red ci, Temporal.

## Decisions

1. **No stored key: GitHub's workload federation.** The App trusts the identity token of a job
   in one file, `finalize.yaml`, which `sandbox.yaml` calls, on `main` and started by hand. The file of its
   own matters, because the act job can ask for an identity token too. The job's environment would have told
   them apart without it, but GitHub's form refuses the claim `environment` (loom#387). The alternative, a private
   key in the environment as loom's other Apps have, is a secret to keep and rotate. Federation is in
   public preview; going back means generating a key and giving it to the same action.
2. **The token comes after the check,** so the job holds nothing that can write while it reads the
   patch, and a rejected patch never gets that far.
3. **No text from the agent in the pull request.** Its description becomes the commit message on `main`
   when it is merged, where code blocks mean nothing and a `Closes #1` would count. It links to the run,
   which has the agent's report. How the report gets to the reader is a Task of its own.
4. **The title is the issue's,** as `feat: …`, cut at a word when it is over 60 characters. prepare hands
   it on, from the same reading of the issue whose last writer it checked. A cut title can be edited on
   the pull request; stopping the run for it would cost more.
5. **The branch is `<step>/<issue>-<slug>`,** as `docs/conventions.md` has it. A second run on the same
   issue is refused while the first one's branch exists.

## Risks / Trade-offs

- The branch is pushed but opening the pull request fails. → The run says why. Delete the branch before
  running the step again.
- Federation can't be tried before the merge: the App trusts only `main`. → The first run on loom-e2e
  shows it.
