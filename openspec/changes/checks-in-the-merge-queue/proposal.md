## Why

Several pull requests are open on loom at once, and each merge moves `main` under the others. GitHub's merge
queue is to merge them in turn, as a trial ([loom#560](https://github.com/tunnel49/loom/issues/560)). It tests
every pull request on a temporary commit, together with the latest `main` and what is ahead of it, and waits
there for the required checks. It asks for them with the event `merge_group`, which none of loom's workflows
listens to. So with a queue turned on today, nothing on loom could be merged.

The lines to change in `pr-title.yaml` have a fault already. A push and an edit of the description at the same time
start the check twice on one commit, and the second run cancels the first. GitHub then shows a cancelled
`pr-title` beside the green one, and the pull request looks red.

Tasks: [loom#561](https://github.com/tunnel49/loom/issues/561), and
[loom#467](https://github.com/tunnel49/loom/issues/467) for the fault in the same lines.

## What Changes

- The checks `ci` and `pr-title` also run for the merge queue.
- There, `pr-title` passes without checking anything. A queued commit has no title or description of its own,
  and a pull request can only join the queue once the check has passed on it.
- No run of `pr-title` cancels another. They take a few seconds and run one after the other, so the latest title
  and description are checked last.

Nothing else changes on a pull request, and nothing happens in the queue until it is turned on
([tackler#392](https://github.com/tunnel49/tackler/issues/392)).

## Capabilities

### New Capabilities

- `required-checks`: when loom's required checks run.

### Modified Capabilities

None.

## Impact

- `.github/workflows/ci.yaml` and `.github/workflows/pr-title.yaml`, so this change is built by hand.
- A workflow with `merge_group` can be tested in ci only by reading the file. The first pull request in the queue
  shows that it works.
- Other repositories call loom's `pr-title.yaml`. They don't change: each needs `merge_group` in its own workflow
  before it gets a queue.
