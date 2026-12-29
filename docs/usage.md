# Using Loom

How to set a repo up for Loom and how to work with the agents day to day. For how it works
inside, see [design.md](design.md); for each agent's details, [agents.md](agents.md).

## Set up a product repo

Once per org: the manual steps in [setup.md](setup.md) (org secret `CLAUDE_CODE_OAUTH_TOKEN`,
the Claude GitHub App, Actions settings, the `tunnel49-loom-repo-setup` App).

Once per repo, from a phone or a browser:

```mermaid
flowchart LR
    a["Actions → Setup · Create a repo → Run workflow"] --> b["Repo created from tunnel49/loom-template<br/>settings, loom:* labels, ruleset"]
    b --> c["Edit CLAUDE.md for the product"]
    c --> d["Smoke test: a tiny issue<br/>labelled loom:queued"]
```

1. In `tunnel49/loom`, run Actions → "Setup · Create a repo" → Run workflow with the repo name,
   then Approve the run.
   It creates the public repo from `tunnel49/loom-template` (callers + `ci`) and applies PRs and issues from
   collaborators only, the `loom:*` labels, the `loom` topic (which puts the repo on the Loom
   Project) and the `loom-main` ruleset (PR required, squash only, one approval, `ci` and
   `pr-title` must pass). For an existing repo use "Setup · Repo settings" (one repo, several, or `all`) and add the workflows
   below to its default branch.
2. Details, and what can't be automated: [setup.md](setup.md).
3. `workflow_run` triggers only fire from files on the default branch, so fix and merge do
   nothing until the callers are there.

### ci (the repo's own CI)

Any build and test steps, with two fixed names: the **workflow** is named `ci` (fix and
merge listen for it) and the **job** is named `ci` (merge and the ruleset look for that check).

```yaml
name: ci
on:
  pull_request:
  push:
    branches: [main]
permissions:
  contents: read
jobs:
  ci:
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
# implement.yaml
name: "Agent · Implement queued issue"
on:
  issues:
    types: [labeled]
permissions:
  contents: write
  issues: write
  pull-requests: write
  id-token: write       # OIDC → Claude GitHub App token
jobs:
  implement:
    uses: tunnel49/loom/.github/workflows/implement.yaml@main
    secrets: inherit
```

```yaml
# fix.yaml
name: "Agent · Fix failed CI"
on:
  workflow_run:
    workflows: [ci]
    types: [completed]
permissions:
  contents: write
  issues: write
  pull-requests: write
  actions: read         # read ci's failed logs
  id-token: write
jobs:
  fix:
    uses: tunnel49/loom/.github/workflows/fix.yaml@main
    secrets: inherit
```

```yaml
# chat.yaml
name: "Agent · Answer @claude"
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
  chat:
    uses: tunnel49/loom/.github/workflows/chat.yaml@main
    secrets: inherit
```

```yaml
# merge.yaml (runs no model, so no secrets)
name: "Agent · Merge approved PR"
on:
  pull_request_review:
    types: [submitted]
  workflow_run:
    workflows: [ci]
    types: [completed]
  pull_request:
    types: [closed]
permissions:
  contents: write       # merge
  pull-requests: write
  issues: write         # loom:* labels
  checks: read          # ci's result on the head commit
jobs:
  merge:
    uses: tunnel49/loom/.github/workflows/merge.yaml@main
```

```yaml
# pr-title.yaml (title, description headings and footers, and linked issue; ADR 0011)
name: "Check · PR title"
on:
  pull_request:
    types: [opened, edited, synchronize, reopened]
jobs:
  pr-title:
    uses: tunnel49/loom/.github/workflows/pr-title.yaml@main
    permissions:
      pull-requests: read
      issues: read
```

