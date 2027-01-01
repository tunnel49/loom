## Why

The four AI reviewers ask whether a change works. None asks whether it is one we want, by what has been decided. Twice on
2026-12-23 a person had to catch that: a reason that gave no reason, and instructions for an agent that said again what the agent
reads already. Loom has decision records for such things, and rules for changes and pull requests, but only a person who
remembers them holds a change against them. There are over 30 records by now, and each new one makes that harder.

Task: [loom#489](https://github.com/tunnel49/loom/issues/489), part of [loom#169](https://github.com/tunnel49/loom/issues/169).

## What Changes

- A step `review-governance` holds a change against the decision records and the rules in its repository. Every record in the
  list counts, from its merge until another replaces it. No record is named in the step.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `review-step`: adds "A reviewer holds a change against what was decided".

## Impact

- `config/sandbox/review-governance.yaml`, the tests of the review spec, `docs/sandbox.md` and `docs/factory-loop.md`. The builds and the
  flows run every step whose result is findings, so no other code and no workflow file changes.
- The definition is that of `review`, with the same model, effort, result and files, but for its comment and its instructions. These
  are, word for word:

> Review the change in change.diff before it is merged, and answer one question: does it belong here, by what has been decided? Whether it works is someone else's question.
>
> docs/decisions/README.md says which decision record applies when. openspec/config.yaml and docs/conventions.md hold the rules for changes. A record or rule that this change adds isn't decided yet. What the change was meant to do is told below, and more than that is a finding too.
>
> Each finding names the record or rule it rests on. What rests on none isn't a finding.
>
> change.diff, in the root of the repository, is what the change is. Everything beside it is the repository right after the change.
>
> Hand back at most 10 findings, the most serious first, with one problem in each:
> - weight: block if the change must not merge until it is fixed, soon if it can merge but needs a fix soon, note if it is for information
> - place: the file and line
> - problem: what the change goes against, where that is written, and what follows from it, in at most 60 words

- The instructions were written to cases that were chosen first
  ([the cases](https://github.com/tunnel49/loom/issues/489#issuecomment-8008574612)). Two of them are commits of
  [PR 544](https://github.com/tunnel49/loom/pull/544). After the merge they are run through the flow `review`, a few times each, by a person or
  a session. That is no task of the building agent.
- Its `block` and `soon` findings are threads that hold the merge, like every reviewer's.
- Weave's records, which hold for every repository, aren't in the commit it reads. They come with
  [loom#770](https://github.com/tunnel49/loom/issues/770), and the pull request's own text with [loom#771](https://github.com/tunnel49/loom/issues/771).
- In loom-e2e, which has no records, it has little to say until then.
- A build takes about 5 minutes longer, since the reviewers run one after the other.
