## Why

The purpose of a piece of work should be right before anything is designed. Today nobody is asked for it. With
[loom#855](https://github.com/tunnel49/loom/issues/855), a missing purpose was found only in the finished design, where a few
lines beforehand would have been enough to correct. The factory already has the place for them: the flow `discuss` answers
people's comments. But it does so on Tasks alone, and on a Story it does nothing.

Task: [loom#878](https://github.com/tunnel49/loom/issues/878), part of
[loom#876](https://github.com/tunnel49/loom/issues/876).

## What Changes

- The flow `discuss` runs a round on an active Story as it does on an active Task. Other types still get nothing.
- On a Story, the answer gives the goal as the agent understands it: who gains what, the limits that people have set, and how
  we'll see that it worked. What nobody has said is asked, with a suggestion, and never guessed.
- The step `discuss` is told the type of its issue. Today its message doesn't say it, so the agent couldn't tell a Story from
  a Task.

## The instructions

`config/sandbox/discuss.yaml` gets these lines after the last paragraph of its instructions, word for word. What stands there
today stays as it is:

> When the issue is a Story, your answer also drafts its goal, so that a person can correct it before anything is designed. Then this holds too:
> - understood: give the whole goal here instead, in a few lines and as corrected so far, in every answer that isn't empty, so that the newest answer can be read alone. The goal is who gains what, the limits that people have set, and how we'll see that it worked.
> - questions: ask also for each of these that nobody has said. Never fill it in with a guess.
> - Leave all four empty only when an earlier answer has given the goal.
> - What counts as said is the Story's text and what people wrote. Your own earlier answers are suggestions until a person agrees. So is what `t49-wren` wrote, the account that Claude's sessions write with, unless the comment begins with "Passed on from the owner:". Such a comment counts as a person's, but never as a yes to the goal.
> - Split nothing into Tasks, and design nothing.

## Limits to hold to

- The goal is in the comment alone. The factory doesn't change the Story's text.
- The answer keeps its four parts, their form and the limit of 250 words, and its comment looks as it does today. There is no
  new step, flow or reviewer.
- On a Task, the agent is asked what it is asked today.

## Capabilities

### Modified Capabilities

- `discuss-step`: adds "On a Story the discuss step drafts the goal" and "Only a person says yes to a Story's goal", and
  modifies "The discuss step is told the issue itself".
- `issue-discussion`: renames "Only an active Task gets a round" to "Only an active Task or Story gets a round", and modifies
  it.

## Impact

- `build/`, `internal/prepare`, `config/sandbox/discuss.yaml`, `docs/factory-loop.md` and `docs/sandbox.md`.
- The first line of the step's message names the type: `The issue to work on, tunnel49/loom#876, of the type Story:`. For an
  issue without a type, and for every other step, that line stays as it is.
- GitHub's REST API gives the type: `GET /repos/{owner}/{repo}/issues/{number}` has `"type": {"name": "Story"}`, or `null`.
  `build/` reads it there already. The prepare job asks for it only for the step `discuss`. The GraphQL query for the issue's
  text serves every step in every repository, so it stays as it is.
- The heading above the comments, "The Task's discussion", stays too: other steps share it.
- Where the flow says why it runs no round, its words have to fit a Story as well as a Task.
- Whose comments make a round due stays as it is, also for `t49-wren`, which has Write in loom. What that account's words
  count for is only told to the agent, which already gets each comment with who wrote it.
- `t49-wren` is an account of Claude's sessions and no person's, so naming it keeps to the rule that no person is named in
  code or config (record 0007).
- Tests can show what the agent is told, and not what the model makes of it.

By hand, after this:

- `.github/workflows/start-task.yaml`: a comment starts the flow `discuss` on a Story too, and there also one by `t49-wren`
  that begins with "Passed on from the owner:". Until then, the form of `build.yaml` starts a round on a Story.
- The purpose of the spec `issue-discussion` says "one of loom's Tasks". It becomes "one of loom's Tasks or Stories", which a
  change's specs can't do.
- A round on a real Story, one with a correction after it, and one on a Story that doesn't say who gains what.

Not in this change: that the step `propose` reads the Story, and what a yes to the goal leads to.
