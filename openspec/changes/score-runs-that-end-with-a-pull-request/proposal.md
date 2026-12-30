## Why

The command `pillars` scores how well we follow the nine principles of hyper-agentic engineering. Four of them have no metric yet, so nobody
sees whether we get better at them. One of these is `Hand over goals, not tasks`. For the factory it comes down to what a run makes of the issue
it is handed: in the week to 2026-12-27, counted by hand, 94 of 104 runs ended with a pull request. The other 10 ended
without one, and no score shows that.

Task: [loom#1043](https://github.com/tunnel49/loom/issues/1043), part of [loom#893](https://github.com/tunnel49/loom/issues/893).

## What Changes

- `pillars` has a seventh metric, `The factory's runs end with a pull request`, and with it that principle gets a score. It is printed, scored
  and sent to Grafana as the other six are, and its mark for the way it is counted is `1`.
- For it the command also reads the runs of `build.yaml` in loom, and the pull requests that were opened while they went on.

The metrics stay in the order of their pillars, so the new one is printed second. With the numbers counted by hand, its row and its pillar's are:

```markdown
| Hand over goals, not tasks | The factory's runs end with a pull request | 94 | 104 | 90.4% | 4 |

| Hand over goals, not tasks | 4.0 | 1, the score rests on one metric only |
```

## What GitHub gives

`GET /repos/tunnel49/loom/actions/workflows/build.yaml/runs?created=2026-12-20..2026-12-27&per_page=100&page=1`, shortened to one run:

```json
{"total_count": 125, "workflow_runs": [{
  "id": 12345, "display_title": "propose loom#41", "status": "completed", "conclusion": "success", "run_attempt": 1,
  "created_at": "2026-12-26T08:00:00Z", "updated_at": "2026-12-26T09:00:00Z"
}]}
```

- `created` with two dates and the fields of a run were tried on 2026-12-29. `per_page`, `page` and `total_count` are from memory.
- `created` takes whole days here, so the command itself leaves out what is outside the week.
- A run has ended when its `status` is `completed`, and `updated_at` is then the time of its end. One that goes on has an `updated_at` too.
- A run that was run again stays one entry with its `id` and its `created_at`. The other fields are those of the last attempt.
- A run that starts while the pages are read moves the others on, so the same `id` can come twice. It counts once.

## Limits to hold to

- When GitHub says that a repository isn't there, that is no refusal if only a run names it, since whoever starts a run types the name. One of the
  six repositories whose pull requests are counted has to be there, as today.
- ci refuses a changed line of Go code that no test runs, the handling of errors included.
- The other six metrics keep their numbers and their marks. The dashboard and `.github/` aren't changed: the workflow that scores every day may
  read runs already.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `pillar-scores`

## New sentences

The scenarios run as tests, and no sentence of the glossary speaks of runs or of when a pull request was opened. These six are new, for the
section "Sentences about the pillars", under "Before the run":

- `the run {} was created at {} and ended as {} at {}`: GitHub lists a run of loom's `build.yaml` with that title, that conclusion and these
  times. A week has no other runs than those that the scenario describes.
- `the run {} was created at {} and hasn't ended`: the same, but it is in progress and has no conclusion. It was last updated when it was created.
- `the run {} was run again and ended as {} at {}`: that run has a second attempt, with that conclusion and that end.
- `there are {} more runs like {}`: so many more with the same flow, repository, times and conclusion, each for an issue of its own that has no
  pull request.
- `the pull request {} was opened at {} and is still open`: in all else it is as one that was merged, until another sentence says otherwise.
- `the pull request {} was opened at {}`: said of one that was merged or closed. Without this sentence it was opened at the moment at which it was
  merged or closed.

## Impact

- `internal/pillars` and the section "Score the pillars" in `docs/usage.md`.
- `TestSpec` in `internal/pillars` names this Change too, beside those it names today. The code of the new sentences goes where that of the other
  sentences about the pillars is.

By hand, before the build:

- The six sentences are added to `openspec/specs/glossary.md`, which neither the agent that wrote this proposal nor the one that builds it can
  change. The building agent writes their code to the meanings above, also when they aren't there yet.

By hand, after the merge:

- `go run ./cmd/pillars 2026-12-27T10:00:00Z` shows about 94 good cases of 104, and a score for the principle. A larger difference is explained.
- After the next daily run, the principle's box on the dashboard has a score.
- The Purpose of the spec `pillar-scores` says that the scores come from our pull requests. It gets the factory's runs too.
