# Using Loom

How to set a repo up for Loom and how to work with the agents day to day. For how it works
inside, see [design.md](design.md); for each agent's details, [agents.md](agents.md).

## Set up a product repo

Once per org (see [roadmap.md](roadmap.md), "Bootstrap"): the org secret
`CLAUDE_CODE_OAUTH_TOKEN`, the org variable `LOOM_OPERATOR`, and the Claude GitHub App
installed on the org.

Once per repo:

```mermaid
flowchart LR
    a["Create repo<br/>(from tunnel49/draft once it exists)"] --> b["scripts/warp.sh tunnel49/repo<br/>settings, weft labels, ruleset"]
    b --> c["Set Issues and PRs to<br/>Collaborators only (by hand for now)"]
    c --> d["Add reed + four caller workflows<br/>on the default branch"]
    d --> e["Smoke test: a tiny issue<br/>labelled weft:queued"]
```

1. Run `scripts/warp.sh tunnel49/<repo>` as an org admin. It creates the `weft:*` labels and a
   ruleset on the default branch (PR required, one approval, `reed` must pass).
2. Set Issues and Pull requests to **Collaborators only** in the repo settings (warp can't yet,
   see its TODO).
3. Add the workflows below to the default branch. `workflow_run` triggers only fire from files on
   the default branch, so darner and batten do nothing until they are merged there.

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

- Each run writes a short summary on its Actions run page (why it skipped, what it pushed, or
  Claude's final error such as an expired token).
- Claude's full transcript is not printed, because Actions logs are public.
- An auth error (401) means the OAuth token expired: regenerate it with `claude setup-token` and
  update the org secret (ADR 0003).
