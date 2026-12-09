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
- **Link the issue.** Every PR except `chore` and `docs` is linked to the issue it closes:
  write `Closes #12` in the description, or link it under Development. As many as needed.
- **The description is free-form.** It is for the reviewer and for talking to the agents, and
  it does not become the commit message: say what changed, why and how it was tested.
- **Retitle when the change moves.** If the scope changes while the PR is open, update the title
  to match before it merges.

The `pr-title` check enforces the title and the linked issue on every PR, and the `loom-main`
ruleset requires it. Linking an issue under Development fires no PR event, so re-run the check
after doing that.

## Branches

- Branch names don't matter for history: PRs are squash-merged with the PR title as the commit
  title, and the branch is deleted on merge. Agents use their role prefix
  (`implement/<issue>-<slug>`, `chat/…`); other names are fine.
- Never push to `main`; never force-push or rebase a branch someone else is working on.
- After a squash merge, git doesn't see your local branch as merged. Delete it
  (`git branch -D`) and start the next change from a fresh `origin/main`.

## Merging

- **Squash merge only**, enforced by the `loom-main` ruleset (allowed merge method: squash;
  linear history). `main` reads as one commit per PR: the PR title plus ` (#PR)`.
- **The commit message is generated at merge time**, not taken from the description: one
  `Closes #N` line per linked issue (`owner/repo#N` for another repo). The merge agent writes
  it through the merge API. The repo's default squash message is "Pull request title" (blank
  body), for squash and merge commits alike, so a merge in the GitHub UI gets the title only, and its `(#PR)` still leads to the
  issues. Add the `Closes` lines in the merge box if you want them in the commit.
- Only `main` is limited to squash, by its ruleset. Branches inside a flow may be merged any
  way; their merge commits get the same PR-title default. `repo-setup` sets all of this on every
  repo.
- Nothing merges without the operator's approval (ADR 0005).
