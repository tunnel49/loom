## Why

When a step has built a change, finalize merges it into the specs with OpenSpec. For that it installs a package from npm and
runs it in a container of an image from Docker Hub, each time, in the job that may sign in to GitHub as the factory's App.
All of it is there for a small merge: a script of about 40 lines merged all 122 past spec changes of loom again, and 121 of
them gave the same requirements as OpenSpec. When npm or the container's registry can't be reached, a change that is done stays
unarchived, and a person archives it by hand.
That loom does this merge itself is decided in
[weave/ADR-0030](https://github.com/tunnel49/weave/blob/main/docs/decisions/0030-our-own-spec-format/adr.md).

Task: [loom#851](https://github.com/tunnel49/loom/issues/851), part of
[weave#75](https://github.com/tunnel49/weave/issues/75).

## What Changes

- Finalize merges a built change into the specs and moves it to the archive with Go code of loom's own. It fetches and runs no
  package for that.
- What OpenSpec refuses to merge, finalize refuses too, and the pull request says why, as today.
- `config/openspec/` and the code that installed and ran OpenSpec go.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `step-result`:
  - removes "The pull request archives the change it builds". "A built change is merged into the specs and archived" and "The
    merge changes only what the change names" take its place.
  - removes "A change that can't be archived stays". "A change that doesn't fit its specs is refused" and "A change that isn't
    archived stays" take its place.

They are removed and added, not modified, because two of their scenarios go: "Another version than ci's" and "OpenSpec can't be
run". OpenSpec refuses a modified requirement that leaves out a scenario, and it still archives this change.

## Impact

- `internal/finalize`, `config/openspec/`, `docs/sandbox.md`, `docs/factory-loop.md` and `docs/conventions.md`.
- What stays as it is: when finalize archives and for which steps, that it works on the commit's index and not on the working
  tree, and how the reason is cut, made harmless and shown on the run page and in the description.
- Not in it: ci's check of the specs, which still runs OpenSpec at `OPENSPEC_VERSION` in `.github/workflows/ci.yaml`; the form
  of changes; and where they are.
- **The form of a change's part for a spec,** `openspec/changes/<change>/specs/<spec>/spec.md`. Under `## ADDED Requirements`
  and `## MODIFIED Requirements` stands each requirement whole, from `### Requirement: <name>` with its `#### Scenario: <name>`
  headings to the next requirement or `##` heading. Under `## REMOVED Requirements` the text after the heading is a reason, which
  goes nowhere. Under `## RENAMED Requirements` stand pairs of lines:

  ```markdown
  - FROM: `### Requirement: An old name`
  - TO: `### Requirement: A new name`
  ```

  A part can start with a line `# Spec Delta`, which means nothing, and with `## Purpose`. Its sections come in any order, and
  are merged in this one: renamed, removed, modified, added. So a requirement can be renamed and modified by its new name, as
  past changes did.
- **The form of a spec:** `# <spec> Specification`, `## Purpose` with its text, and `## Requirements` with the requirements. One
  empty line stands between any two of these parts and after each heading of level one or two, and the file ends with one line
  break. If a spec has another `##` section after its requirements, what is added comes before that section.
- A Purpose in a change's part for a spec that is there already is passed over: the spec keeps its own.
- A renamed requirement that is also modified has to keep its scenarios too. OpenSpec 2.3.0 refuses such a change as well, tried on
  2026-12-27. One past change in the archive, `open-code-folders`, did move a scenario out of a requirement that it renamed. A
  change that means to drop a scenario removes the requirement and adds one with another name, as this one does.
- What OpenSpec checks beyond the merge, such as a requirement's length, finalize doesn't check. loom's ci does, on the pull
  request.
- `internal/specrun` already merges added, changed and removed requirements in memory, and `internal/prepare` already reads which
  requirements a change touches. Their code can be used, but what they accept stays as it is: the spec runner also takes a new
  spec without a Purpose, and specs without a heading `## Requirements`.
- The agent that builds this finds neither the archive nor other changes in its workspace, so its tests bring their own specs and
  changes. The rules above were tried on 2026-12-27 with a script on the 106 changes in loom's archive: merged by day, in an
  order within each day that fits, they give the requirements of all 30 specs as they are on `main`, word for word, once the
  change `open-code-folders` is let through.
