## Why

A build has its change reviewed by an agent only in loom-e2e, a small repository for trying things out. Most of what the
factory builds is in loom itself, whose code every other repository runs, and there no agent looks for what will fail
for real before a person approves it. Loom was left out because a review's findings are public, and it wasn't settled
whether they may be. It is now: they may stand openly on loom's pull requests, those on security too.

Task: [loom#526](https://github.com/tunnel49/loom/issues/526), part of
[loom#169](https://github.com/tunnel49/loom/issues/169).

## What Changes

- A build of an issue in loom has its change reviewed, as in loom-e2e.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `change-build`: modifies "A build has its change reviewed".

## Impact

- The list of repositories in `build/build.go`, which the flow `review` uses too, and its tests.
- `docs/factory-loop.md`, `docs/sandbox.md` and the comment at the top of `config/sandbox/review.yaml` say today that only
  loom-e2e's changes are reviewed.
- tackler's and temple's changes stay without a review, since it isn't settled for them where findings may stand.
- A build in loom takes some minutes longer, up to 30, and the next build waits for it.
- What a review finds still stops nothing.
