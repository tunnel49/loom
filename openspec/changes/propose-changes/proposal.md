## Why

The factory builds only an issue that names an OpenSpec change, and every such change is written by hand. With no
way from an idea to a change, the factory runs out of work.

Task: [loom#472](https://github.com/tunnel49/loom/issues/472), part of
[loom#471](https://github.com/tunnel49/loom/issues/471), which has the whole pipeline.

## What Changes

- A step `propose` in the sandbox. Its agent reads an issue and the whole repository, and writes one to four OpenSpec
  changes. It can change nothing else.
- The step's pull request is a design for a person to approve. Its title is that of a `docs` change, merging it
  leaves the issue open, and the factory never merges it by itself.

The step's definition is `config/sandbox/propose.yaml`. Its model is `claude-opus-5-6`, it opens the whole repository for
reading and `/openspec/changes/` for change, and its instructions are, word for word:

> Break what is asked for below down into OpenSpec changes, and write each one in a folder of its own in `openspec/changes/`. A person decides on them before anything is built.
>
> Each change is then built by itself, on top of those before it, by an agent that gets the change's proposal, specs and task list, and nothing else of what you read or wrote. That agent works without a network and does the whole task list in one run. Its result is one pull request, which should be small enough to review in one go and leave the repository working.
>
> `openspec/config.yaml` has the repository's rules for changes, and `openspec/changes/archive/` has earlier ones to go by. In each proposal, link the issue below as the one it comes from.
>
> Write at most four changes. If it takes more, write the first four. In your report, give the changes in the order to build them, what you chose where the request left something open, and what is left.

## Capabilities

### New Capabilities

- `propose-step`: what the propose step's agent is asked for, what it sees, and what it can change.

### Modified Capabilities

- `step-result`: modifies "A step on an issue ends in a pull request", and adds "A proposal's pull request leaves its
  issue open".
- `factory-merge`: adds "A proposal waits for a person".

## Impact

- `config/sandbox/`, `internal/finalize`, `internal/factorymerge`, and `internal/definition` if the definition is to say
  what kind of pull request its step opens. A definition with a name it doesn't know is refused.
- No workflow file changes. `sandbox.yaml` takes any step by its name, and gives finalize the step's name and a
  checkout of loom's `main`, in the folder that `cmd/finalize` runs in both times.
- In a pull request's description, a word such as `Closes`, `Fixes` or `Resolves` before an issue's number or link closes
  that issue at the merge. `Refs owner/name#7` in the last paragraph doesn't.
- The check `pr-title` accepts a title that starts with `docs: ` without a linked issue. It wants the same headings as
  for every other pull request.
- The step's files under `openspec/changes/` are checked by the repository's own ci, which runs OpenSpec's validation.
  The agent's image has no OpenSpec, so the agent can't run it.
- `docs/sandbox.md` and `docs/factory-loop.md`.
- Filing a Task for each merged change is [loom#473](https://github.com/tunnel49/loom/issues/473), not part of this.
