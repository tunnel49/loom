# Change conventions

One set of rules for every change to a Loom repo, whoever makes it: an operator, a Claude
session working on Loom, or one of Loom's agents (implement, fix, chat). This file is the single
source. `CLAUDE.md` points here, and the agents get this file through
`tunnel49/loom/.github/actions/conventions`, so a change here reaches all of them.

## Pull requests

- **One PR per change.** Follow-up fixes to a change go onto its open PR, not a new PR stacked
  on top. Open a new PR only for a separate change.
- **The title says the outcome in plain words**, as it should read in `main`'s history a year
  from now. Lead with the part of Loom it touches when that helps, in plain words
  ("App setup: derive the App from the manifest code"). No step names, ticket jargon, file
  paths or internal code names. Sentence case, no trailing period.
- **The body says what changed, why, and how it was tested.** An implement PR keeps its
  `Closes #<issue>` line.
- **Retitle when the change moves.** If the scope changes while the PR is open, update the title
  to match before it merges.

## Branches

- Branch names don't matter for history: PRs are squash-merged with the PR title as the commit
  title, and the branch is deleted on merge. Agents use their role prefix
  (`implement/<issue>-<slug>`, `chat/…`); other names are fine.
- Never push to `main`; never force-push or rebase a branch someone else is working on.

## Merging

- **Squash merge only.** `main` reads as one commit per PR, titled with the PR title.
  `repo-setup` sets this on every repo (squash only, PR title and body, delete branch on merge).
- Nothing merges without the operator's approval (ADR 0005).
