## Why

On 2026-12-27 the flow `split` read three Stories that it should have turned down, and objected to none.
[loom#742](https://github.com/tunnel49/loom/issues/742) got seven Tasks, though the person it was for couldn't tell from its text what it
meant or what they would get from it, and the fault behind it was fixed already.
[loom#822](https://github.com/tunnel49/loom/issues/822) was a wish that nothing had called for, and got four questions about how to build
it. [loom#562](https://github.com/tunnel49/loom/issues/562) was several Stories in one, and got ten. A person saw it each time, after the
work on how to build it was done.

The step's agent is asked only how to split a Story. Nothing asks it whether the Story makes sense or is worth building.

Task: [loom#902](https://github.com/tunnel49/loom/issues/902), part of [loom#471](https://github.com/tunnel49/loom/issues/471).

## What Changes

- The agent of the step `split` first says in one or two plain sentences what the Story means and what someone gets from it. It goes only by
  the Story's title and text. The comment on the Story begins with those sentences.
- The agent turns a Story down when it can't say that, when the work would really have prevented or given next to nothing, and when the Story
  holds more than one Story. The flow then files no Task, and its comment says why and asks nothing.

It is the same agent in the same run. The flow leaves a Story that is turned down open and as it is: what happens to it is up to a person.

## What the agent is told

In `config/sandbox/split.yaml`, these paragraphs come right after the first one, "Split the Story below into the Tasks …", word for word:

> First say as `means`, in one or two plain sentences, what the Story means and what someone gets from it, so that a person who knows nothing of the code understands it. Go only by its title and text for that, and not by what its sub-issues or the repository tell you.
>
> Turn the Story down in these three cases. Say why as `turned_down`, in a few plain sentences, and hand back no Task and no question:
> - you can't say what it means or what someone gets from it. Say what is unclear
> - its work, that of its sub-issues included, would really have prevented or given next to nothing. Go by what has happened and by what the repository has already
> - it holds more than one Story. Say that it is a Proposal, and name the Stories in it
>
> Otherwise leave `turned_down` empty.

A Story that doesn't say what is gained, or by whom, is turned down now and no longer asked about. So the paragraph on when to ask becomes, word
for word, and the rest of the instructions stays:

> Assume nothing in these two cases. Ask, with what you suggest and why, and leave out every Task that depends on the answer, even if none is left:
> - the work would go against a decision that is made. `docs/decisions/README.md` lists those
> - the work belongs in another repository

Two passages of `config/sandbox/prompt-tasks.md` would be wrong, and the rest of that file stays. In its second paragraph, the sentences from "When
you finish" up to "Nobody can answer" become, word for word:

> When you finish, the factory takes what you hand back in its form, and nothing else you write. It files the Tasks as GitHub issues and writes the rest in a comment on the Story.

The first point under "A good result looks like this:" becomes, word for word:

> - Every Task can be traced to the Story. Unless you turn the Story down, everything that it asks for is in a Task, a sub-issue or a question, or the repository has it already, or it was closed as not planned.

## What it hands back

The object gets two more parts before `tasks` and `unclear`, both texts and both required. `tasks.json` holds the same:

```json
{
  "means": "Writers can see how long a text is without opening it, so they know when it is short enough to send.",
  "turned_down": "",
  "tasks": [],
  "unclear": []
}
```

- `turned_down` is empty unless the Story is turned down. Then it is the reason, and `tasks` and `unclear` are empty lists.
- `means` may be empty only when the Story is turned down. When it isn't empty then, that is right too.
- A text of nothing but white space counts as empty.

Finalize refuses anything else, as it does with other wrong forms.

## The comment on the Story

When the Story isn't turned down, the comment begins with what the Story means and goes on as today:

```markdown
**What the factory takes this Story to mean:** Writers can see how long a text is without opening it, so they know when it is short enough to send.

**The factory's agent split this Story into Tasks.** ([run](https://github.com/tunnel49/loom/actions/runs/101))

**Tasks**
- #482
```

When it is turned down, this is the whole comment:

```markdown
**The factory turned this Story down and filed no Task.** ([run](https://github.com/tunnel49/loom/actions/runs/101))

This is a Proposal, since it holds more than one Story: counting words, checking the spelling, and sending texts to a printer.
```

What the Story means is made harmless and put on one line, as `oneLine` in `build/discuss.go` does, and the reason is made harmless, as `harmless`
there does. When there is nothing to file and the Story isn't turned down, there is still no comment.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `split-step`: adds "The split step says first what its Story means" and "The split step turns down what shouldn't be built as it is", and
  modifies "The split step asks only what a person has to answer".
- `story-split`: adds "A Story that is turned down gets the reason and no Task", and modifies "The Story gets one comment".
- `step-result`: modifies "Tasks are checked, shown and handed on".
- `step-artifacts`: modifies "Every artifact is encrypted", since the artifact `tasks` holds the two new texts too.

## New sentences

None. The scenarios of `split-step` run as tests with sentences that the glossary has. There, an agent that is asked for Tasks now hands back a text
for `means`, an empty `turned_down` and two empty lists.

## Impact

- `config/sandbox/split.yaml`, `config/sandbox/prompt-tasks.md`, `internal/tasks`, `internal/finalize`, the tests of `internal/act`, `build/`,
  `docs/sandbox.md` and `docs/factory-loop.md`. No workflow file changes, and no App gets a new right.
- `build/` is a Go module of its own with its own copy of the form, and refuses a part it doesn't know. So the form changes in both places.
- When GitHub refuses the comment, the flow fails with GitHub's message, as today. For a Story that is turned down, its message can't say that Tasks
  were filed.

By hand, once this is on `main`, since it takes the real model: start the flow `split` from the form of `build.yaml` for each of three Stories. The
flow takes only open Stories with the label `loom:active`. So for that run alone loom#742 is opened again, the type of loom#562 is set back to
Story, and each has the label.

- loom#742 is turned down because its text doesn't make clear what it means or what someone gets from it.
- loom#562 is turned down as a Proposal.
- [loom#904](https://github.com/tunnel49/loom/issues/904) isn't turned down, and what the comment says of it is right. This run can file Tasks.

Not in this change: closing a Story, changing its type or splitting a Proposal into Stories.
