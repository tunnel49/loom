# Using Loom

How to set a repo up for Loom and how to work with the agents day to day. For how it works
inside, see [design.md](design.md); for each agent's details, [agents.md](agents.md).

## Set up a product repo

Once per org: the manual steps in [setup.md](setup.md) (org secret `CLAUDE_CODE_OAUTH_TOKEN`,
org variable `LOOM_OPERATOR`, the Claude GitHub App, Actions settings, the `tunnel49-loom-warp` App).

Once per repo, from a phone or a browser:

```mermaid
flowchart LR
    a["Actions → warp → Run workflow<br/>task: Create a new repo from draft"] --> b["Repo created from tunnel49/draft<br/>settings, weft labels, ruleset"]
    b --> c["Edit CLAUDE.md for the product"]
    c --> d["Smoke test: a tiny issue<br/>labelled weft:queued"]
```

1. In `tunnel49/loom`, run Actions → warp → Run workflow with task "Create a new repo from draft" and the repo name,
   then Approve the run.
   It creates the public repo from `tunnel49/draft` (callers + `reed`) and applies PRs from
   collaborators only, the `weft:*` labels and the `loom-main` ruleset (PR required, one
   approval, `reed` must pass). For an existing repo use the task "Set up an existing repo" and add the workflows
   below to its default branch.
2. Details, and what can't be automated: [setup.md](setup.md).
3. `workflow_run` triggers only fire from files on the default branch, so darner and batten do
   nothing until the callers are there.

### reed (the repo's own CI)

Any build and test steps, with two fixed names: the **workflow** is named `reed` (darner and
batten listen for it) and the **job** is named `reed` (batten and the ruleset look for that check).

```yaml
name: reed
on:
  pull_request:
  push:
    branches: [main]
permissions:
  contents: read
jobs:
  reed:
    runs-on: ubuntu-latest
    timeout-minutes: 10
    steps:
      - uses: actions/checkout@v6
      - run: make test   # the product's own build and tests
```

### Caller workflows

One file each in `.github/workflows/`. A called workflow can only keep or reduce the caller's
permissions, so these lists are the minimum.

```yaml
# shuttle.yml
name: shuttle
on:
  issues:
    types: [labeled]
permissions:
  contents: write
  issues: write
  pull-requests: write
  id-token: write       # OIDC → Claude GitHub App token
jobs:
  shuttle:
    uses: tunnel49/loom/.github/workflows/shuttle.yml@main
    secrets: inherit
```

```yaml
# darner.yml
name: darner
on:
  workflow_run:
    workflows: [reed]
    types: [completed]
permissions:
  contents: write
  issues: write
  pull-requests: write
  actions: read         # read reed's failed logs
  id-token: write
jobs:
  darner:
    uses: tunnel49/loom/.github/workflows/darner.yml@main
    secrets: inherit
```

```yaml
# needle.yml
name: needle
on:
  issue_comment:
    types: [created]
  pull_request_review_comment:
    types: [created]
  pull_request_review:
    types: [submitted]
permissions:
  contents: write
  issues: write
  pull-requests: write
  actions: read         # lets Claude read CI runs on a PR
  id-token: write
jobs:
  needle:
    uses: tunnel49/loom/.github/workflows/needle.yml@main
    secrets: inherit
```

```yaml
# batten.yml (runs no model, so no secrets)
name: batten
on:
  pull_request_review:
    types: [submitted]
  workflow_run:
    workflows: [reed]
    types: [completed]
  pull_request:
    types: [closed]
permissions:
  contents: write       # merge
  pull-requests: write
  issues: write         # weft labels
  checks: read          # reed's result on the head commit
jobs:
  batten:
    uses: tunnel49/loom/.github/workflows/batten.yml@main
```

Optional inputs: darner `max_attempts` (default 3); batten `merge_method` (default `squash`) and
`reed_check` (default `reed`).

## Day to day

| You want to | Do this |
|---|---|
| Get something built | Write an issue with clear acceptance criteria, add `weft:queued` |
| Ask about or change a PR | Comment `@claude ...` on it (or in an inline comment or review body) |
| Explore an idea before queueing it | Comment `@claude ...` on the issue; needle answers and may push a `needle/issue-N-*` branch |
| Ship a shuttle PR | Approve it. batten merges once reed is green on that commit |
| Stop work on a ticket | Remove `weft:weaving` (darner stops); cancel a running shuttle in Actions |
| Merge by hand | Merge as usual; batten's `tidy` job still clears the labels |

Things to know:

- **Approve last.** Any push after your approval (darner, needle, you) needs a new approval.
- **Watch for questions.** If an issue is too vague, shuttle posts questions as an issue comment
  and stops; the issue then goes `weft:snagged`.
- **One agent per ticket.** Runs queue per issue or PR. A third `@claude` while one runs and one
  waits cancels the waiting one.
- **Merges don't start `push` workflows.** reed on `main` and any deploy won't run for batten's
  merge (ADR 0005).

## When a ticket is snagged

`weft:snagged` means an agent gave up and the ticket waits for you. The comment on the issue
says which agent and links the run.

```mermaid
flowchart TD
    s(["weft:snagged"]) --> who{"Which agent?"}
    who -- "shuttle: no PR opened" --> s1["Read its questions or run log<br/>Clarify the issue"]
    s1 --> s2["Delete any leftover shuttle/N-* branch<br/>Remove weft:snagged"]
    s2 --> s3["Add weft:queued again"]
    who -- "darner: PR still red" --> d1{"How to fix?"}
    d1 -- "with Claude" --> d2["@claude on the PR<br/>(it can edit but not run tests;<br/>reed checks the push)"]
    d1 -- "yourself" --> d3["Push a fix to the branch"]
    d2 & d3 --> d4["reed green → approve<br/>batten merges and clears all weft labels"]
    who -- "give up" --> g["Close the PR and the issue,<br/>remove weft labels"]
```

Re-adding `weft:weaving` alone does not give darner more tries: its attempt comments on the PR
still count. To restart darner anyway, delete those "darner attempt" comments, swap
`weft:snagged` for `weft:weaving`, and re-run the failed reed run.

## Checking on things

- Each ticket has one **"Loom runs"** comment on the issue, posted when shuttle starts weaving.
  shuttle and darner add a line to it per run, with a link to the Actions run and then the
  outcome (PR opened, fix pushed, snagged). Tap the link to watch a run live. GitHub sends a
  notification when the comment is created, not when a line is added.
- Each run writes a short summary on its Actions run page (why it skipped, what it pushed, or
  Claude's final error such as an expired token).
- Claude's full transcript is not printed, because Actions logs are public.
- An auth error (401) means the OAuth token expired: regenerate it with `claude setup-token` and
  update the org secret (ADR 0003).