The workflow names follow [conventions.md](conventions.md#workflow-names) (`Group · What it does`); fix and merge listen for the
workflow named `ci`, so keep that one as is.

Optional inputs: fix `max_attempts` (default 3); merge `merge_method` (default `squash`) and
`ci_check` (default `ci`).

## Day to day

| You want to | Do this |
|---|---|
| Get something built | Write an issue with clear acceptance criteria, add `loom:queued` |
| Ask about or change a PR | Comment `@claude ...` on it (or in an inline comment or review body) |
| Explore an idea before queueing it | Comment `@claude ...` on the issue; chat answers and may push a `chat/issue-N-*` branch |
| Ship an implement PR | Approve it. The merge agent squash-merges once ci is green on that commit; the PR description becomes the commit message |
| Stop work on a ticket | Remove `loom:working` (fix stops); cancel a running implement in Actions |
| Merge by hand | Merge as usual; merge's `tidy` job still clears the labels |

Things to know:

- **Approve last.** Any push after your approval (fix, chat, you) needs a new approval.
- **Watch for questions.** If an issue is too vague, implement posts questions as an issue comment
  and stops; the issue then goes `loom:stuck`.
- **One agent per ticket.** Runs queue per issue or PR. A third `@claude` while one runs and one
  waits cancels the waiting one.
- **Merges don't start `push` workflows.** ci on `main` and any deploy won't run for merge's
  merge (ADR 0005).

## When a ticket is stuck

`loom:stuck` means an agent gave up and the ticket waits for you. The comment on the issue
says which agent and links the run.

```mermaid
flowchart TD
    s(["loom:stuck"]) --> who{"Which agent?"}
    who -- "implement: no PR opened" --> s1["Read its questions or run log<br/>Clarify the issue"]
    s1 --> s2["Delete any leftover implement/N-* branch<br/>Remove loom:stuck"]
    s2 --> s3["Add loom:queued again"]
    who -- "fix: PR still red" --> d1{"How to fix?"}
    d1 -- "with Claude" --> d2["@claude on the PR<br/>(it can edit but not run tests;<br/>ci checks the push)"]
    d1 -- "yourself" --> d3["Push a fix to the branch"]
    d2 & d3 --> d4["ci green → approve<br/>the merge agent merges and clears all loom:* labels"]
    who -- "give up" --> g["Close the PR and the issue,<br/>remove loom:* labels"]
```

Re-adding `loom:working` alone does not give fix more tries: its attempt comments on the PR
still count. To restart fix anyway, delete those "fix attempt" comments, swap
`loom:stuck` for `loom:working`, and re-run the failed ci run.

## Checking on things

- Each ticket has one **"Loom runs"** comment on the issue, posted when implement starts.
  implement and fix add a line to it per run, with a link to the Actions run and then the
  outcome (PR opened, fix pushed, stuck). Tap the link to watch a run live. GitHub sends a
  notification when the comment is created, not when a line is added.
- Each run writes a short summary on its Actions run page (why it skipped, what it pushed, or
  Claude's final error such as an expired token).
- Claude's full transcript is not printed, because Actions logs are public.
- An auth error (401) means the OAuth token expired: regenerate it with `claude setup-token` and
  update the org secret (ADR 0003).

## Testing changes to the setup scripts

`tests/run.sh` runs `repo-setup` and `planning` against a fake GitHub (`tests/fake-gh/gh`,
serving `tests/fixtures/org.json`): no token, no network, under a minute. Each test plays a
whole run: the Plan with the readonly token, which can't see a repo's merge settings or a
ruleset's bypass list, then Apply with the flow App's token, held to the plan's `PLAN_SHA` as
ops.yaml does (every change but those listed with `change_unsealed`, such as the project items
intake also adds). Most also plan a second time and expect no changes.

- `tests/run.sh` runs every test; `tests/run.sh <name>` runs one (the run lists the names).
- `LOOM_ROOT=<other checkout> tests/run.sh` runs the same tests against older scripts, to check
  that a new test fails without its fix.
- The fake answers only the calls the scripts make. A new call fails with "fake gh has no …":
  add it to `tests/fake-gh/gh`, the way GitHub answers it, and note where that was seen.
- What the fake can't show: GitHub's own permission checks and validation beyond what it
  copies (see the top of `tests/fake-gh/gh`). A real run still has the last word.

## Name the changed lines that no test runs

`cmd/untested-lines` reads the profiles of `go test -coverprofile` and the diff of a pull request, and
names each changed line of Go code that no test runs, handling of errors included. It fails when there is
one. It runs neither the tests nor git. Spec: [untested-lines](../openspec/specs/untested-lines/spec.md).

Measure a module with `-coverpkg=./...`, so that a package that only others test counts, and run the
command for each module. The diff is the one of the whole repository, between `main` and the commit that
the tests ran on:

```sh
go test -coverpkg=./... -coverprofile=root.out ./...
(cd build && go test -coverpkg=./... -coverprofile=../build.out ./...)
git diff --text origin/main...HEAD > change.diff
go run ./cmd/untested-lines -diff change.diff -measured-by-itself build root.out   # the root
go run ./cmd/untested-lines -diff change.diff -module build -measured-by-itself . build.out   # build/
```

Make the diff with `--text`: a Go file that `.gitattributes` marks `-diff` or `binary` is otherwise written
as `Binary files … differ`, without its lines, and the command then fails and names the file.

Flags: `-root` (the repository's root, default `.`), `-module` (the module's folder, default `.`),
`-measured-by-itself` (the folder of another module that has its own run, with a `go.mod` of its own and not the measured module's folder; any number) and `-diff`. Every
other argument is a profile; give several when several jobs test the module.

- **What counts:** each changed line that holds code of a statement in a function. Comments, blank lines,
  lines that only open or close a block, signatures, declarations outside functions, `case` lines and
  `_test.go` files don't. A `main` that only calls `Main` of another package, alone or in `os.Exit`, doesn't.
- **No exemptions:** no list, setting or comment leaves code out. Write a test that runs the line. If none
  can, change the code so that the line goes, for example by moving what is there into a package that is tested.
- **`(not measured)`:** no profile has the line. Look for a build tag, the folder's name, a `go.mod` of its
  own or a `//line` comment.
- **What it doesn't see:** that a test runs a line doesn't mean that it checks anything there.
- **Where tests skip:** a test that needs gVisor, Podman or Temporal's server skips itself where that is
  missing, and its lines then show as untested.

## Hear a change's design

`go run ./cmd/design-page` turns the summary of a change's `design.md` into one web page that
plays it in one voice, with the text underneath. It is for a person at their own machine;
no step runs it, and it publishes nothing.

Install two programs on the `PATH`:

- `sherpa-onnx-offline-tts` from [sherpa-onnx **1.13.8**](https://github.com/k2-fsa/sherpa-onnx/releases/tag/v1.13.8),
  with the model [`kokoro-multi-lang-v1_0`](https://github.com/k2-fsa/sherpa-onnx/releases/download/tts-models/kokoro-multi-lang-v1_0.tar.bz2)
  unpacked in a folder. It has to be that release: from 2.0.0 on the program ignores `--kokoro-data-dir`,
  and 2.0.4 then leaves out every word that its own list lacks (such as "decides") without an error.
- `ffmpeg` with `libmp3lame`.

Start it from a checkout of loom:

```
KOKORO_MODEL=<the model's folder> go run ./cmd/design-page <design.md> <the pull request's address> <the page to write> [<the pull request's title>]
```

It speaks one sentence at a time (the model loads each time, so a long design takes minutes), and writes
the page only when the whole recording is made. `config/design-page.yaml` sets the narrator's voice and
pace (`narrator: {voice, pace}`; Heart and 1 when left out). A pace above 1 is faster. Voices are the model's English ones, by name (`af_heart`, `bm_lewis`, …).

The page's link to the pull request, and the page's own title, read as the pull request's title and number, such
as "docs: designs can be heard (#632)". The title is the fourth argument. Without it, or with an empty one, they read
as the repository and the number, such as `loom#632`. The address has to be that of a pull request on github.com,
or the command stops before it starts a program.

## Update dependencies

"Update · Dependencies" (`renovate.yaml`) runs Renovate every Monday. It opens a few pull requests in each repository
in `config/renovate.json5`: one with the small updates, one for GitHub's actions, one per new major version, and one with security
fixes. A new version waits 7 days, a security fix doesn't. It merges nothing.

**Run workflow** with "Only show what it would do" ticked writes nothing: the run's log says what it would open.

A tool pinned by hand is updated when its version and its SHA-256 are on two lines after each other, as `DENO_VERSION` and
`DENO_SHA256` are, and it has an entry under `customManagers`. Not updated: jq in the agent's image, the images named in Go code,
Go in tackler's `install-toolchain`, and what comes from npm.

## Score the pillars

`go run ./cmd/pillars` reads the pull requests that were merged, or closed without a merge, in the last seven days in
`loom`, `tackler`, `weave`, `temple`, `loom-e2e` and `dialekt`, and prints six metrics and the scores of the pillars. The
pillars are the nine principles of [hyper-agentic engineering](https://hyperagentic.org/#principles), in their order. All nine
are always shown, but four have no metric yet: such a pillar has no score, and says so. A pillar's score is the harmonic
mean of the scores of its measured metrics, and one measured metric is enough. The number beside the score is how many
measured metrics it rests on; when it is 1, a warning says that the score rests on one metric only. For an earlier week give the end of it, `go run ./cmd/pillars 2026-12-27T10:00:00Z`: the week is
the seven days before that time. Anything else as the end is refused before GitHub is asked.

The metric `The factory may change every file of it`, under `Expand span and batch by improving the machinery`, counts the merged
pull requests that change code: one is good when `policy.allow` in `config/sandbox/implement.yaml` matches every file it changes,
those in `openspec/` left out. The patterns mean what they mean when the factory checks a patch. The list is read from the
folder that the command is started in, which has to be the checkout's root, and it is today's list for an earlier week too, so
the score of a past week can differ from the one it had then. Without the file, or when it isn't a valid definition or allows no
file, the command is refused with the exit code 2, before GitHub is asked, and names the file. A change of the list doesn't move the
metric's mark of how it is counted.

It needs `GH_TOKEN`, a token that can read the six repositories, and `GITHUB_API_URL`
(`https://api.github.com`). When GitHub refuses a request or can't be reached it prints no numbers, says why on standard error
and ends with the exit code 1. A week takes about a hundred requests, so a workflow's token, which has 1,000 an hour for each
repository, is enough. 
### Send the scores to Grafana

`go run ./cmd/pillars --send` scores the week that ends now, prints it as above, and then sends it to Grafana in one request, as
OpenTelemetry's JSON over HTTP to `<GRAFANA_OTLP_URL>/v1/metrics`. Without `--send` nothing is sent. It needs the settings
`GRAFANA_OTLP_URL`, `GRAFANA_OTLP_USER` and `GRAFANA_KEY`, and when one is missing, or an end of the week is given, it is refused
at once with the exit code 2, before GitHub is asked: only the week that ends now can be sent, since Grafana takes no old numbers
after newer ones. The settings are not needed without `--send`.

When Grafana refuses the numbers, takes only some of them, or can't be reached, the scores are printed all the same, the reason
is on standard error, and the exit code is 1. The built command gives 2 for a wrong call and 1 for a refusal by GitHub or
Grafana; `go run` prints `exit status 2` and exits 1 itself, so `go run ./cmd/pillars --send` ends with 1 on any failure. The request is sent once; run the command again. Neither the key nor the user and key
as HTTP Basic encodes them are printed: `***` takes their place.

The gauges, each with the end of the week as its time:

| Gauge | Value | Attributes |
|---|---|---|
| `pillar_metric_good_cases` | the metric's good cases | `pillar`, `metric`, `counting` |
| `pillar_metric_all_cases` | all its cases | `pillar`, `metric`, `counting` |
| `pillar_metric_score` | its score, 1 to 5; none when it isn't measured | `pillar`, `metric`, `counting` |
| `pillar_score` | the pillar's score as printed; none without one | `pillar` |

`counting` is the mark of the way the metric is counted, a whole number beside the metric in `internal/pillars/score.go`
(`metricDefs`). It goes up by one whenever a change makes the same week give other numbers for that metric, so that a jump in a
score can be told from a better or worse week.

The rules are in [`openspec/specs/pillar-scores/spec.md`](../openspec/specs/pillar-scores/spec.md).
