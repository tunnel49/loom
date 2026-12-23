## Context

The App skips one ruleset, `approval`, and only that. GitHub itself still refuses a merge when a required
check is missing or red, a conversation is open or the merge isn't a squash.

## Goals / Non-Goals

**Goals:** the only thing merged without a person is the commit that finalize checked and pushed, on top of
the `main` it was checked against.

**Non-Goals:** starting the merge, waiting for ci, doing a step again, and an AI review.

## Decisions

**It takes the ID of a sandbox run, and reads the rest from that run.** A form that took a pull request or a
commit would let whoever fills it in choose what is merged. The run's artifact `pull-request` says it, and
only finalize writes that one. The build and a person start the workflow the same way.

**It checks once and never waits.** A job that waits for ci holds a machine. In the job after finalize, it
would also hold the sandbox's queue. The build in Temporal already waits without either.

**A branch that is behind is refused, not updated.** Taking `main` in adds a commit that finalize never
checked, and every condition here would need an exception for it. The step is done again on the new `main`
instead. The factory changes one thing at a time in a repository, so this is rare.

**The commit's only parent has to be the latest commit on `main`.** That one condition covers three points of
#429: one parent, the parent is on `main`, and the latest `main` is in it. It also makes the commit's own
difference the whole difference from `main`. Between this check and the merge, `main` can still move. Then
GitHub refuses, once the repository's ruleset asks for an up-to-date branch
([tackler#375](https://github.com/tunnel49/tackler/issues/375)).

**`ci` counts only from the repository's own ci workflow, run for a pull request.** Any workflow in the
repository can post a check named `ci` on any commit. The other required checks are left to GitHub, which
refuses the merge without them.

**The job's own token does the checking, the App's only merges.** Factory repositories are public, so the
job's token can read their pull requests, commits and runs. So the App's token is made after the checks, and
needs only Contents, write: that is what
[GitHub's table](https://docs.github.com/en/rest/authentication/permissions-required-for-github-apps) asks
for the merge call. #428 also names Pull requests, write, and Checks and Actions, read. None of them is needed.

**The title is the message of finalize's commit, the text is the workflow's.** The pull request's title and
description can be edited by anyone with write access.

**The policy is checked again, against the definition on `main` now.** finalize checked this very commit, so
this only finds something when the step's definition got narrower since. #429 asks for it, and it is cheap.

## Risks / Trade-offs

- **An App on the bypass list may still be stopped, or skip more than the approval.** GitHub's documentation
  implies neither, and no test here can show it → it is tried on loom-e2e
  ([loom#430](https://github.com/tunnel49/loom/issues/430)) before any other repository joins.
- **Green checks prove little when the agent may change the tests** → only a throwaway repository joins until
  a review check has a record (weave#38).
- **Anyone with Write in loom can start it** → they can only merge what already meets every condition.
