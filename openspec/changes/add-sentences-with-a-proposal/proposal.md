## Why

When a change needs a sentence that `openspec/specs/glossary.md` lacks, a person approves the sentence before the change is
built. The step `propose` writes the change, but it can write only in `openspec/changes/`. So it can name a new sentence in
its proposal and can't add it, and the agent that builds the change can't change the glossary either. Every new sentence so
far was added by hand. Once a sentence outside the glossary fails
([loom#300](https://github.com/tunnel49/loom/issues/300)), a change that needs one can't be built at all until somebody adds it.

Task: [loom#744](https://github.com/tunnel49/loom/issues/744), part of [loom#284](https://github.com/tunnel49/loom/issues/284).

## What Changes

- The step `propose` can add lines to `openspec/specs/glossary.md`, together with the change that needs them.
- A patch of `propose` that changes or removes a line there, or that holds no change, is rejected.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `propose-step`: "The propose step opens the whole repository and only changes for writing" now opens the glossary too.
- `step-result`: "A proposal's pull request holds one change" now lets new lines in the glossary come with the change.

## New sentences

None.

## Impact

- `config/sandbox/propose.yaml` and `internal/result`. `docs/sandbox.md` says what `propose` can write.
- That old lines stay is a rule in CEL in the step's definition, as the rule that `implement` only ticks its task list is.
  It holds a line's text and not its place: a line that is moved is seen by the person who reads the pull request.
- Nothing else in `openspec/specs/` is opened for `propose`.
- By hand after the build, since no agent can write there: the rule in `openspec/config.yaml` that has the proposal list its
  new sentences then says that they are added to the glossary too.
