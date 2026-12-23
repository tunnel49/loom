## Why

The factory builds a Task once the OpenSpec change it names is on `main`, and every such change is written by hand.
With no way from a Task to its change, the factory runs out of work.

Task: [loom#472](https://github.com/tunnel49/loom/issues/472), part of
[loom#471](https://github.com/tunnel49/loom/issues/471), which has the whole pipeline.

## What Changes

- A step `propose` in the sandbox. It works on a Task that names a change under `## Change` and writes that one change.
  Its agent reads the Task and the whole repository, and can change nothing but changes.
- The step's pull request holds that one change and nothing else, for a person to approve. It refers to the Task
  without closing it, since the pull request that implements the change closes it. The factory never merges it by itself.
- A change that rests on a choice nobody has made isn't written, nor one that is too big. The agent's report says what
  has to be decided, or how to split the Task.

The step's definition is `config/sandbox/propose.yaml`. Its model is `claude-opus-5-6`, it opens the whole repository for
reading and `/openspec/changes/` for change, and its instructions are, word for word:

> Write the OpenSpec change that the Task below names under `## Change`, in `openspec/changes/`, in a folder with that name. A person decides on it before it is built.
>
> The change is then built by an agent that gets its proposal, specs and task list, and nothing else of what you read or wrote. That agent works without a network and does the whole task list in one run. Its result is one pull request, which should be small enough to review in one go and leave the repository working.
>
> `openspec/config.yaml` has the repository's rules for changes, and `openspec/changes/archive/` has earlier ones to go by.
>
> Write nothing, and report why, if the Task takes more than one change, or rests on a choice that binds later changes too and that `docs/decisions/` doesn't settle. Say then how you would split it, or what a person has to decide.
>
> Otherwise say in your report what you chose where the Task left something open.

## Capabilities

### New Capabilities

- `propose-step`: what the propose step's agent is asked for, what it sees, and what it can change.

### Modified Capabilities

- `agent-sandbox`: modifies "An issue can name the change to build", and adds "The propose step is told its Task, not the change".
- `step-result`: modifies "A step on an issue ends in a pull request", and adds "A proposal's pull request holds one
  change" and "A proposal's pull request leaves its Task open".
- `factory-merge`: adds "A proposal waits for a person".

## Impact

- `config/sandbox/`, `internal/prepare`, `internal/finalize`, `internal/factorymerge`, and `internal/definition` if the
  definition is to say what kind of pull request its step opens. A definition with a name it doesn't know is refused.
- No workflow file changes. `sandbox.yaml` takes any step by its name, and gives finalize the step's name and a
  checkout of loom's `main`, in the folder that `cmd/finalize` runs in both times.
- In a pull request's description, a word such as `Closes`, `Fixes` or `Resolves` before an issue's number or link closes
  that issue at the merge. `Refs owner/name#7` in the last paragraph doesn't.
- The check `pr-title` accepts a title that starts with `docs: ` without a linked issue. It wants the same headings as
  for every other pull request.
- Changes that wait to be built are folders directly in `openspec/changes/`. Built ones are in `openspec/changes/archive/`.
- `internal/prepare` already reads the change an issue names, and has a pattern for a change's name. For every other
  step it goes on as it is: a change that the commit lacks stops the run.
- Finalize gets the Task's title and number, not its text, so it can't compare the change's name with the Task's. If they
  differ, the step `implement` stops before its agent starts.
- The step's files under `openspec/changes/` are checked by the repository's own ci, which runs OpenSpec's validation.
  The agent's image has no OpenSpec, so the agent can't run it.
- `docs/sandbox.md` and `docs/factory-loop.md`.
- A decision record is a pull request of its own and not this step's to write.
- Turning an idea into Tasks is another step's work ([loom#471](https://github.com/tunnel49/loom/issues/471)).
