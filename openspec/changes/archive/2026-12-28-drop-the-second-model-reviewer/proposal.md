## Why

The reviewer on Fable, `review-second-model`, costs more than it finds. It is 74% of what a round of reviews costs and 43% of
its time. In 41 pull requests it raised 10 findings that no other reviewer had. Four of them led to a fix, and none weighed
`block`. That took $145 in all, by Claude Code's own count
([the numbers](https://github.com/tunnel49/loom/issues/169#issuecomment-8054118723)).

Without it a round costs about $1.25 instead of about $5, and takes about 9 minutes less. We give up a few real findings,
about one in ten pull requests.

Task: [loom#940](https://github.com/tunnel49/loom/issues/940), part of
[loom#169](https://github.com/tunnel49/loom/issues/169).

## What Changes

- `config/sandbox/review-second-model.yaml` goes. A build and the flows `review` and `fix` run every definition there that has
  `result: findings`, so the reviewer no longer runs, and no code changes for it.
- `review`, `review-general` and `review-with-history` stay as they are, with the same questions, model and files.
- The docs say when the reviewer comes back, and where a fault that all reviewers missed is noted. In `docs/sandbox.md`, under
  "A step that reviews", after the list of reviewers, this sentence comes word for word:

  > A fault that shows only after its pull request was merged is noted in the list "Faults that all reviewers missed" in [the count on loom#169](https://github.com/tunnel49/loom/issues/169#issuecomment-8054118723), and the question of `review` on a second model comes back, by a revert, once that list shows a clear pattern that a second model is likely to catch: several faults of one kind, not a single case.

No switch or setting is added for bringing it back: that is one revert of the pull request that builds this.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `review-step`: modifies "Two more reviewers look at the same commit". The two are now `review-general` and
  `review-with-history`. Its scenario "The same question on another model" now says that `review-second-model` isn't among the
  reviewers. Its two other scenarios stay word for word.

That scenario keeps its name for two reasons. OpenSpec refuses a modified requirement that leaves out a scenario. And
`openspec/specs/review-step/old-scenarios.md`, which the factory can't change, lists the name: the test of the spec fails when
the spec no longer has it.

## Impact

- `config/sandbox/review-second-model.yaml`, `internal/act/review_test.go`, the tests in `build/`, a comment in `build/job.go`,
  `docs/sandbox.md` and `docs/factory-loop.md`. No workflow file changes.
- All reviewers are then on one model, Opus 5.6. When it refuses a review, that review still fails and no other model takes over.
- A person merges the pull request while no build of loom, loom-e2e or dialekt is open. A flow reads the list of reviewers once,
  so one that is open at the merge may still want the reviewer that is gone.
- The pull request that builds this is itself still reviewed by all four, since a build takes the definitions from `main`.
- Not in it: running all reviewers at once ([loom#858](https://github.com/tunnel49/loom/issues/858)). Neither waits for the other.
