## Why

The command `pillars` scores how well we follow the nine principles of hyper-agentic engineering. Four of the nine have no metric, so nobody
sees whether we get better at them. One of these is `Fix the machinery, not the output`: when the factory gets something wrong, correcting its
pull request isn't enough, and the cause has to be put right too. That starts with an issue. In the week to 2026-12-27, counted by hand, 42 of the
factory's 70 pull requests with code were corrected or closed without a merge, and an issue filed later named only 22 of the 42.

Task: [loom#1047](https://github.com/tunnel49/loom/issues/1047), part of [loom#893](https://github.com/tunnel49/loom/issues/893).

## What Changes

`pillars` has a seventh metric, `An issue names the pull request that went wrong`, and with it that principle gets a score. It is printed, scored and
sent to Grafana as the other six are, and its mark for the way it is counted is `1`.

The metrics stay in the order of their pillars, so the new one is printed second. With the numbers counted by hand, its row and its pillar's are:

```markdown
| Fix the machinery, not the output | An issue names the pull request that went wrong | 22 | 42 | 52.4% | 3 |

| Fix the machinery, not the output | 3.0 | 1, the score rests on one metric only |
```

## Limits to hold to

- An issue counts whether it is open or closed, and with the title and text it has when the command runs.
- Issues are read many at a time, and only back to when the oldest of the cases was opened, which can be before the week.
- What names an issue for `Work leads back to a Story` stays as it is. All six other metrics keep their numbers and their marks.
- No title or text of an issue is printed, not even in an error: the job's log is public.
- ci refuses a changed line of Go code that no test runs, the handling of errors included.
- The dashboard and `.github/` aren't changed. The workflow that runs the command may read issues already.

## What GitHub answers

From memory of GitHub's GraphQL schema. **It hasn't been tried on the real GitHub.**

- `repository(owner, name) { issues(first: 100, after: $after, orderBy: {field: CREATED_AT, direction: DESC}) { nodes { number title body createdAt }
  pageInfo { hasNextPage endCursor } } }` gives a repository's issues, newest first, at most 100 at a time. Without `states` it gives open and closed
  ones. Pull requests aren't among them.
- A pull request has `createdAt`, the time at which it was opened.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `pillar-scores`

## New sentences

No sentence of the glossary says when something was opened or filed, or what an issue says. These four are new, for the section "Sentences about the
pillars", under "Before the run":

- `the pull request {} was opened at {}`: it was opened at that time. Without this sentence it was opened a day before it was merged or closed.
- `the issue {} was filed at {}`: that issue exists and was filed at that time. An issue without this sentence was filed on 2026-12-01.
- `the title of the issue {} is {}`: that is its whole title. Without this sentence the title names no pull request.
- `the text of the issue {} has the line {}`: that line is in its text, with other text above it. Without this sentence the text names no pull request.

One gets a longer meaning. In `there are {} more pull requests like {}`, the issue of its own that each names was also filed at the same time. An
issue that names the first pull request doesn't name the others.

## Impact

- `internal/pillars` and the section "Score the pillars" in `docs/usage.md`.
- `TestSpec` in `internal/pillars` names this Change too, beside those it names today. The code of the new sentences goes where that of the
  others about the pillars is.

By hand, before the build: the sentences above go into `openspec/specs/glossary.md`, which the agent that builds this can't change.

By hand, after the merge:

- `go run ./cmd/pillars 2026-12-27T10:00:00Z` shows about 22 good cases of 42, and a score for the principle. A larger difference is explained. A small
  one is likely, since the count by hand followed other rules: it left out the titles, a number alone such as `#12`, and the issues of `temple` and
  `loom-e2e`, and it did count `PR 12`.
- After the next daily run, the principle's box on the dashboard has a score, or the run's page says that there were fewer than five cases.
