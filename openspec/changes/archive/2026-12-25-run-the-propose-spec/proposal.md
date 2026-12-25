## Why

The scenarios of `propose-step` are prose. Tests name them in a comment, and nothing checks that a test does what its
scenario says. All code is to be rewritten from its specs, and a rewrite can only be checked against a spec that runs.
A trial showed what is lost otherwise: `tally`, rebuilt from its spec alone, came out without an option that the spec
had never mentioned.

Task: [loom#601](https://github.com/tunnel49/loom/issues/601), part of
[loom#284](https://github.com/tunnel49/loom/issues/284).

## What Changes

- The four scenarios of `propose-step` are written as steps that the spec runner runs. They keep their names, and the
  requirements keep their text.
- They run against the step's definition on `main`, `config/sandbox/propose.yaml`.
- The step works as before. Only tests change.

| Scenario | Rewritten |
|---|---|
| What the propose agent is asked | Says which words of the instructions the agent is told, instead of "the step's instructions" |
| A Task gets its change | The same, with the files named |
| Told to leave decisions | Says which words the agent is told |
| What the propose agent can change | The same, and it also says that the agent finds no file that the commit lacks |

Nothing that the old scenarios say is dropped.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `propose-step`: rewrites the scenarios of its three requirements.

## Impact

- The tests in `internal/act`. `specrun.Test` in `internal/specrun` runs a spec with a named change, as `TestSpec` there
  does. The definitions of the steps fit beside `runStep`, which runs the prepare and the act job with stand-ins.
- `openspec/specs/glossary.md` says what each sentence means. The definitions have to do what it says. Other specs will use the
  same sentences, so nothing in a definition is about the step `propose` alone.
- The stand-in for Claude Code changes every file it may. It also has to try to write named files, new ones and
  existing ones. The test's user owns the workspace, so the stand-in goes by whether the group may write, as it does
  now, and folders that it makes itself are its own to write in.
- `TestWhatTheProposeAgentIsAsked` and `TestWhatTheProposeAgentCanChange` show the same scenarios and go. The text of the
  whole message is still shown in `internal/prepare`.
