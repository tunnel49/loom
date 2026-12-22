# 0020 — Rely on established practices, not on a vendor, and expect to change

Date: 2026-12-22 · Status: accepted (chosen 2026-12-22)

## Context
Models, harnesses and advice on how to use them change within months. Loom's choices today name
particular products: Claude Code, Anthropic's guide and skill-creator
([ADR 0016](0016-own-prompt-in-claude-code.md), [ADR 0017](0017-instructions-from-a-specification.md)).
Read on their own, those records could look like a commitment to one vendor.

## Decision
- **What matters is that we use established practices and metrics,** not exactly whose they are. A
  named product is today's choice.
- **We stay curious and willing to adapt** as the landscape changes.
- **Code is cheap,** so refactoring, rewriting and duplicating it are expected, not signs that
  something went wrong.

## Consequences
- Replacing a tool or a source that a record names is a normal change: the record is updated.
- [docs/sources.md](../sources.md) says what we took from each source, so it is clear what a
  replacement has to give us.
- That something is already built is not a reason in itself to keep it.
