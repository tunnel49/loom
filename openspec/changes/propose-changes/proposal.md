## Why

The factory builds only an issue that names an OpenSpec change, and every such change is written by hand. With no
way from an idea to a change, the factory runs out of work.

Task: [loom#472](https://github.com/tunnel49/loom/issues/472), part of
[loom#471](https://github.com/tunnel49/loom/issues/471), which has the whole pipeline.

## What Changes

- A step `propose` in the sandbox. Its agent reads an issue and the whole repository, and writes one OpenSpec
  change, the first one towards the issue that isn't there yet. It can change nothing else.
- The step's pull request holds that one change and nothing else, for a person to approve. It is named after the
  change, merging it leaves the issue open, and the factory never merges it by itself. An issue that takes three
  changes gives three pull requests, one run after the other.
- A change that rests on a choice nobody has made isn't written. The agent's report says what has to be decided.

The step's definition is `config/sandbox/propose.yaml`. Its model is `claude-opus-5-6`, it opens the whole repository for
reading and `/openspec/changes/` for change, and its instructions are, word for word:

> Work out which OpenSpec changes it takes to deliver what is asked for below, and write the first one that isn't in the repository yet, in a folder of its own in `openspec/changes/`. A person decides on it before it is built, and you are asked again for the next one.
>
> The change is then built by an agent that gets its proposal, specs and task list, and nothing else of what you read or wrote. That agent works without a network and does the whole task list in one run. Its result is one pull request, which should be small enough to review in one go and leave the repository working.
>
> `openspec/config.yaml` has the repository's rules for changes, and `openspec/changes/archive/` has earlier ones to go by. In the proposal, link the issue below as the one the change comes from.
>
> Some choices bind later changes too. Where one is needed and `docs/decisions/` doesn't settle it, a person makes it before the change is written. Write a change that doesn't rest on it, or none.
>
> In your report, give the whole list of changes you see in the order to build them, what you chose where the request left something open, and what a person has to decide.

## Capabilities

### New Capabilities

- `propose-step`: what the propose step's agent is asked for, what it sees, and what it can change.

### Modified Capabilities

- `step-result`: modifies "A step on an issue ends in a pull request" and "The pull request follows the conventions",
  and adds "A proposal's pull request holds one change" and "A proposal's pull request leaves its issue open".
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
- Changes that wait to be built are folders directly in `openspec/changes/`. Built ones are in `openspec/changes/archive/`.
- `internal/prepare` already has a pattern for a change's name.
- The step's files under `openspec/changes/` are checked by the repository's own ci, which runs OpenSpec's validation.
  The agent's image has no OpenSpec, so the agent can't run it.
- `docs/sandbox.md` and `docs/factory-loop.md`.
- A decision record is a pull request of its own and not this step's to write.
- The step reads the issue's title and text, as every step does. Its discussion comes with
  [loom#478](https://github.com/tunnel49/loom/issues/478), and an answer on the issue with [loom#479](https://github.com/tunnel49/loom/issues/479).
- Filing a Task for each merged change is [loom#473](https://github.com/tunnel49/loom/issues/473), not part of this.
