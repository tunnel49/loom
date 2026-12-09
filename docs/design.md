# How Loom works

Loom turns GitHub issues into reviewed pull requests. The operator writes an issue and labels it;
Claude agents running in GitHub Actions implement it, fix CI, answer questions and land the
result once the operator has approved it. GitHub is the whole platform: events start the agents,
labels hold the state, the issue and pull request are the record (ADR 0001).

For setting up a repo and using Loom day to day, see [usage.md](usage.md). For each agent's
trigger, permissions and limits, see [agents.md](agents.md).

## Design in brief

- **One control repo, many product repos.** The agents are reusable workflows in
  `tunnel49/loom`. A product repo (made from the `tunnel49/draft` template) holds only thin
  caller workflows plus its own CI, **reed** (ADR 0004). Fixing an agent fixes every repo.
- **Events, not a running process.** Nothing stays alive between steps. Each agent is a short
  job started by a GitHub event: a label, a CI result, a review or a comment. Waiting for the
  operator costs nothing.
- **Labels are the state.** `weft:queued` → `weft:weaving` → closed, or `weft:snagged` when an
  agent gives up. Agents read the label to decide whether they may act.
- **Operators are the only source of authority.** An operator is anyone with the Admin or
  Maintain role on the repo (ADR 0007); in practice the owner. Every agent run traces back to
  an operator's label, comment or review, and the agent job's first step checks that role
  (a label alone isn't enough: Triage can add labels). Repos are public
  but collaborator-only (ADR 0002).
- **Two identities.** Claude's pushes and PRs use the Claude GitHub App token (claude[bot]), so
  they start reed. Bookkeeping (labels, attempt comments, merges) uses `GITHUB_TOKEN`
  (github-actions[bot]), whose events start no workflows. That split explains most of the known
  limits below.
- **One run log per ticket.** shuttle and darner add a line with their Actions run link to a
  single "Loom runs" comment on the issue (written by github-actions[bot], found again by a hidden
  marker), so the operator can open the live run from the issue without a comment per attempt.
- **Merging is deterministic.** batten runs no model. It merges only when the operator's latest
  review approves the exact head commit and reed passed on it (ADR 0005).

## Components

```mermaid
flowchart LR
    op(["Operator<br/>(Admin or Maintain role)"])

    subgraph product["product repo (from tunnel49/draft)"]
        callers["caller workflows<br/>shuttle, darner,<br/>needle, batten"]
        reed["reed<br/>(own CI)"]
        gh[("issues, PRs,<br/>weft labels")]
    end

    subgraph loom["tunnel49/loom"]
        agents["shuttle, darner, needle<br/>(Claude agents)"]
        batten["batten<br/>(no model)"]
        warp["warp<br/>(workflow + scripts/warp.sh)"]
        planning["planning<br/>(workflow + scripts/planning.sh)"]
    end

    subgraph ext["services"]
        claude["Claude Code<br/>Max OAuth token"]
        app["Claude GitHub App<br/>claude[bot]"]
    end

    op -- "issues, labels,<br/>comments, reviews" --> gh
    op -. "once per org / repo" .-> warp
    warp -. "labels, settings,<br/>ruleset" .-> gh
    op -. "when planning config changes" .-> planning
    planning -. "issue types,<br/>Loom Project" .-> gh
    callers -- "uses: @main" --> agents
    callers -- "uses: @main" --> batten
    agents -- "claude-code-action" --> claude
    agents -- "OIDC → App token" --> app
    app -- "push, open PR" --> gh
    batten -- "GITHUB_TOKEN:<br/>merge, labels" --> gh
    gh -- "pull_request" --> reed
```

Events (labels, CI results, reviews, comments) start the callers in the product repo, which run
the workflow from Loom. The next two diagrams show which event starts which agent.

| Component | Kind | Runs Claude | Started by |
|---|---|---|---|
| shuttle | reusable workflow | yes | `issues: labeled` with `weft:queued` |
| darner | reusable workflow | yes | `workflow_run`: reed failed on a `shuttle/*` PR |
| needle | reusable workflow | yes | `@claude` in an issue comment, PR comment or review |
| batten | reusable workflow | no | operator approval, reed passing, or a manual merge |
| reed | product repo's own CI | no | `pull_request`, `push` to the default branch |
| warp | `workflow_dispatch` workflow running `scripts/warp.sh` | no | the operator, once per org and per repo ([setup.md](setup.md)) |
| planning | `workflow_dispatch` workflow running `scripts/planning.sh` | no | the operator, after changing `config/planning.json` (ADR 0008) |

## The main flow

From issue to merged pull request, including one CI failure that darner fixes.

```mermaid
sequenceDiagram
    autonumber
    actor Op as Operator
    participant GH as GitHub (issue / PR)
    participant S as shuttle
    participant R as reed
    participant D as darner
    participant B as batten

    Op->>GH: write issue, add weft:queued
    GH->>S: issues labeled
    S->>GH: weft:queued → weft:weaving, run link in "Loom runs" comment
    S->>GH: push shuttle/N-slug, open PR "Closes N" (as claude[bot])
    GH->>R: pull_request
    R-->>GH: failure
    GH->>D: workflow_run (reed failed)
    D->>GH: attempt comment, run link in "Loom runs", read failed logs
    D->>GH: push fix (as claude[bot])
    GH->>R: pull_request (synchronize)
    R-->>GH: success
    GH->>B: workflow_run (reed passed)
    B-->>B: no approval yet, skip
    Op->>GH: approve PR
    GH->>B: pull_request_review (approved)
    B->>B: approval on head commit? reed green on it?
    B->>GH: merge PR, close issue, clear weft labels, delete branch
```

batten checks on both events because either can come last: the operator may approve before or
after reed finishes. Any push after approval (darner, needle, the operator) moves the head commit,
so batten waits for a new approval.

## Ticket states

The `weft:*` labels on the issue. Only the operator can move a ticket out of `weft:snagged`.

```mermaid
stateDiagram-v2
    state "weft:queued" as queued
    state "weft:weaving" as weaving
    state "weft:snagged" as snagged
    state "closed, no weft label" as done

    [*] --> queued: operator adds label
    queued --> weaving: shuttle starts
    weaving --> weaving: reed fails, darner pushes a fix
    weaving --> snagged: shuttle opened no PR
    weaving --> snagged: darner pushed nothing or used all attempts
    weaving --> done: batten merges (or operator merges by hand)
    snagged --> queued: operator removes snagged, re-adds queued
    snagged --> done: operator fixes, approves, batten merges
    done --> [*]
```

While an issue is `weft:weaving`, darner may act on its PR. Removing the label turns darner off
for that ticket; batten does not look at labels at all, only at approval and reed.

## Fixing CI: darner's loop

```mermaid
flowchart TD
    start([reed run completed]) --> c1{"failed on a<br/>shuttle/* PR<br/>in this repo?"}
    c1 -- no --> skip([skip])
    c1 -- yes --> c2{"issue is<br/>weft:weaving?"}
    c2 -- no --> skip
    c2 -- yes --> c3{"failed commit<br/>is branch tip?"}
    c3 -- no --> skip
    c3 -- yes --> c4{"attempts<br/>left?"}
    c4 -- no --> snag(["weft:snagged<br/>comment on PR and issue"])
    c4 -- yes --> run["post attempt comment<br/>fetch failed logs<br/>run Claude"]
    run --> c5{"pushed a<br/>commit?"}
    c5 -- no --> snag
    c5 -- yes --> reed([reed runs again on the push])
```

"In this repo" also means the reed run came from a `pull_request` (not a fork) started by the
operator or claude[bot]. Attempts (default 3) are counted from comments carrying a hidden marker, written by github-actions[bot] so
nobody else can forge or reset them from a comment.

## Chat: needle

```mermaid
sequenceDiagram
    actor Op as Operator
    participant GH as GitHub
    participant N as needle
    participant R as reed
    participant B as batten

    Op->>GH: "@claude ..." on an issue, PR, inline comment or review
    GH->>N: issue_comment / review event
    N->>N: phrase present? not a fork? not a bot? then first step: actor is Admin/Maintain?
    N->>GH: tracking comment (as claude[bot])
    alt on a pull request
        N->>GH: answer, and commit to the PR branch if asked
        GH->>R: pull_request (synchronize)
        Note over B: head moved, batten needs a new approval
    else on an issue
        N->>GH: answer, and commit to needle/issue-N-... if asked
        N->>GH: "create PR" link (needle never opens PRs)
    end
```

## Trust model

Who can cause an agent run, and what each one checks. darner and batten's reed path run on
`workflow_run`, where the actor is claude[bot], so they cannot use the usual operator check and
are tied to the operator another way.

```mermaid
flowchart LR
    op(["Operator<br/>(Admin or Maintain role)"])
    bot(["claude[bot]"])

    op -- "adds weft:queued<br/>(actor is Admin/Maintain)" --> shuttle
    op -- "@claude comment<br/>(actor is Admin/Maintain)" --> needle
    op -- "approves<br/>(reviewer is Admin/Maintain)" --> batten
    op -- "merges by hand<br/>(actor is Admin/Maintain)" --> tidy["batten: tidy"]

    shuttle -- "push" --> bot
    darner -- "push" --> bot
    needle -- "push" --> bot
    bot -- "reed run" --> darner
    bot -- "reed run" --> batten

    darner -. "gate: weft:weaving last added by shuttle<br/>(after an operator's label) or an operator" .- op
    batten -. "gate: an operator's latest review<br/>approves the head commit" .- op
```

All agents also: refuse forks, never use `pull_request_target`, run one job per ticket
(`concurrency:`), and have `timeout-minutes` and `--max-turns`. claude-code-action's own
write-access check stays on; needle and shuttle list no `allowed_bots`, so claude[bot] can never
start them.

## Known limits

| Limit | Why | Workaround |
|---|---|---|
| batten's merge commit starts no `push` workflow (reed on main, deploys) | merges by github-actions[bot] start no workflows | merge with an App token if a product needs deploy-on-merge (ADR 0005) |
| `Closes #N` does not close the issue on batten's merge | same reason | batten closes the issue itself |
| needle can't run tests or package managers on shuttle PRs | claude-code-action treats bot-authored PRs as untrusted (`restrict_untrusted_prs`) | reed tests needle's push; loosening it is forbidden by CLAUDE.md |
| needle on an issue only pushes a `needle/*` branch | needle never opens PRs; batten only lands `shuttle/*` | open the PR from the link, review and merge by hand |
| darner gives up after 3 attempts per PR | attempt limit | fix by hand or with `@claude`, then approve (see usage.md) |
| A broken change on Loom `main` breaks every repo | callers use `@main` | test on `tunnel49/loom-e2e` first; pin to `@v1` later (roadmap) |
| Factory runs share the operator's Max limits | one OAuth token (ADR 0003) | pause the factory during heavy interactive use |
| Everything is public, including Actions logs | free minutes need public repos (ADR 0002) | no secrets or private data in factory repos |
