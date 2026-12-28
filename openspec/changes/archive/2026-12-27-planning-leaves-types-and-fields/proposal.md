## Why

Tackler now manages the organization's issue types and issue fields, from its `config/github/issues.yaml`
([tackler#436](https://github.com/tunnel49/tackler/issues/436)). loom's planning run still sets both from its own list,
which is older: its next applied run would turn the type Goal on again and report every new field as unknown. Two
places that decide the same settings undo each other's work, so one of them has to stop.

This is [loom#920](https://github.com/tunnel49/loom/issues/920).

## What Changes

- A planning run no longer reads or writes issue types and issue fields, and `config/planning.json` no longer lists them.
- What the run does with the Weave project's items, its linked repositories and its built-in workflows stays as it is.
- The workflow is called "Setup · Project items", since that is what is left of it.

## Capabilities

### Modified Capabilities
- `planning-issue-fields`: its five requirements are removed, and one is added: "Issue types and fields are left alone".
- `planning-run`: "Project items don't hold Apply to the plan" loses the issue type from its scenario. "Any other
  difference still stops Apply" is replaced by "A project made after the plan stops Apply", since making the project is
  the only other change left.

## Impact

- `scripts/` can't be written by the factory, so this is built by hand, in the pull request that archives it.
- Decision record 0008 is amended: issue types and fields are declared in Tackler.
- The Apps `tunnel49-loom-planning` and `tunnel49-loom-readonly` keep their permissions for issue types and fields, unused.
  Taking one out is a step by hand on each App, and a manifest that differs from its App warns on every run. So it is left
  to the work on how the Apps are managed.
- Between Tackler's Apply and the merge of this Change nobody applies a planning run.
