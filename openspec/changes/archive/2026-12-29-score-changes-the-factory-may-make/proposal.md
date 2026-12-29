## Why

The command `pillars` scores how well we follow the nine principles of hyper-agentic engineering. Five of the nine have no metric, so nobody
sees whether we get better at them. One of these is `Expand span and batch by improving the machinery`. For the factory it comes down to how
much of our work it may do at all: of the 204 merged pull requests that changed code in the week to 2026-12-27, counted by hand, only 112
kept to files that the factory may change.

Task: [loom#1045](https://github.com/tunnel49/loom/issues/1045), part of [loom#893](https://github.com/tunnel49/loom/issues/893).

## What Changes

- `pillars` has a sixth metric, `The factory may change every file of it`, and with it that principle gets a score. It is printed, scored and
  sent to Grafana as the other five are, and its mark for the way it is counted is `1`.
- Which files the factory may change is read from `config/sandbox/implement.yaml` each time, so a change of that list needs no change of code.
- The command needs that file from now on, and is refused without it.

The metrics stay in the order of their pillars, so the new one is printed first. With the numbers counted by hand, its row and its pillar's are:

```markdown
| Expand span and batch by improving the machinery | The factory may change every file of it | 112 | 204 | 54.9% | 3 |

| Expand span and batch by improving the machinery | 3.0 | 1, the score rests on one metric only |
```

## Limits to hold to

- The patterns of `policy.allow` mean here what they mean when the factory checks a patch. `internal/definition` reads and matches them already,
  and there is no second way to do it.
- The path `config/sandbox/implement.yaml` is taken from the folder that the command is started in, which is the checkout's root.
- A renamed file counts by its new name, the only one in the list of files that the command gets from GitHub.
- More pages of a pull request's files are asked for only until it is known whether it changes code and whether the factory may change
  every file.
- ci refuses a changed line of Go code that no test runs, the handling of errors included.
- The other five metrics keep their numbers and their marks. The dashboard and `.github/` aren't changed.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `pillar-scores`

## New sentences

None. `the step {} is defined as:` is in the glossary. For this spec it means that the checkout which the scoring runs from has that definition in
`config/sandbox/`, and without the sentence it has loom's own. The tests in `internal/pillars` have no code for it yet.

## Impact

- `internal/pillars` and the section "Score the pillars" in `docs/usage.md`.
- `TestSpec` in `internal/pillars` names this Change too, beside those it names today.
- The score of an earlier week can differ from the one it had then, since today's list counts for every week.

By hand, after the merge:

- `go run ./cmd/pillars 2026-12-27T10:00:00Z` shows about 112 good cases of 204, and a score for the principle. A larger difference is explained, such as by a
  list that has changed since.
- After the next daily run, the principle's box on the dashboard has a score.
