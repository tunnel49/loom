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
- **The description is the commit's body and footers** ([Conventional Commits
  1.0](https://www.conventionalcommits.org/en/v1.0.0/)), written under these headings, in this
  order, each on its own line:
  - `## What`: what changed, as the reviewer will see it in the diff.
  - `## Why`: the problem or need behind it; name the issue it comes from.
  - `## How`: how it works, where that isn't obvious from the diff.
  - `## Testing`: how it was verified, and what couldn't be verified before merge.
  - `## Risks / follow-ups` (optional, last): what could go wrong, and work left for later.

  Then one blank line and a last paragraph of footers only, one per line: `Closes #12`
  (`owner/repo#12` for another repo), `Refs #7`, `BREAKING CHANGE: …` (required when the title
  has `!`). Keep it current while the PR is open; conversation with the reviewer or the agents
  goes in comments. Anything else, such as attribution or a "generated with" line, goes above
  `## What` or at the end of the last section, never below the footers. A signature after a last `---`
  line (Claude Code adds one to what it posts) is not part of the message: the check ignores it
  and the merge agent drops it, so don't use `---` lines in the description otherwise.
  `.github/pull_request_template.md` starts a new PR with this layout. Example:

  ```
  ## What
  The merge box fills in the commit message from the PR description.

  ## Why
  A merge in the GitHub UI left the commit body blank (#75).

  ## How
  repo-setup sets the squash default to "Pull request title and description".

  ## Testing
  Merged a PR on loom-e2e from the GitHub UI; the commit body matched the description.

  Closes #75
  ```
- **Retitle when the change moves.** If the scope changes while the PR is open, update the title
  to match before it merges.

The `pr-title` check enforces the title, the headings, the footers and the linked issue on every PR, and the `loom-main`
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
- **The commit message is set automatically**, as a Conventional Commit: the PR title (plus
  ` (#PR)`) is the header, the description the body and footers. The repo's default is "Pull
  request title and description", for squash and merge commits alike, so a merge in the GitHub
  UI is filled in with nothing to type; GitHub adds its own `Co-authored-by:` trailers below.
  The merge agent sends the same text through the merge API and adds a `Closes #N` footer for
  each linked issue the description doesn't name, such as one linked under Development.
- Only `main` is limited to squash, by its ruleset. Branches inside a flow may be merged any
  way; their merge commits get the same title-and-description default. `repo-setup` sets all of this on every
  repo.
- Nothing merges without the operator's approval (ADR 0005).
