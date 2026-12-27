## Why

On 2026-12-27 the factory split [loom#742](https://github.com/tunnel49/loom/issues/742) into seven Tasks. That Story asks for one thing to
be compared with GitHub: "loom's stand-in for GitHub", the code that answers in GitHub's place in our tests. There are several such
stand-ins, and the Story doesn't say which it means. The factory assumed all of them. Four of the seven Tasks,
[loom#916](https://github.com/tunnel49/loom/issues/916) to [loom#919](https://github.com/tunnel49/loom/issues/919), come from that
assumption alone, and nothing in the Story shows a fault in those stand-ins.

The step's agent is told to settle what a Story leaves open as it would suggest, and nothing about which way to go when what is open is how
much the Story asks for. So it can take the larger reading, and a person has to sort out the Tasks that go beyond the Story.

Task: [loom#921](https://github.com/tunnel49/loom/issues/921), part of [loom#471](https://github.com/tunnel49/loom/issues/471).

## What Changes

Where a Story can be read as asking for less or for more, the agent of the step `split` is told to take the smaller reading and to hand
back no Task for the rest.

It says which reading it took in the way it says everything else that it assumes, under `assumes` in each Task that rests on it. What the
Story clearly asks for is still covered in full.

## What the agent is told

In `config/sandbox/split.yaml`, the paragraph of the instructions that begins with "A filed Task starts nothing by itself" gets two more
sentences at its end. It stays one line in the file, and becomes, word for word:

> A filed Task starts nothing by itself: a person looks at it first and can correct or close it. So where the Story leaves something open, also a choice that nobody has made yet, settle it as you would suggest, build the Task on that, and say so in each Task that rests on it. Where it can be read as asking for less or for more, settle that on the smaller reading and hand back no Task for the rest, since a person would have to sort those out. What it clearly asks for is still covered in full.

The rest of the instructions stays as it is, and so does `config/sandbox/prompt-tasks.md`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `split-step`: adds "The split step takes the smaller reading of its Story". The requirements it has stay as they are.

## Impact

- `config/sandbox/split.yaml`, the test that runs the spec `split-step`, and `docs/sandbox.md`. What the step hands back keeps its form, and
  the flow `split` files it as today.
- The three cases in which the agent asks instead of assuming stay as they are. How much a Story asks for isn't one of them.
- No new sentence for the glossary: the scenario uses those that are there.

By hand, once this is on `main`, since it takes the real model: look at the Tasks of the next real Story whose scope can be read in two ways.
They have to keep to the smaller reading and say so under "What it assumes". loom#742 can't show it: it is closed, and the flow starts no
step for a closed Story.
