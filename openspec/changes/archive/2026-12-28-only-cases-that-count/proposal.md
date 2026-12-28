## Why

Since 2026-12-27 the factory turns down a Story that wouldn't have helped anybody. The first time it was tried for real, on
[loom#742](https://github.com/tunnel49/loom/issues/742), it didn't. It went through the three cases in the text and wrote that 16 failed runs
"would have failed just the same", that the second fault would "probably not" have been found, and that the third was corrected and tested
already. Then it accepted the Story all the same ([run](https://github.com/tunnel49/loom/actions/runs/52188710625)).

It is told to turn a Story down when "hardly anything would have gone better for anybody". It has to weigh that by itself, and one weak case was
enough for it to go on.

Task: [loom#902](https://github.com/tunnel49/loom/issues/902), part of [loom#471](https://github.com/tunnel49/loom/issues/471).

## What Changes

The agent of the step `split` is told which cases don't count: one that would have gone the same way, one that is put right already, and one where
the text doesn't tell what it cost somebody. When none is left, it turns the Story down and says what is missing.

Nothing else changes: not what it hands back, nor what the factory writes on the Story.

## What the agent is told

In `config/sandbox/split.yaml`, the passage that begins with "Turn the Story down in these three cases." and ends before "Otherwise leave
`turned_down` empty." becomes, word for word:

> Turn the Story down in these two cases. Say why as `turned_down`, in a few plain sentences, and hand back no Task and no question:
> - no case is left once you take out those that would have gone the same way, those that something else than the Story's own sub-issues has put right already, and those where the text doesn't tell what it cost somebody. Say what is missing
> - it holds more than one Story. Say that it is a Proposal, and name the Stories in it

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `split-step`: modifies "The split step turns down what shouldn't be built as it is".

## New sentences

None.

## Impact

- `config/sandbox/split.yaml`, the test of the spec `split-step` in `internal/act`, which names the changes whose scenarios it runs, and
  `docs/sandbox.md`.
- More Stories are turned down than today, among them some whose text only leaves out what the fault cost.

By hand, once this is on `main`: start the flow `split` for loom#742, opened again with the label `loom:active` for that run alone. It is
turned down.
