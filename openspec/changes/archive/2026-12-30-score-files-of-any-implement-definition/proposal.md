## Why

The metric `The factory may change every file of it`, which the command `pillars` prints, says how much of our merged code the factory would have
been allowed to write. It reads one list of files for that, the one in `config/sandbox/implement.yaml`, and that list is for Go. The factory now
has a second one for Rust, `config/sandbox/implement-rust.yaml`, which opens folders such as `crates/` that the first doesn't. So a pull request that
changes Rust code there, in the repository dialekt, counts as one that the factory may not make, even when the factory wrote it.

Task: [loom#1152](https://github.com/tunnel49/loom/issues/1152), part of [loom#893](https://github.com/tunnel49/loom/issues/893).

## What Changes

- A merged pull request is good when any one definition of the step `implement` allows every file it changes. Two definitions that only together
  allow them aren't enough, since the factory builds a Task with one definition.
- The definitions are found by their names, so a further one counts without a change of code.
- Each of them has to be usable. When one isn't, there are no scores, and the message names its file, as with `implement.yaml` today. Leaving it out
  silently would give a wrong score.

## Limits to hold to

- The mark for the way this metric is counted stays at `1`, with this Change too, although `implement-rust.yaml` is there already and the same week
  can give a higher number. It rises because the factory may do more.
- Each definition holds for all six repositories. Nothing says which repository is in which language.
- `internal/definition` reads the definitions and matches their patterns, as today.
- The other metrics keep their numbers and their marks. The dashboard and `.github/` aren't changed.
- ci refuses a changed line of Go code that no test runs, the handling of errors included.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `pillar-scores`

## Sentences

None is new. In this spec, `the step {} is defined as:` with the value `implement-other` means that the checkout which the scoring runs from has that
definition in `config/sandbox/implement-other.yaml`, beside `implement.yaml`. The code of the sentence in `internal/pillars` takes only `implement` so far.

## Impact

- `internal/pillars` and the section "Score the pillars" in `docs/usage.md`.
- `TestSpec` in `internal/pillars` names this Change too, beside those it names today.

By hand, before the merge: `go run ./cmd/pillars 2026-12-27T10:00:00Z` gives the same numbers for this metric with the code from before and after this
Change, in a checkout from which `config/sandbox/implement-rust.yaml` was deleted, so that `implement.yaml` is the only definition.
