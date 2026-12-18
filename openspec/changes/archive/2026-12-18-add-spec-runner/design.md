## Context

Scenarios already live in `openspec/specs/<capability>/spec.md` as `#### Scenario:` headings
with bold-keyword bullets. The runner must keep that file as the one source.

## Decisions

### Decision 1: Our own reader of spec.md, not godog

godog (Cucumber for Go) reads `.feature` files only, so every scenario would need a second copy
outside `spec.md`, and it is a dependency where loom's Go code is standard library only. The
first version reads `spec.md` itself; godog stays possible for a later rewrite once the step
language has settled.

### Decision 2: Step definitions are matched by their text with the arguments taken out

A step's text with each backtick span replaced by a placeholder names its definition; the spans
are the arguments, in order. A definition is written the way the step reads, so a reviewer can
find it by the sentence, and no pattern language has to be learned yet.

## Risks / Trade-offs

- Step texts must match their definitions exactly: a reworded step is an undefined step. That
  fails loudly, which is wanted while the language is young.
