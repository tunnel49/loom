## Why

`docs/conventions.md` says, under "Issues", what a Story, a Task and a change are. The steps `split` and `propose` don't use it: their
definitions in `config/sandbox/` say it in words of their own, and the two have drifted apart. Both call a change "small enough to review in
one go", which the conventions don't say. On 2026-12-27 the step `split` made seven Tasks by that measure. So the factory files Tasks by
another definition than the one people agreed on, and whoever corrects the conventions doesn't correct the factory.

`split` also asks what "people get" from each Task. A Task needn't have a value of its own: that may come only once all of the Story's Tasks
are done.

Task: [loom#925](https://github.com/tunnel49/loom/issues/925), part of [loom#471](https://github.com/tunnel49/loom/issues/471).

## What Changes

- A step's definition can ask for loom's conventions on issues, with `issue-conventions: true`. Its agent is then told the section "Issues"
  of `docs/conventions.md`, whole and word for word, and no other section of that file.
- The section always comes from loom's `main`, like the step's definition and prompt, and never from the commit that the step works on. So it
  is the same for a Story or a Task in a repository that doesn't have loom's conventions, and a change to it needs no second edit.
- `split` and `propose` ask for it, and their own definitions go. No other step asks for it.
- `split` asks under `gives` for what the Task contributes to the Story.
- When the file or the section isn't there, the step fails before its agent starts. Otherwise a renamed heading would leave the agents with
  no definition at all, and nobody would notice.

## What the agents are told

The section comes right after the step's instructions, before the repository's `FACTORY.md` and the issue. It starts with its heading
`## Issues` and ends before the next heading of that level. This line introduces it, word for word:

> What a Story, a Task and a change are, from the conventions of loom, the factory's own repository. They hold for this work, whichever repository it is in:

In `config/sandbox/split.yaml`, two parts of the instructions change, and the rest stays. The two sentences "A Task is exactly one change in
this repository. It is small enough to review in one go and leaves the repository working." go, and the line that introduces the list
becomes, word for word:

> Each Task is for this repository, and someone who has read neither the Story nor the other Tasks understands it:

The point `gives` becomes, word for word:

> - gives: what the Task contributes to the Story, also when people get something only once all of the Story's Tasks are done

In `config/sandbox/propose.yaml`, the sentence "Its result is one pull request, which should be small enough to review in one go and leave the
repository working." goes, and the rest stays. The paragraph is then, word for word:

> The change is then built by an agent that gets its proposal, specs and task list, and nothing else of what you read or wrote. That agent works without a network and does the whole task list in one run.

"Leaves the repository working" goes with the rest, since it too says what a change is. The conventions say that a change is done in one pull
request to `main`, and that this is the unit that ships.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-sandbox`: adds "A step can be given loom's conventions on issues".
- `split-step`: modifies "The split step makes the Tasks that its Story needs", and adds "The split step goes by loom's definitions".
- `propose-step`: adds "The propose step goes by loom's definitions".

## New sentences

None. The scenarios of `split-step` and `propose-step` use sentences that the glossary has, and `agent-sandbox` is in prose.

## Impact

- `config/sandbox/split.yaml`, `config/sandbox/propose.yaml`, the Go code that reads a definition and puts together what the agent is told,
  and `docs/`. No workflow file changes: the jobs `prepare` and `act` both have a checkout of loom's `main` already.
- The form of a Task stays: `gives` keeps its name, and a filed Task still begins with "What it gives the Story".
- No new decision record. That the conventions are the one place for these rules, and that agents get the same file, is decided
  (ADR 0011). `FACTORY.md` stays the place for what is true of one
  repository, and these definitions are true of all.
- What the section "Issues" says is not changed here. loom#925 calls a Task the smallest viable change, which changes the behaviour in some
  way and is individually deployable. The section doesn't have those words: it says that a change has one intent, and is too big when its
  review would take an afternoon or part of it could ship on its own. The agents get what it says. A person who wants the other words there
  changes that file alone.

By hand, once this is on `main`, since it takes the real model: run the step `split` on a Story that has no Tasks yet, since it leaves out
what a sub-issue covers, and compare its Tasks with the conventions. The step alone files nothing.
