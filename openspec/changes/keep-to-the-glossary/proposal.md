## Why

The scenarios that run as tests are meant to be a language: a short list of sentences whose meaning a person has approved, in
`openspec/specs/glossary.md`. Nothing holds a spec to that list. A scenario passes with any sentence that a test defines, so
a new one can come in with the code that it is to check, and nobody has to see it. It has shown already: the spec `spec-runner`
runs with 22 sentences that weren't in the glossary. The more specs run as tests, the more dialects there can be.

Task: [loom#300](https://github.com/tunnel49/loom/issues/300), part of [loom#284](https://github.com/tunnel49/loom/issues/284).

## What Changes

- A scenario with a sentence that isn't in the glossary fails, also when a test defines that sentence.
- A test that defines a sentence that isn't in the glossary fails.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `spec-runner`: adds the requirement "Scenarios keep to the glossary's sentences".

## New sentences

One, which is in the glossary with this proposal: `the glossary:`, the repository's glossary, as it is written in its file.

## Impact

- `internal/specrun` and its tests. `specrun.Test` is what every spec runs through, so no test of a spec has to ask for the check.
- The glossary is `glossary.md` in the folder that holds the specs' folders. Each line there that starts with a sentence in
  backticks, as in ``- `the spec is run`: …``, lists that sentence. `{}` stands for a value, as in a definition's text.
- A repository with no glossary runs its specs as before. The scenarios of `spec-runner` that don't speak of a glossary rest on
  that.
- The sentences of `spec-runner` are added to the glossary with this proposal. The agent that builds the change can read the
  glossary and can't change it.
- A scenario on a spec's list of old scenarios is still passed over, whatever its sentences.
- Tackler has a copy of the runner and gets the check when that copy is next brought up to date.
