## Why

The flow `split` ran on three real Stories on 2026-12-27 and filed no Task for any of them: it asked 4 questions on
[loom#822](https://github.com/tunnel49/loom/issues/822#issuecomment-8119614838), 10 on
[loom#562](https://github.com/tunnel49/loom/issues/562) and 5 on [loom#742](https://github.com/tunnel49/loom/issues/742). Each question
came with a good suggestion. But the step's agent is told to leave out every Task that rests on something unclear, and in a real Story
nearly everything does. So a person has to answer a list before there is anything to see. Some of the questions needed no answer either:
the agent had looked it up.

A filed Task starts nothing by itself. A person looks at it first and can correct or close it, so a wrong assumption costs little there.

Task: [loom#901](https://github.com/tunnel49/loom/issues/901), part of [loom#471](https://github.com/tunnel49/loom/issues/471).

## What Changes

- Where a Story leaves something open, the step `split` hands back the Task all the same, built on what its agent suggests, with what the
  Task assumes. The flow shows that in the filed Task, right after what it gives the Story.
- The agent still asks, and leaves out what depends on the answer, in three cases only: the Story doesn't say what is gained or by whom, the
  work would go against a decision that is made, or it belongs in another repository.

The Story is still never changed, a filed Task still gets no label, and the comment on the Story keeps its form.

## What the agent is told

The instructions in `config/sandbox/split.yaml` become, word for word:

> Split the Story below into the Tasks that give people what it promises. Each Task is then designed and built on its own.
>
> Hand back every Task that the Story needs, however many, with what has to be done first at the top, and as `unclear` the questions that a person has to answer. The Story's sub-issues, open and closed, are told after it. Hand back only what they don't cover, and nothing that was closed as not planned.
>
> A Task is exactly one change in this repository. It is small enough to review in one go and leaves the repository working. Someone who has read neither the Story nor the other Tasks understands it:
> - title: what is true once it is done
> - gives: what people get from it of what the Story is for
> - assumes: each thing that the Task takes as settled and the Story leaves open, with why you settled it so. Empty if there is none
> - must_hold: what has to be true of the result, and not how to get there. Every limit that the Story sets is in each Task that it holds for
> - done_when: what someone can look at to see that it is done
> - change: a name for its OpenSpec change, in lower case with hyphens, that no sub-issue and nothing in `openspec/changes/` has yet
> - after: the names of the changes that have to be done before it, from your list or the sub-issues
>
> A filed Task starts nothing by itself: a person looks at it first and can correct or close it. So where the Story leaves something open, also a choice that nobody has made yet, settle it as you would suggest, build the Task on that, and say so in each Task that rests on it.
>
> Assume nothing in these three cases. Ask, with what you suggest and why, and leave out every Task that depends on the answer, even if none is left:
> - the Story doesn't say what is gained, or by whom
> - the work would go against a decision that is made. `docs/decisions/README.md` lists those
> - the work belongs in another repository
>
> Ask nothing else. What you can look up or settle yourself isn't a question.

In `config/sandbox/prompt-tasks.md`, the first point under "A good result looks like this:" would bring back questions that need no answer,
such as whether something is done already. It becomes, word for word, and the rest of that file stays:

> - Every Task can be traced to the Story, and everything that the Story asks for is in a Task, a sub-issue or a question, unless the repository has it already or it was closed as not planned.

## What it hands back

A Task gets one more part, `assumes`: a list of texts, required like the other parts. It may be empty, and no text in it may be. `unclear`
keeps its name and form. `tasks.json` holds the same:

```json
{
  "title": "Words in a file are counted",
  "gives": "Writers see how long a text is without opening an editor.",
  "assumes": ["A missing file is an error, since the other commands treat it so."],
  "must_hold": ["Empty lines don't count."],
  "done_when": ["Counting a file of three words prints 3."],
  "change": "count-words",
  "after": []
}
```

The filed Task then begins as below, and goes on as today. A Task that assumes nothing has no such heading. The texts are made harmless and
put on one line each, as those under "What must hold" are:

```markdown
**What it gives the Story:** Writers see how long a text is without opening an editor.

## What it assumes
- A missing file is an error, since the other commands treat it so.

## Change
count-words
```

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `split-step`: removes "The split step lists what is unclear". "The split step builds on its suggestion and says so" and "The split step
  asks only what a person has to answer" take its place.
- `story-split`: modifies "A filed Task says first what it gives the Story".

## Impact

- `config/sandbox/split.yaml`, `config/sandbox/prompt-tasks.md`, `internal/tasks`, `build/split.go`, `docs/sandbox.md` and
  `docs/factory-loop.md`. No workflow file changes, and no App gets a new right.
- `build/` is a Go module of its own with its own copy of the form, and refuses a part it doesn't know. So the form changes in both places.
- What the spec `step-result` says of Tasks holds as it is: a Task that lacks a part is refused, and all of it is handed on word for word.
- No new sentence for the glossary: the scenarios of `split-step` use those that are there.

By hand, once this is on `main`, since it takes the real model: start the flow `split` from the form of `build.yaml` for loom#562, loom#742
and loom#822. On the first two it has to file Tasks that say what they assume. On loom#822 it has to ask whether a change may be merged into
`main` without a person, which
[record 0026](https://github.com/tunnel49/loom/blob/main/docs/decisions/0026-an-app-merges-in-factory-repos/adr.md) rules out for loom.
