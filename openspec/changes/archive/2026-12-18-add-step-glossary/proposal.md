## Why

Specs are now executable, but any sentence can become a step: a spec author writes a new
phrasing, a test author binds it, and the step language grows with no one deciding it should.
For scenarios to be the specification we review and agree on, the language they are written in
has to be written down and reviewed too. A step glossary is that language: the steps a spec may
use and what each one means, checked by the runner, so a new step comes in only through a
reviewed edit of the glossary.

Task: [#300](https://github.com/tunnel49/loom/issues/300) (Story [#284](https://github.com/tunnel49/loom/issues/284)).

## What Changes

- A step glossary, `openspec/glossary.md`: each step a spec may use (its text with `{}` for
  each value in backticks) and what it means, one Markdown list item per step.
- The runner checks a spec against the glossary: a scenario step that isn't in it fails its
  scenario, a step definition the test registers that isn't in it fails the run, and an entry
  that doesn't say what its step means fails the run.
- spec-runner's own steps go into the glossary, and its own spec runs checked against it.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `spec-runner`: adds the requirements "A spec uses only steps from the glossary", "Every step
  definition is in the glossary" and "A glossary entry says what its step means".

## Impact

`internal/specrun` and its test; a new file, `openspec/glossary.md`. No workflow change: ci's
`go test ./...` runs it. Tackler's copy of the runner is untouched; moving it onto a glossary of
its own is a later Task.
