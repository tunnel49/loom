## Why

loom's `main` has a merge queue since 2026-12-24: GitHub merges a pull request there only once ci has passed on it
together with the latest `main`. A direct merge is refused. The workflow `factory-merge`, which merges the factory's
checked pull requests without a person's approval, only knows the direct merge. It also refuses each pull request that
isn't on the latest `main`, and in loom `main` moves many times a day.

Task: [loom#614](https://github.com/tunnel49/loom/issues/614), part of
[weave#38](https://github.com/tunnel49/weave/issues/38).

## What Changes

- Where the repository's `main` has a merge queue, the workflow puts the pull request in the queue. GitHub merges it.
- There the commit may sit on any commit of `main`, not only the latest.
- There the title and text on `main` are the pull request's own, since GitHub takes no others with a queue.
- In a repository without a queue nothing changes.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `factory-merge`: adds "With a merge queue, the pull request goes in the queue", and modifies "The commit sits directly on
  the latest main" and "The commit message on main is the workflow's own".

## Impact

- `internal/factorymerge` and its tests. No workflow file changes, and the App needs no other permission.
- The list of repositories stays empty. What may merge in loom is a change of its own.
- `GET /repos/{owner}/{repo}/rules/branches/main` lists the rules that hold for `main`. One of `type` `merge_queue` means
  that there is a queue. The job's own token can read it.
- `PUT /repos/{owner}/{repo}/pulls/{number}/merge-async` takes `sha`, `merge_action` (`merge_queue`) and `bypass_rules`. The App
  skips the approval only when `bypass_rules` is `true`. It skips nothing else by that: the queue and the required checks
  are in a ruleset that names no exception. A title or text is taken for direct merges only.
- The answer is 202 with `status` `pending` and `details.uuid`, or 200 with `enqueued` or `merged` when it was already so.
  `GET .../merge-async/{uuid}`, with the App's token too, then gives `pending`, `enqueued`, `merged` or `failed`, with
  GitHub's words in `details.message`. `enqueued` is the last answer there: it doesn't change when the queue merges.
- This is from GitHub's documentation. That the App's exception from the approval holds in the queue hasn't been tried:
  the first merge through the queue shows it.
- The job ends after 10 minutes at most, so the wait for the answer has to be shorter.
