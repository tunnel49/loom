# Change conventions

One set of rules for every Change to a Loom repo, whoever makes it: an operator, a Claude
session working on Loom, or one of Loom's agents (implement, fix, chat). This file is the single
source (ADR 0011). `CLAUDE.md` points here, and the agents get this file through
`tunnel49/loom/.github/actions/conventions`, so a change here reaches all of them.

## Issues

Work starts from an issue, and every issue has a type: the org's issue types, declared in
`config/planning.json`. Labels are only for state that automation reads or writes, plus `outdated` for an issue that
no longer matches what was decided and is kept as history, and `idea`, which a Capture issue
whose kind is Idea also carries, because REST search can't filter on issue fields; what sets
issues of one type apart is an issue field, such as Capture kind. The Signal and Idea types
were folded into Capture ([#252](https://github.com/tunnel49/loom/issues/252)).

**An issue lives in the repo its pull request will land in.** One that concerns several repos, or
none yet, lives in [weave](https://github.com/tunnel49/weave/issues): Themes, Ideas,
investigations and rules that every repo follows
([#111](https://github.com/tunnel49/loom/issues/111)).

| Type | What it is |
|---|---|
| Theme | A grouping of issues by reference: a current focus or a long-lived area |
| Capture | Captured, not yet work; its **Capture kind** field says which: a Signal (something observed, owed triage) or an Idea (something wanted, owed nothing). Stays in Backlog until refined |
| Proposal | A design discussion (RFC). Once accepted, it has Stories as sub-issues, and it produces an ADR |
| Story | A need plus acceptance criteria: a unit of **value**; may span repos |
| Bug | Something is wrong; same role as a story |
| Task | A unit of **work**: exactly one change, done in one PR |

- **Work does not begin without a Task.** A Story or Bug says what is needed and why; each
  piece of work toward it is a Task. **A Task is exactly one Change**: one PR does it and
  closes it, and work that needs several Changes is several Tasks. Where the repo uses
  OpenSpec, the Change is one OpenSpec Change. The PR to `main` is the unit that ships, so an
  OpenSpec Change is shipped, and archived, by its one PR. A Change that the factory builds is on `main`
  before its Task's PR, in a `docs` PR, and the Task's PR archives it itself. When the PR says under "Not archived"
  that it didn't (a task isn't ticked, or OpenSpec refused), a person archives the Change in a `docs` PR after the
  merge ([factory-loop.md](factory-loop.md#what-the-agent-is-told)).
- **Keep changes small** ([OpenSpec: right-size the
  change](https://openspec.dev/docs/writing-specs)). A change has one intent you can say in a
  sentence; needing "and also" to describe it means split it. It is too big when its scope
  reads like a list of features, its review would take an afternoon, or part of its tasks
  could ship on their own. A bigger need is several small changes, each its own Task.
- **A Story describes the value, its Task the work.** A Story often has a single Task, and even then the two
  differ in text and scope: the Story says who needs what and how we know it is met, the Task what changes.
  A Story opens with "As a … I want … in order to …": who gets the value (a person or an AI agent), what they want,
  and the value itself. Keep it minimal: a Story that needs much explaining is too big or not clear yet.
- **The Task holds the work's record**: its PR and its issue artifacts (research, plans,
  findings).
- **A Task is only ever a sub-issue** of the Story or Bug it serves, in any repo, so the parent's
  progress shows the work. A Proposal generally has Stories, not Tasks: a Story is the smallest
  unit of value, so it comes before the work. Exception: routine maintenance with nothing above
  it, such as a Renovate or Dependabot update, may be a Task on its own. A `chore` PR still needs
  no issue at all.

How the types relate. Between issues, a solid arrow is a sub-issue (parent to child) and a
dashed arrow is a reference or a refinement, not a sub-issue.

```mermaid
flowchart TB
  subgraph captured["Capture: not yet work"]
    Signal["kind Signal<br/>owed triage"]
    Idea["kind Idea<br/>owed nothing"]
  end

  subgraph planned["Planned issues"]
    Proposal
    Story
    Bug
    Task["Task<br/>a unit of work"]
  end

  Maint["Task on its own<br/>routine maintenance only"]
  PR["Pull requests"]
  Art["Issue artifacts<br/>research, plans, findings"]
  ADR

  Signal -. refined into .-> Proposal
  Signal -.-> Story
  Signal -.-> Bug
  Idea -. becomes .-> Proposal
  Idea -.-> Story
  Proposal -- accepted --> Story
  Proposal -.-> ADR
  Story --> Task
  Bug --> Task
  Task == "one Change,<br/>one PR" ==> PR
  Task ==> Art
  Maint ==> PR
```

**Themes are not a level in this picture.** A Task has one Story or Bug above it, as a sub-issue. A Theme
links Stories and Bugs by reference, many to many: it holds several of them, and each can be in several
Themes or in none. It doesn't list their Tasks.

A Capture issue is not yet work: it waits in Backlog and turns into planned issues. Of kind Signal
(something observed), it is owed triage: refine it or close it. Of kind Idea (something wanted), it is
owed nothing and may wait. Every piece of work hangs under a Task (bold arrows): the Task holds
its one PR and its issue artifacts, and that PR closes it. A PR closes only its Task: the
issue above it is closed by hand, by an operator or by a Claude session working on Loom, once its
outcome holds in use, with a comment saying how that was seen.

## Pull requests

- **One PR per Change.** Follow-up fixes to a Change go onto its open PR, not a new PR stacked
  on top. Open a new PR only for a separate Change.
- **The title is a Conventional Commit header:** `type(scope): outcome`.
  - `type`: `feat`, `fix`, `docs`, `chore`, `refactor`, `test`, `ci`, `build`, `perf` or
    `revert`; add `!` after the type or scope for a breaking change.
  - `scope`: optional, lower-case kebab. In loom, the part that changes, named as its workflow or
    script is (`implement`, `repo-setup`, …); in a product repo, the area of the product.
  - `outcome`: what is true after the merge, in plain words. No step names, ticket jargon or
    file paths. Lower-case start, no trailing period, whole title at most 60 characters.
  - No issue or PR numbers in the title. The squash merge adds ` (#PR)`. A push run on `main`
    is named after that commit title, and the Actions run list cuts names at about 70
    characters: 60 keeps the PR number in view.
  - Examples: `feat(app-setup): derive the App from the manifest code`,
    `fix(merge): close the issue after merging`, `docs: setup steps for a new repo`.
- **Link the issue.** Every PR except `chore` and `docs` is linked to the issue it closes,
  its one Task: write `Closes #12` in the description, or link it under Development. An issue it
  works on but doesn't finish is named with `Refs #12`.
- **A PR is a draft until its Change is done** and verified as far as it can be before the merge. One that
  has to wait, for another PR or an Apply, is ready too: an open review thread that says what it waits for
  holds the merge until it is resolved.
- **Whoever marks a PR ready also chooses when it merges:** with auto-merge on, a loom PR joins the merge
  queue as soon as it is approved.
- **No person is named** in PRs, issues or commits. Give the reason itself, not who asked for it.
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
- **Retitle when the Change moves.** If the scope changes while the PR is open, update the title
  to match before it merges.

The `pr-title` check enforces the title, the headings, the footers and the linked issue on every PR, and the `loom-main`
ruleset requires it. Linking an issue under Development fires no PR event, so re-run the check
after doing that. In a merge queue the check passes as it is, since it had to pass on the PR first.

## Terms

- **Write a term as [glossary.md](glossary.md) does.** Ours have a capital where the word also has an everyday meaning: a
  Change is ours, and a change is any change. This holds for instructions, specs, decision records, docs, issues and pull
  requests, in every repo. A new term gets its line there.
- **Write British English:** behaviour, organise, colour. Names in code, a tool's own terms and quotes stay as they are.

## Workflow runs

**A run's title says what the run is about**, never what kind of run it is: GitHub shows the
workflow's name beside it. Set `run-name` only where GitHub's own title doesn't say it.

| Run | Title | `run-name` |
|---|---|---|
| Of a pull request | the pull request's title | none |
| Of a push to `main` | the commit's title, with the PR number | none |
| Of a push to another branch, outside a pull request | the branch's name; the last commit is often a merge of `main` | `github.ref_name` |
| Started by hand | its subject, from the inputs: `implement loom-e2e#41` | from `inputs` |
| Scheduled, or by hand without a subject | the workflow's name | none |

A `run-name` that comes out empty gives GitHub's own title, so one expression can cover several of
these. It sees only `github`, `inputs` and `vars`: it can't look anything up. It is as public as the
run, so never put an input that holds a secret or a one-time code in it.

## File names

- **YAML files end in `.yaml`**, the extension [yaml.org](https://yaml.org/faq.html) and
  [RFC 9512](https://www.rfc-editor.org/rfc/rfc9512) recommend: workflows
  (`.github/workflows/<role>.yaml`), actions (`action.yaml`), configs and test fixtures.
  A reusable workflow is called by its file name, so a caller points at
  `tunnel49/loom/.github/workflows/<role>.yaml@main`.
- **Exceptions** are files whose tool documents only a `.yml` name. They may keep it:
  - `.github/FUNDING.yml` ([sponsor button](https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/customizing-your-repository/displaying-a-sponsor-button-in-your-repository))
  - `.github/ISSUE_TEMPLATE/*.yml`, i.e. `config.yml` and issue forms ([issue templates](https://docs.github.com/en/communities/using-templates-to-encourage-useful-issues-and-pull-requests/configuring-issue-templates-for-your-repository))
  - `.github/release.yml` ([generated release notes](https://docs.github.com/en/repositories/releasing-projects-on-github/automatically-generated-release-notes))
  - `.github/dependabot.yml` ([Dependabot options](https://docs.github.com/en/code-security/reference/supply-chain-security/dependabot-options-reference); `.yaml` is reported to work but isn't documented)
  - `.gitlab-ci.yml` (GitLab's default CI file name)
  - a root `action.yml` of an action published on the Marketplace: GitHub accepts
    `action.yaml` too, but renaming it hides the versions released under the old name
    ([metadata syntax](https://docs.github.com/en/actions/reference/workflows-and-actions/metadata-syntax)).
    Actions in subfolders, like Loom's, aren't listed on the Marketplace and use `action.yaml`.
- **ci enforces it.** `tunnel49/loom/.github/actions/yaml-ext` fails on any other `.yml` file;
  its pattern is the list above, so change both together.

## Workflow names

- A workflow's display `name:` is `Group · What it does`, in the groups Agent, Setup, Check and Site, with
  ` (reusable)` on one that only other repos call. The repo that calls it uses the same name without that.

## New dependencies

- A pin (an action, a module, an image, a tool) moves to a release that is at least 7 days old, unless
  the new release fixes a security hole ([tackler#10](https://github.com/tunnel49/tackler/issues/10)).

## Branches

- Branch names don't matter for history: PRs are squash-merged with the PR title as the commit
  title, and the branch is deleted on merge. Agents use their role prefix
  (`implement/<issue>-<slug>`, `chat/…`); other names are fine.
- Never push to `main`; never force-push or rebase a branch someone else is working on.
- After a squash merge, git doesn't see your local branch as merged. Delete it
  (`git branch -D`) and start the next Change from a fresh `origin/main`.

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
