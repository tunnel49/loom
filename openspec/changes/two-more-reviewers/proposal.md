## Why

One reviewer alone let through three of the 28 earlier pull requests that failed when they first ran. With the same
question on another model and a general review beside it, none got through. That was counted afterwards, on old pull
requests. Reviewers cost little, so all three run now, and their comments show whether the two catch anything of their own.

Task: [loom#612](https://github.com/tunnel49/loom/issues/612), part of
[loom#169](https://github.com/tunnel49/loom/issues/169).

## What Changes

- A step `review-second-model`: the step `review` on `claude-fable-5-2`. Its instructions are those of
  `config/sandbox/review.yaml` word for word.
- A step `review-general` on `claude-opus-5-6`, with the instructions below. They hold a few facts about the live setup. In that
  trial, seven faults went unseen by every reviewer for want of one of these facts.
- Both have findings as their result, the effort `high` and the same files to read as `review`. The step `review` stays as it is,
  without the facts.

The instructions of `review-general`:

> Review the change in change.diff before it is merged. Find the problems in it that matter: bugs, wrong logic, security problems, broken error handling, and anything else that will cause trouble. Leave out style, naming and docs.
>
> change.diff, in the root of the repository, is what the commit changed. Everything beside it is the repository right after the change. What the change was meant to do is told below.
>
> Facts about the live setup that no file shows:
> - A commit's id has 64 hexadecimal digits here, not 40.
> - A page of 100 of loom's issues is over 700 KB, and one argument of a command can hold 128 KiB.
> - The GitHub Project gets renamed by hand, so its title can't be used to find it.
> - An App's token can't read the Project's built-in workflows, and the one that sets a status on an added item may be off.
> - The Apps are private, so `GET /apps/{slug}` refuses them to a workflow's own token.
>
> Hand back at most 10 findings, the most serious first, with one problem in each:

The three points of `review.yaml` on weight, place and problem follow, word for word.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `review-step`: adds "Two more reviewers look at the same commit".

## Impact

- `config/sandbox/review-second-model.yaml`, `config/sandbox/review-general.yaml`, `docs/sandbox.md` and `docs/factory-loop.md`.
- It is built after `effort-in-the-definition` and `build-runs-every-reviewer`, and needs no code. A build runs both from the
  moment they are on `main`.
- Fable hasn't run in the sandbox yet. The beta values that the pinned Claude Code sends for it are on the model proxy's list.
- Each reviewer makes a build some minutes longer, since the sandbox runs one step at a time.
