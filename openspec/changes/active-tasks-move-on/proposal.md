## Why

A Task has two phases: its change is written, and once that is approved, its code is built. Each is a flow of its own, and
someone has to look up which one is due and fill in the form for it. On 2026-12-23 every run on loom's Tasks was started
that way, and an approved change waited until somebody noticed it.

Task: [loom#521](https://github.com/tunnel49/loom/issues/521), part of
[loom#471](https://github.com/tunnel49/loom/issues/471).

## What Changes

- A flow `task` in `build/` works on a Task that has the label `loom:active`. It finds out which phase is due and does it,
  as the flow `propose` or the flow `build` does today.
- When nothing is due, it starts nothing and says why.

The label says that the factory works on the issue, and nothing about where the issue stands. The flow never sets it or
takes it off.

## Capabilities

### New Capabilities

- `active-tasks`: which phase of an active Task the flow starts, and when it starts none.

### Modified Capabilities

None.

## Impact

- `build/` alone, and `docs/factory-loop.md`. The form of `build.yaml` takes the name of any flow in `build/`.
- The flow `propose` comes with the change `propose-in-a-flow`, which is built first. The phases are what these two flows
  do already. Temporal has one open workflow per repository, with the repository as its ID, so a phase runs within the
  flow `task` and isn't started as another.
- A Task names its change under the heading `## Change`, on the first line there that isn't empty, sometimes in backticks.
  `internal/prepare/change.go` reads it. `build/` is a Go module of its own and needs a small copy of that.
- On `main`, a change is the folder `openspec/changes/<name>/`. Once it is built, it is archived as
  `openspec/changes/archive/<date>-<name>/`.
- Finalize opens the pull requests of both phases as `tunnel49-loom-finalize[bot]`, from a branch `<step>/<issue>-<slug>`,
  where the step is `propose` or `implement`.
- GitHub's REST API gives all that is needed: `/issues/{number}` has the state, the type and the labels,
  `/issues/{number}/dependencies/blocked_by` the issues that block it with their state, `/pulls` the open pull requests and
  `/contents/{path}` a folder on `main`. Tried 2026-12-23 without a token on loom, which is public as all repositories of
  the factory are.
- The form stays the only start. Starting the flow from the label and from a merge takes workflow lines, which are written
  by hand after this ([loom/ADR-0031](https://github.com/tunnel49/loom/pull/546)). Who may set the label off is checked there.
