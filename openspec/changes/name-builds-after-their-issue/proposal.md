## Why

In Temporal's list of workflows, every build of a repository has the same name, such as `loom-e2e`, and so has the page
of each build. Which issue a build is for shows only after opening it, in its input. Whoever looks for the build of one
issue has to open them one by one.

The name is the Workflow ID. Today that is the repository alone, because Temporal allows one open workflow per ID: the
name is also what keeps a repository to one build at a time, and how a job finds the build that a lost job left. A name
with the issue in it can do neither, so both need another way in the same change.

Task: [loom#555](https://github.com/tunnel49/loom/issues/555), part of
[loom#453](https://github.com/tunnel49/loom/issues/453).

## What Changes

- A build is named after its repository and issue, such as `loom-e2e#55`. Another flow has its own name before that, such
  as `review loom-e2e#55`, like the title of its GitHub run.
- While it runs, a build or other flow holds its repository's lock: a small child workflow that is named after the
  repository alone, such as `loom-e2e`. Temporal refuses a second one, however the second build was started.
- A job finds a build that was left by the lock or, when that build held none yet, among the open workflows.
- The report of what Temporal bills finds a repository's last build under the new names, and counts a lock with the build
  that held it.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `change-build`: modifies "One build at a time per repository", "A build survives the job that runs it" and "Temporal's
  page says what a build does".
- `temporal-use`: modifies "Use and cost are shown".

## Impact

- `build/`, `docs/factory-loop.md` and `docs/glossary.md`. No workflow file changes.
- It comes after `show-the-failed-step` ([loom#551](https://github.com/tunnel49/loom/issues/551)), whose code is on `main`
  and whose spec isn't in `openspec/specs/` yet. "Temporal's page says what a build does" starts from the text in that
  change, so this one is archived after it.

The lock:

- Every flow holds it, also one that is added later, which needs no code of its own for that.
- A build frees it with a signal when it is done, and ends once the lock has ended. When the build closes in any other
  way, for example because someone terminates it, Temporal ends the lock (the parent close policy "terminate"). That can
  take a moment, in which a new build is still refused.
- In Temporal's Go SDK, cancelling a workflow also cancels its child workflows. A cancelled build still waits for its
  step's run to end, and the lock has to last until then.
- A build that is refused the lock ends at once and doesn't wait inside Temporal: only one is then open, and waiting costs
  nothing. As today, the job does the waiting. It finishes what is open in the repository first, and starts its own build
  again when that was refused.
- The lock's workflow type and its signal show on Temporal's page by their names, so those are in plain words too.

Finding a build that was left:

- The lock's parent is the build that holds it, and Temporal gives it without delay. A build whose job was lost before
  the lock was taken is only in Temporal's list, which can lag a moment. The Task Queue of a repository's flows is the
  repository's name, and the list can be searched by it.
- Two flows `review` for one issue have the same name, also when their commits differ. As today, a job takes an open one
  for its own only when the commit is the same too.

A build that is open when this is merged:

- It has the repository's name, which is also the lock's. A lock has a parent and a type of its own, and such a build
  hasn't. It keeps others out by its name, as before, and must not take a lock: its history has none, so Temporal
  couldn't go on with it.
- It can stay open for 6 hours at most. The report still meets builds with the old name for the 90 days that Temporal
  keeps them.

Cost and tests:

- A lock adds its start and its signal to what a build costs. The report counts both from the lock's history, like a
  build's. Whether Temporal also bills the build for starting a child isn't known. A person compares the report with
  Temporal's usage page after the first builds.
- Temporal's list shows two entries for each build: the build and its lock.
- Tests against Temporal's local server run where `LOOM_TEMPORAL` names its program, as in ci, and skip themselves
  elsewhere. Temporal's test environment, which needs no server, also runs child workflows.
