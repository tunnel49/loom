## Why

Whoever starts a build can name the build workflow it runs in, and so choose its tools. The flow `fix` doesn't know of that choice. It
goes by the kind of code under `## Code` in the issue. So when a Task without that heading was built with the workflow `rust`, its pull
request is fixed with Go's tools, and the agent can neither build the code nor run its tests. Since the flow reads the issue as it is at
that moment, an edit of it after the build can also move the fix into another sandbox.

Nothing that lasts says which workflow built a pull request. The artifacts of a run are gone after a day.

Task: [loom#1187](https://github.com/tunnel49/loom/issues/1187), part of
[loom#1175](https://github.com/tunnel49/loom/issues/1175).

## What Changes

- The branch that a build pushes has its workflow in its name: `implement/7-rust_count-words` in place of `implement/7-count-words`.
  That is the record. It is there as soon as the pull request is, and later commits and edits of texts leave it as it is.
- The flow `fix` runs its step in the workflow on record. Nobody has to name one, and it doesn't read the issue for it.
- When a fix is started with another workflow named than the one on record, no step starts. Today the name is ignored.
- A pull request without a record, from before this, is fixed by `## Code` as today, and a name still has no effect there.
- No two workflows in `config/build-workflows.yaml` can have the same sandbox, and only one can have none. Today's two, `go` and `rust`,
  fit that.

## How it works

- The finalize job pushes the branch. It isn't told the workflow, only the sandbox that the step ran in, as `SANDBOX`. So it finds the
  workflow by its sandbox in loom's settings, which is why each needs its own. That works however the workflow was chosen, and for a build that
  was started before this is merged.
- Only the job's first part, which checks the patch, gets `SANDBOX`. The part that pushes knows only what the first left in
  `RUNNER_TEMP`, as it does for the agent's report.
- A `_` is neither in a workflow's name nor in what the branch takes from the issue's title. So no title can look like a record, and a
  branch without a `_` has none.
- The branches of the other steps keep their names.
- `build/` is a Go module of its own and can't use the code in `internal/`. So each side is tested against the branch names that the
  scenarios give, and not one against the other.

## Limits to hold to

- No file in `.github/` changes. The form has the field for a workflow already, and the job gets it as `WORKFLOW` for every flow.
- Everything that finds the factory's pull requests by `implement/<issue>-` still finds them.
- A fix that is open in Temporal when this is merged can go on: the flow runs the same Activities in the same order.

## What follows from it

- A build with another workflow than that of the Task's open pull request gets a branch of its own, and so opens a second pull request.
  Today its push is refused and the run is wasted. The same happens once for a pull request from before this, whatever the
  workflow. The flow `fix` then asks for one of the two to be closed, as it does today. The flow `task` starts no build while one is open.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `change-build`
- `pull-request-fix`
- `step-result`

## Impact

- `build/`, `internal/finalize`, the comment at the top of `config/build-workflows.yaml`, and the pages in `docs/`.
- The open Change `review-dialekt-with-rust-tools` modifies two of the same requirements in `change-build`. Once one of the two is built,
  a person brings the other up to date before its build, which otherwise stops.

By hand, after the merge:

- In `.github/workflows/build.yaml`, the description of the field `workflow` says that only `build` and `task` take one. It is to say
  that `fix` refuses any but the one that built the pull request.
