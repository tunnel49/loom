# Provisional: product repos call loom's agent workflows

**Decided:** implement, fix, chat and merge are reusable workflows in loom. A product repo holds only a
short caller for each.

**For your change**
- Fix an agent in loom, never in a product repo.
- Callers use `@main`, so a mistake on loom's `main` reaches every repo at once. Try a change on
  `loom-e2e` first.
- A called workflow can only keep or reduce the caller's permissions. A new permission has to be added in
  every caller too. The callers are in [usage.md](../../usage.md).

**Turned down**
- A copy in each repo: every fix would have to be made in all of them.

**Look again when** a broken `main` has stopped product repos. Callers can then be pinned to a tag.

**Evidence:** 2026-12-09. None, reasoning only.
