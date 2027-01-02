## Why

After a fix, three reviewers look at the pull request. The factory is to try one more beside them, to learn whether one is enough. But a
reviewer can't be tried without consequences today: each `block` or `soon` finding of any reviewer becomes a review thread, in loom an open
thread holds the merge, and the Step `fix` is told to deal with it. Nor could all that a reviewer on trial found be read beside the findings
of the three, since a reviewer's comment only counts its notes.

Task: [loom#1247](https://github.com/tunnel49/loom/issues/1247), part of [loom#1241](https://github.com/tunnel49/loom/issues/1241).

## What Changes

- The definition of a reviewer can say `comment-only: true`. Its findings then open no thread, and its comment on the pull request holds
  every one of them in full, notes too, with the ID of the reviewed commit.
- No definition says so yet, so nobody sees a difference.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `step-result`

## Limits to hold to

- No file in `.github/` changes, and none in `config/sandbox/`. A definition there whose result is findings runs as a reviewer after every
  build and fix, so the new reviewer is a Task of its own.
- The comments and threads of a reviewer whose definition doesn't say this stay as they are, word for word.
- The run page, the artifact `review` and the count of findings that a build shows stay as they are for every reviewer.

## What to know when building it

- The part of the finalize job that writes comments and threads isn't told which sandbox a Step was started in, so it can't tell which
  definition the review ran with. It knows only what the part that checks the findings left in `review-findings.json`.
- GitHub takes at most 65,536 characters in a comment, all of its text included. That is from memory and wasn't looked up.
- The run page shows no notes. The log of the run's job `act` has every finding in full.

## Impact

- `internal/definition`, `internal/finalize`, `internal/result` and the pages in `docs/`.
- The Step `fix` needs no change: it leaves out what the factory's App wrote outside the threads it started.
- The spec's requirement "A review's findings are a comment on the pull request" isn't modified here, because the open Change
  `review-dialekt-with-rust-tools` modifies it, and of two such Changes the second is refused or undoes the first. Where that requirement
  cuts a comment at 16 KiB, the new one says what holds instead.
