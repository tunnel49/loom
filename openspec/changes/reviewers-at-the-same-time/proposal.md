## Why

A build's four reviewers run one after another, and that is most of the time a build takes. On
[PR 853](https://github.com/tunnel49/loom/pull/853) they took 8, 6, 15 and 6 minutes, about 36 with the time between them.
Started together they would have been done after about 15. Nothing may be pushed to the pull request before all of them have
written, so a person or a fix waits for the last one too, and so does the repository's next flow.

They ran one after another because the sandbox ran one step at a time. It now runs different steps side by side.

Task: [loom#858](https://github.com/tunnel49/loom/issues/858), part of
[loom#169](https://github.com/tunnel49/loom/issues/169).

## What Changes

- Wherever a flow has a commit reviewed, it starts all the reviewers at once and ends when the last one has ended. These are the
  flows `build` and `review`, and `fix`, which has its commit reviewed as a build does.
- While they run, Temporal's page names every reviewer that isn't done yet, not only one.

## Limits to hold to

- Each reviewer keeps what it has today: the same commit, 30 minutes for each run, and one new run of its own when Claude's limit
  stopped it. It waits for that by itself, while the others go on.
- A review that fails, is refused or takes too long stops no other. The flow `review` still fails because of it, but only once
  the others have ended.
- The results are in the order of the reviewers' names, as today, whichever ends first: on the run page, and in the error of
  the flow `review`.
- A flow that is cancelled stops every review's run, and ends and frees its lock only once all of them have ended.
- Grafana gets each review as it ends, once, with its own numbers of findings, also when two end at the same moment.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `change-build`: modifies "A build has its change reviewed" and "Temporal's page says what a build does".
- `pull-request-fix`: modifies "A fixed pull request is reviewed".

`commit-review` and `runs-in-grafana` stay as they are, and hold for reviewers that run together too.

## Impact

- `build/` and `docs/factory-loop.md`. No workflow file, definition or permission changes.
- **What is shared in a flow today,** and was written for one step at a time:
  - Temporal's page has one text for where a flow is, and each step writes over it.
  - What goes to Grafana is collected in one list (`tracker` in `build/grafana.go`). `flush` empties the list after it has waited
    for the request, so what another review added meanwhile would be lost. It also sends all that is in the list, so a review
    whose run has ended, but whose findings aren't counted yet, would go out without its numbers.
- No reviewer needs what another one wrote. They only read, and get the same commit. `review-with-history` also gets the
  comments on the Task's issue, but not those on the pull request, where the reviews are written.
- The sandbox makes a run wait only for one of the same step on the same issue (`concurrency` in
  `.github/workflows/sandbox.yaml`), so different reviewers don't wait for each other there.
- The job that runs a flow starts at most one Activity a second, so the reviewers start some seconds apart. That stays.
- Temporal ends a flow after 48 hours. That stays, but the comment beside it in `build/job.go` counts the reviews one after
  another. Together, the steps of a build now need at most 15 hours: 9 for `implement` and 6 for the reviews.
- When Claude's limit is used up, it can stop all the reviewers at the same moment, where today it stops one. Each then starts
  from the beginning after the reset.
- The tests' stand-in for GitHub, in `build/build_test.go`, answers only for the newest run and has to learn to keep several
  going. In the sandbox of the agent that builds this, tests that read `build/testdata/` can fail because the folder isn't
  opened there ([loom#802](https://github.com/tunnel49/loom/issues/802)), and those that need Temporal's server skip themselves.
  ci runs both.

What a person does:

- Merge this while no flow `build`, `fix`, `review` or `task` is open in Temporal, since one that is open may not be able to go
  on with the new code. The code needs nothing for such a flow.
- The change `review-changes-in-dialekt` ([loom#848](https://github.com/tunnel49/loom/issues/848)) modifies two of the same
  requirements. Whichever of the two is built second has to be brought up to date first, or its build stops as outdated.
