## Why

The command `pillars` scores how well we follow the nine principles of hyper-agentic engineering. Four of the nine have no metric, so nobody
sees whether we get better at them. One of these is `The agent sees and acts wherever a human can`. For the factory, a good sign of it is what
happens to the problems that its own reviewers find: does it deal with them itself, or leave them to a person? Of the 48 such findings on pull
requests that were merged or closed in the week to 2026-12-27, counted by hand, it had dealt with none.

Task: [loom#1046](https://github.com/tunnel49/loom/issues/1046), part of [loom#893](https://github.com/tunnel49/loom/issues/893).

## What Changes

`pillars` has a seventh metric, `The factory answers what its reviewers found`, and with it that principle gets a score. The metric is printed,
scored and sent to Grafana as the other six are, and its mark for the way it is counted is `1`.

The metrics stay in the order of their pillars, so the new one is printed second, after `The factory may change every file of it`. With the numbers
counted by hand, its row and its pillar's are:

```markdown
| The agent sees and acts wherever a human can | The factory answers what its reviewers found | 0 | 48 | 0.0% | 1 |

| The agent sees and acts wherever a human can | 1.0 | 1, the score rests on one metric only |
```

## What GitHub has

- The reviewers are Steps of the factory. The finalize job begins a review thread for each of their findings that weighs `block` or `soon`, on a
  line or, where GitHub takes none, on a whole file. Other findings stand only in an ordinary comment on the pull request.
- The step `fix` answers in such a thread. Its answer is a comment that begins with ``The agent says that this is **fixed**, in [`` or
  ``The agent says that this is **for a person**, in [`` (`answerBody` in `internal/finalize/threads.go`). A thread can get several answers.
- In GraphQL, a pull request has `reviewThreads(first, after) { nodes { comments(first, after) { nodes { body author { __typename login } } } } }`, and
  both lists have a `pageInfo`. The first comment is the finding. An App's login has no `[bot]` there, and its `__typename` is `Bot`.

## Limits to hold to

- One request for each pull request is too many, and that is how `github.ReviewThreads` reads threads, without what they say.
- GitHub refuses a query that could give more than 500,000 entries, lists within lists included. 50 pull requests with 100 threads of 100 comments
  each are at that limit already, without their files and reviews.
- A workflow's token has 1,000 points an hour for GraphQL in each repository, shared with the factory's other runs. A query costs a hundredth of the
  lists it could have to read: a list within another counts once for each entry that the outer one may give, by its `first`. The week in the
  scenario "A week as large as the one counted by hand" costs at most 200 points in all. This rule and the limit above are from GitHub's
  documentation as we remember it, and weren't looked up.
- ci refuses a changed line of Go code that no test runs, the handling of errors included.
- The other six metrics keep their numbers and their marks. The dashboard and `.github/` aren't changed.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `pillar-scores`

## New sentences

No sentence of the glossary speaks of review threads or comments. These six are new, for the section "Sentences about the pillars", under "Before
the run". A thread's name, such as `A`, is only the scenario's.

- `{} began the thread {} on the pull request {} with {}`: GitHub lists that review thread there. It is on a line and isn't resolved, and that
  login wrote its first comment, with that text.
- `{} answered in the thread {} with {}`: the thread has one more comment, after those it has, by that login and with that text.
- `the thread {} is resolved`: GitHub says so of it.
- `the thread {} is on a whole file`: it is on a file, and on no line of it.
- `there are {} more threads like {}`: so many more on the same pull request, in all else as the scenario has described that one so far.
- `{} wrote the comment {} on the pull request {}`: an ordinary comment there, in no thread, by that login and with that text.

`there are {} more pull requests like {}` keeps its meaning: each of them has threads like those of the first.

## Impact

- `internal/pillars` and the section "Score the pillars" in `docs/usage.md`.
- `TestSpec` in `internal/pillars` names this Change too, beside those it names today. The code of the new sentences goes beside that of the others.
- A finding counts as dealt with when the factory says that it is fixed. Whether it is, the metric doesn't check.

By hand, before the build: the six sentences are added to `openspec/specs/glossary.md`, which neither the agent that wrote this proposal nor the one that
builds it can change.

By hand, after the merge:

- `go run ./cmd/pillars 2026-12-27T10:00:00Z` shows about 0 good cases of 48, and a score for the principle. A larger difference is explained.
- That week can't show that a good case is found, since the factory answered nothing then. `go run ./cmd/pillars 2026-12-29T04:00:00Z` can: an
  earlier count, perhaps by slightly other rules, found 142 findings and 46 of them answered, fixed or for a person. So some cases are good, and hardly
  more than 46.
- After the next daily run, the principle's box on the dashboard has a score, or the run's page says that there were fewer than five cases.
