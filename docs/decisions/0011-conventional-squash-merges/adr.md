# One squashed commit per pull request, titled as a Conventional Commit

**Decided:** pull requests are squash-merged into `main`. The title is a Conventional Commit header, and the
description becomes the commit's body.

**For your change**
- Follow [conventions.md](../../conventions.md), the one place for the rules. Agents get the same file.
- Every pull request except `chore`, `docs` and `spec` closes an issue.
- The `pr-title` check enforces the title, the headings and the issue. Change the check and the
  conventions together.
- Branches inside a flow may be merged in any way. Only `main` is limited.

**Turned down**
- Merge commits: 25 pull requests gave 80 commits on `main` on the first day, most of them saying nothing.
- An empty commit body: it was expected to be filled in.

**Look again when** pull requests are stacked as a habit
([#187](https://github.com/tunnel49/loom/issues/187)), since squashing makes that harder.

**Evidence:** 2026-12-09, [the first day's history and the rules in full](evidence.md).
