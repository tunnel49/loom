# Change conventions

One set of rules for every change to a Loom repo, whoever makes it: an operator, a Claude
session working on Loom, or one of Loom's agents (implement, fix, chat). This file is the single
source (ADR 0011). `CLAUDE.md` points here, and the agents get this file through
`tunnel49/loom/.github/actions/conventions`, so a change here reaches all of them.

## Pull requests

- **One PR per change.** Follow-up fixes to a change go onto its open PR, not a new PR stacked
  on top. Open a new PR only for a separate change.
- **The title is a Conventional Commit header:** `type(scope): outcome`.
  - `type`: `feat`, `fix`, `docs`, `chore`, `refactor`, `test`, `ci`, `build`, `perf` or
    `revert`; add `!` after the type or scope for a breaking change.
  - `scope`: optional. In loom, Loom's role name (`implement`, `repo-setup`, `app-setup`, …,
    see CLAUDE.md); in a product repo, the area of the product. Lower-case kebab.
  - `outcome`: what is true after the merge, in plain words. No step names, ticket jargon or
    file paths. Lower-case start, no trailing period, whole title at most 72 characters.
  - No issue or PR numbers in the title. The squash merge adds ` (#PR)`.
  - Examples: `feat(app-setup): derive the App from the manifest code`,
    `fix(merge): close the issue after merging`, `docs: setup steps for a new repo`.
- **Issues go in trailers**, at the end of the description, one per line:
  `Closes #12` (the merge closes it) or `Refs #12` (related, stays open). As many as needed.
  Required for every type except `chore` and `docs`. No other spellings (`Fixes`, `closes`,
  `Closes #1, #2`).
- **Keep the description short:** what changed and why, how it was tested, then the trailers.
  It becomes the commit message on main.
- **Retitle when the change moves.** If the scope changes while the PR is open, update the title
  to match before it merges.

The `pr-title` check enforces the title and trailer rules on every PR, and the `loom-main`
ruleset requires it.

## Branches

- Branch names don't matter for history: PRs are squash-merged with the PR title as the commit
  title, and the branch is deleted on merge. Agents use their role prefix
  (`implement/<issue>-<slug>`, `chat/…`); other names are fine.
- Never push to `main`; never force-push or rebase a branch someone else is working on.
- After a squash merge, git doesn't see your local branch as merged. Delete it
  (`git branch -D`) and start the next change from a fresh `origin/main`.

## Merging

- **Squash merge only**, enforced by the `loom-main` ruleset (allowed merge method: squash;
  linear history). `main` reads as one commit per PR: the PR title plus ` (#PR)`, with the PR
  description as the message. `repo-setup` sets this on every repo, and turns merge commits
  and rebase merges off.
- Nothing merges without the operator's approval (ADR 0005).
