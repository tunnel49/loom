## Why

The workflow `factory-merge` merges a pull request of the factory's without a person's approval, and doesn't look at
what the reviewing agents found. A build ends well with a serious finding, and also when its review failed. In our trial
on 62 earlier pull requests, 20 of 21 serious findings were right, so a merge that passes over one would let a known
fault in.

Task: [loom#631](https://github.com/tunnel49/loom/issues/631), part of
[weave#38](https://github.com/tunnel49/weave/issues/38).

## What Changes

- A repository on the workflow's list can name the reviewers it needs. There the workflow merges only when each of them
  has reviewed the very commit, was shown the change of every file, and found nothing to `block` or to fix `soon`.
- A repository that names no reviewers works as before.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `factory-merge`: adds "A repository can name the reviewers it needs".

## Impact

- `internal/factorymerge`, the comment in `config/factory-repositories.yaml` and `docs/sandbox.md`. No workflow file changes.
- It is built after `short-list-per-repository`, by which an entry on the list has fields, and after
  `review-shows-what-it-saw`, by which a review hands on its step and the files its agent wasn't shown.
- The field is `reviewers`, a list of steps such as `review`, and can be left out. The list on `main` says who is needed, never
  which reviews a build happened to run.
- `GET /repos/{owner}/{repo}/actions/artifacts?name=review` in loom gives the results of reviews, the newest first, each with
  `workflow_run.id` and `created_at`. Only those made after the sandbox run started can be of its commit. The job's token
  can read them already. They are kept for a day, and what the sandbox run handed on is too.
- A result counts only from a run that passes what this spec asks of a sandbox run: `sandbox.yaml` on loom's `main`, started
  on request, that ended in success. Any other workflow can upload an artifact of the same name.
- The workflow waits for no review, as it waits for no check.
