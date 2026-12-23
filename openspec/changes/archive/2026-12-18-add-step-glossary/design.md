## Context

The runner matches a step to its definition by the step's text with each value in backticks
written as `{}` (spec-runner, Decision 2 of `add-spec-runner`). Any text can be bound today; the
glossary is the reviewed list of texts that may be.

## Decisions

### Decision 1: One glossary per repository, grouped by capability

`openspec/glossary.md` holds every step of the repository's specs, under `## <capability>`
headings, rather than one glossary beside each spec. Specs share steps ("the spec is run" will
serve more than one), and one file keeps them one language, so a reviewer sees a near-duplicate
phrasing when it is proposed. Tackler gets a glossary of its own when its runner moves onto
this, in a later Task. The name sits beside `docs/glossary.md`, which defines terms, not steps.

### Decision 2: A plain Markdown list in the step syntax we already use

An entry is a list item: the step in backticks, `{}` for each value (as Cucumber Expressions
write an anonymous parameter), then `: ` and its meaning. No new schema and no YAML: the file is
read by people first, and reads like the specs it serves. There is no established Gherkin
glossary format to follow; Cucumber's step definitions are code, and the closest thing, a
generated list of step patterns, has no place for meaning.

### Decision 3: "Not in the glossary" is a different failure from "no step definition"

The runner checks the glossary before it looks for a definition. A step outside the glossary
is not part of the language; a step in the glossary with no definition is part of it but not
yet bound, and keeps the existing `no step definition for …` message. Keeping them apart lets a
later Task list the known gaps (steps in the language not yet bound) without confusing them with
mistakes.

## Risks / Trade-offs

- A new step now needs two edits (glossary and definition) → wanted: the glossary edit is the
  one a reviewer reads.
