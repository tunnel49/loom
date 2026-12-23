## Why

The spec runner passes over every line that isn't written exactly as a step. A THEN with another bullet, a
colon after the word or an indentation is left out without a word, and so is the second line of a step
that goes on. The scenario then passes though its outcome was never checked. `openspec validate --strict`
accepts all of these.

Task: [loom#440](https://github.com/tunnel49/loom/issues/440), part of
[loom#284](https://github.com/tunnel49/loom/issues/284).

## What Changes

- A scenario with a line that the runner can't read fails, and the failure names the line.
- A scenario with no steps fails.
- A scenario that the runner can read runs as before.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `spec-runner`: adds the requirement "Every line of a scenario is read".

## Impact

- `internal/specrun`, with the standard library alone. No spec that runs today has such a line.
- The runner's own spec, `openspec/specs/spec-runner/spec.md`, runs as a test and gets these scenarios after
  the code. They use only steps that its test defines already, so those definitions stay as they are. Until
  then the scenarios are shown by plain Go tests, as in `internal/specrun/specrun_test.go`: a runner that
  loses a line can't be trusted to say so itself.
- Tackler's copy of the runner gets the same in a change there.
