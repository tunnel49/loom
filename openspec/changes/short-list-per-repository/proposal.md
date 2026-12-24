## Why

The factory opens more pull requests in loom than people can approve: 16 were merged there in half a day on 2026-12-23,
and 26 were open the morning after. Some of them can't do much harm, such as those to the runner of the specs' scenarios.
Most others change the sandbox, whose mistakes reach every repository. The workflow `factory-merge` merges without a
person's approval, but only knows whole repositories, so it can't be used in loom.

Task: [loom#629](https://github.com/tunnel49/loom/issues/629), part of
[weave#38](https://github.com/tunnel49/weave/issues/38).

## What Changes

- A repository on the workflow's list can have a short list of paths. There the workflow merges only a pull request that
  stays within it, isn't text alone, and builds a change that a person approved.
- A repository without a short list works as before.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `factory-merge`: adds "A repository can have a short list".

## Impact

- `internal/factorymerge`, the comment in `config/factory-repositories.yaml` and `docs/sandbox.md`. No workflow file changes.
- An entry on the list is `repository`, its name with the owner, and `short-list`, which can be left out. The paths are
  written as in a step's definition, such as `/internal/specrun/` or `/docs/design.md`. The list stays empty: loom joins in a
  change of its own, once its pull requests are reviewed and a merge asks for the reviews.
- The short list says what is allowed, never what is forbidden. A new folder therefore needs a person until it is added.
- The step's policy still holds beside the short list, and nothing under `.github/` merges.
- A change a person approved is one that is on `main`: the issue names it under `## Change`, as `internal/prepare` reads it, and
  its folder is in `openspec/changes/` in the commit that the pull request's commit sits on. The job's token can read issues,
  since the repositories are public.
- The new record 0036 goes with this proposal and takes the place of 0026, which kept loom out.
