# How Loom works

Loom turns GitHub issues into reviewed pull requests. The operator writes an issue and labels it;
Claude agents running in GitHub Actions implement it, fix CI, answer questions and land the
result once the operator has approved it. GitHub is the whole platform: events start the agents,
labels hold the state, the issue and pull request are the record (ADR 0001).

For setting up a repo and using Loom day to day, see [usage.md](usage.md). For each agent's
trigger, permissions and limits, see [agents.md](agents.md). For the factory on Temporal that is being
built to replace this flow, see [factory-loop.md](factory-loop.md).

## Design in brief

- **One control repo, many product repos.** The agents are reusable workflows in
  `tunnel49/loom`. A product repo (made from the `tunnel49/loom-template` template) holds only thin
  caller workflows plus its own CI, **ci** (ADR 0004). Fixing an agent fixes every repo.
- **Events, not a running process.** Nothing stays alive between steps. Each agent is a short
  job started by a GitHub event: a label, a CI result, a review or a comment. Waiting for the
  operator costs nothing.
- **Labels are the state.** `loom:queued` → `loom:working` → closed, or `loom:stuck` when an
  agent gives up. Agents read the label to decide whether they may act.
- **Operators are the only source of authority.** An operator is anyone with the Admin or
  Maintain role on the repo (ADR 0007); in practice the owner. Every agent run traces back to
  an operator's label, comment or review, and the agent job's first step checks that role
  (a label alone isn't enough: Triage can add labels). Repos are public
  but collaborator-only (ADR 0002).
- **Two identities.** Claude's pushes and PRs use the Claude GitHub App token (claude[bot]), so
  they start ci. Bookkeeping (labels, attempt comments, merges) uses `GITHUB_TOKEN`
  (github-actions[bot]), whose events start no workflows. That split explains most of the known
  limits below.
- **One run log per ticket.** implement and fix add a line with their Actions run link to a
  single "Loom runs" comment on the issue (written by github-actions[bot], found again by a hidden
  marker), so the operator can open the live run from the issue without a comment per attempt.
- **Merging is deterministic.** merge runs no model. It merges only when the operator's latest
  review approves the exact head commit and ci passed on it (ADR 0005).

## Components

```mermaid
flowchart LR
    op(["Operator<br/>(Admin or Maintain role)"])

    subgraph product["product repo (from tunnel49/loom-template)"]
        callers["caller workflows<br/>implement, fix,<br/>chat, merge"]
        ci["ci<br/>(own CI)"]
        gh[("issues, PRs,<br/>loom:* labels")]
    end

    subgraph loom["tunnel49/loom"]
        agents["implement, fix, chat<br/>(Claude agents)"]
        merge["merge<br/>(no model)"]
        repo-setup["repo-setup<br/>(workflow + scripts/repo-setup.sh)"]
        planning["planning<br/>(workflow + scripts/planning.sh)"]
    end

    subgraph ext["services"]
        claude["Claude Code<br/>Max OAuth token"]
        app["Claude GitHub App<br/>claude[bot]"]
    end

    op -- "issues, labels,<br/>comments, reviews" --> gh
    op -. "once per org / repo" .-> repo-setup
    repo-setup -. "labels, settings,<br/>ruleset" .-> gh
    op -. "when planning config changes" .-> planning
    planning -. "issue types,<br/>Weave Project items" .-> gh
    callers -- "uses: @main" --> agents
    callers -- "uses: @main" --> merge
    agents -- "claude-code-action" --> claude
    agents -- "OIDC → App token" --> app
    app -- "push, open PR" --> gh
    merge -- "GITHUB_TOKEN:<br/>merge, labels" --> gh
    gh -- "pull_request" --> ci
```

Events (labels, CI results, reviews, comments) start the callers in the product repo, which run
the workflow from Loom. The next two diagrams show which event starts which agent.

| Component | Kind | Runs Claude | Started by |
|---|---|---|---|
| implement | reusable workflow | yes | `issues: labeled` with `loom:queued` |
| fix | reusable workflow | yes | `workflow_run`: ci failed on an `implement/*` PR |
| chat | reusable workflow | yes | `@claude` in an issue comment, PR comment or review |
| merge | reusable workflow | no | operator approval, ci passing, or a manual merge |
| ci | product repo's own CI | no | `pull_request`, `push` to the default branch |
| repo-setup | `workflow_dispatch` workflow running `scripts/repo-setup.sh` | no | the operator, once per org and per repo ([setup.md](setup.md)) |
| planning | `workflow_dispatch` workflow running `scripts/planning.sh` | no | the operator, after changing `config/planning.json` (ADR 0008) |
| pr-title | check, reusable by product repos | no | every PR: title, description headings and footers, and linked issue (ADR 0011) |
| app-setup | `workflow_dispatch` workflow running `scripts/app-setup.sh` | no | the operator, after creating an App on the bootstrap page (ADR 0009) |
| intake | workflow in loom running `scripts/intake.sh` for issues and `cmd/intake` for pull requests | no | an issue opened or reopened in loom, and a sweep of every Loom repo, set to every 15 minutes but started by GitHub a few times a day: adds open issues to the Weave Project, and gives those there without a Status Backlog (ADR 0013). The sweep, and every finished `pr-title` check in loom, also puts the open pull requests of all those repos there, with the Status In progress for a draft and In review for a ready one, and the PR kind (Decision, Design, Code or Other) from the files each changes, by the list `pr_kinds` in `config/planning.json`; Tackler makes the field, and nothing reads the kind to decide what may merge. In the same runs it moves open issues on the Project: In progress while an open pull request closes the issue (GitHub's answer), Backlog when it is In progress or In review and none does; an issue is never In review, and closed or archived ones are left alone. Its App therefore has Issues: write |
| audit-dispatch | workflow in loom running `scripts/audit-dispatch.sh` | no | set to every 5 minutes, started by GitHub a few times a day: starts Temple's audit for each open PR to main in a Loom repo that has no `audit` check yet (Proposal #110) |
| audit | reusable workflow, run in `tunnel49/temple` | no | started by audit-dispatch: posts the `audit` check on the PR's head commit as `tunnel49-temple-audit`; required by the `loom-main` ruleset. v0 is a stub with no rules (Proposal #110) |
| app-drift | step of ops.yaml running `scripts/app-drift.sh --self` | no | every privileged run: warns when the flow's App or its installation differs from `apps/<flow>.json` (ADR 0009; the weekly sweep was retired, #102) |

repo-setup and planning are privileged flows: each run shows a Plan of what it will change
(read-only App `tunnel49-loom-readonly`), then waits for the operator's approval before Apply
(`ops.yaml`, ADR 0006 and 0012).

## The main flow

From issue to merged pull request, including one CI failure that the fix agent fixes.

```mermaid
sequenceDiagram
    autonumber
    actor Op as Operator
    participant GH as GitHub (issue / PR)
    participant I as implement
    participant C as ci
    participant F as fix
    participant M as merge

    Op->>GH: write issue, add loom:queued
    GH->>I: issues labeled
    I->>GH: loom:queued → loom:working, run link in "Loom runs" comment
    I->>GH: push implement/N-slug, open PR "Closes N" (as claude[bot])
    GH->>C: pull_request
    C-->>GH: failure
    GH->>F: workflow_run (ci failed)
    F->>GH: attempt comment, run link in "Loom runs", read failed logs
    F->>GH: push fix (as claude[bot])
    GH->>C: pull_request (synchronize)
    C-->>GH: success
    GH->>M: workflow_run (ci passed)
    M-->>M: no approval yet, skip
    Op->>GH: approve PR
    GH->>M: pull_request_review (approved)
    M->>M: approval on head commit? ci green on it?
    M->>GH: squash-merge PR (message = PR description), close issue, clear loom:* labels, delete branch
```

merge checks on both events because either can come last: the operator may approve before or
after ci finishes. Any push after approval (fix, chat, the operator) moves the head commit,
so merge waits for a new approval.

## Ticket states

The `loom:*` labels on the issue. Only the operator can move a ticket out of `loom:stuck`.

```mermaid
stateDiagram-v2
    state "loom:queued" as queued
    state "loom:working" as working
    state "loom:stuck" as stuck
    state "closed, no loom label" as done

    [*] --> queued: operator adds label
    queued --> working: implement starts
    working --> working: ci fails, fix pushes a fix
    working --> stuck: implement opened no PR
    working --> stuck: fix pushed nothing or used all attempts
    working --> done: the merge agent merges (or operator merges by hand)
    stuck --> queued: operator removes stuck, re-adds queued
    stuck --> done: operator fixes, approves, the merge agent merges
    done --> [*]
```

While an issue is `loom:working`, fix may act on its PR. Removing the label turns fix off
for that ticket; merge does not look at labels at all, only at approval and ci.

## Fixing CI: fix's loop

```mermaid
flowchart TD
    start([ci run completed]) --> c1{"failed on an<br/>implement/* PR<br/>in this repo?"}
    c1 -- no --> skip([skip])
    c1 -- yes --> c2{"issue is<br/>loom:working?"}
    c2 -- no --> skip
    c2 -- yes --> c3{"failed commit<br/>is branch tip?"}
    c3 -- no --> skip
    c3 -- yes --> c4{"attempts<br/>left?"}
    c4 -- no --> stuck(["loom:stuck<br/>comment on PR and issue"])
    c4 -- yes --> run["post attempt comment<br/>fetch failed logs<br/>run Claude"]
    run --> c5{"pushed a<br/>commit?"}
    c5 -- no --> stuck
    c5 -- yes --> ci([ci runs again on the push])
```

"In this repo" also means the ci run came from a `pull_request` (not a fork) started by the
operator or claude[bot]. Attempts (default 3) are counted from comments carrying a hidden marker, written by github-actions[bot] so
nobody else can forge or reset them from a comment.

## Chat: answering `@claude`

```mermaid
sequenceDiagram
    actor Op as Operator
    participant GH as GitHub
    participant H as chat
    participant C as ci
    participant M as merge

    Op->>GH: "@claude ..." on an issue, PR, inline comment or review
    GH->>H: issue_comment / review event
    H->>H: phrase present? not a fork? not a bot? then first step: actor is Admin/Maintain?
    H->>GH: tracking comment (as claude[bot])
    alt on a pull request
        H->>GH: answer, and commit to the PR branch if asked
        GH->>C: pull_request (synchronize)
        Note over M: head moved, merge needs a new approval
    else on an issue
        H->>GH: answer, and commit to chat/issue-N-... if asked
        H->>GH: "create PR" link (chat never opens PRs)
    end
```

## Trust model

Who can cause an agent run, and what each one checks. fix and merge's ci path run on
`workflow_run`, where the actor is claude[bot], so they cannot use the usual operator check and
are tied to the operator another way.

```mermaid
flowchart LR
    op(["Operator<br/>(Admin or Maintain role)"])
    bot(["claude[bot]"])

    op -- "adds loom:queued<br/>(actor is Admin/Maintain)" --> implement
    op -- "@claude comment<br/>(actor is Admin/Maintain)" --> chat
    op -- "approves<br/>(reviewer is Admin/Maintain)" --> merge
    op -- "merges by hand<br/>(actor is Admin/Maintain)" --> tidy["merge: tidy"]

    implement -- "push" --> bot
    fix -- "push" --> bot
    chat -- "push" --> bot
    bot -- "ci run" --> fix
    bot -- "ci run" --> merge

    fix -. "gate: loom:working last added by implement<br/>(after an operator's label) or an operator" .- op
    merge -. "gate: an operator's latest review<br/>approves the head commit" .- op
```

All agents also: refuse forks, never use `pull_request_target`, run one job per ticket
(`concurrency:`), and have `timeout-minutes` and `--max-turns`. claude-code-action's own
write-access check stays on; chat and implement list no `allowed_bots`, so claude[bot] can never
start them.

## Known limits

| Limit | Why | Workaround |
|---|---|---|
| merge's merge commit starts no `push` workflow (ci on main, deploys) | merges by github-actions[bot] start no workflows | merge with an App token if a product needs deploy-on-merge (ADR 0005) |
| `Closes #N` does not close the issue on merge's merge | same reason | merge closes the issue itself |
| chat can't run tests or package managers on implement PRs | claude-code-action treats bot-authored PRs as untrusted (`restrict_untrusted_prs`) | ci tests chat's push; loosening it is forbidden by CLAUDE.md |
| chat on an issue only pushes a `chat/*` branch | chat never opens PRs; merge only lands `implement/*` | open the PR from the link, review and merge by hand |
| fix gives up after 3 attempts per PR | attempt limit | fix by hand or with `@claude`, then approve (see usage.md) |
| A broken change on Loom `main` breaks every repo | callers use `@main` | test on `tunnel49/loom-e2e` first |
| Factory runs share the operator's Max limits | one OAuth token (ADR 0003) | pause the factory during heavy interactive use |
| Everything is public, including Actions logs | free minutes need public repos (ADR 0002) | no secrets or private data in factory repos |
