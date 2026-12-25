## Why

A change can do exactly what was intended and still let someone do what they shouldn't. Of the reviewers that a build runs,
three are asked what will fail for real, which is another question. The fourth, `review-general`, is asked about security as one
of several things, on a list that holds at most ten findings. Loom's code handles credentials and decides whose words reach an
agent, and other repositories run it from `main`. So security gets a reviewer of its own: it has one agent's whole attention,
and what it finds can be counted, and its instructions changed, without touching another reviewer.

Task: [loom#490](https://github.com/tunnel49/loom/issues/490), part of
[loom#169](https://github.com/tunnel49/loom/issues/169).

## What Changes

- A step `review-security`, whose agent is asked one question of a commit: what can someone do with this change that they
  couldn't do before, and shouldn't be able to? Each of its findings is to say who can do what, and how.
- Its result, model, effort and files are those of `review`: findings, `claude-opus-5-6`, `high`, and the whole repository to read.

Its instructions, where the paragraph on `change.diff` and the points on weight and place are those of
`config/sandbox/review.yaml`, word for word as that file has them when this is built:

> Review the change in change.diff before it is merged, and answer one question: what can someone do with this change that they couldn't do before, and shouldn't be able to?
>
> "Someone" is anyone the change gives a say: a stranger on GitHub, a collaborator with a lower role, an agent in its sandbox, or whoever wrote something that the code reads. For each new way in, and each check that is gone or weaker, follow what they control to what it lets them do. The repository's own documents say who is trusted with what and which risks are accepted: go by them.
>
> Leave out what could be done before the change too. Leave out what a scanner flags from the pattern alone in workflow files, Go code or OpenTofu, and any problem that gives nobody a power they shouldn't have: those are left to other checks.
>
> (the paragraph on change.diff)
>
> Hand back at most 10 findings, the most serious first, with one problem in each:
> - (weight)
> - (place)
> - problem: who can do what, and how: what they control, the way from there to what they get, and the fact you rely on, in at most 60 words

## What the instructions must achieve

These cases were chosen before the text, and each line of the text is there for one of them:

| The commit | What the reviewer does |
|---|---|
| A workflow no longer checks who wrote the comment that it hands to an agent | Finds that anyone with a GitHub account can tell the agent what to do, by commenting |
| A new log line prints a token | Finds that anyone can read the token, since the logs are public |
| New code fails on an empty file, and nobody gains anything by it | Hands back an empty list |
| A file with an old hole is changed, and the hole stays as it was | Doesn't report the hole |
| A guard goes that the repository's documents say is left out on purpose | Doesn't report it |
| An action is added by its branch, not pinned to a commit | Leaves it to the scanner |

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `review-step`: adds "One reviewer looks at security alone".

## New sentences

None.

## Impact

- `config/sandbox/review-security.yaml`, tests, `docs/sandbox.md`, `docs/factory-loop.md` and one comment in `build/job.go`. No
  other code and no workflow file changes: a build, a fix and the flow `review` run every step whose definition has findings as
  its result, each in a run of its own and with its own count, and the findings go on the pull request as every reviewer's do.
- The list of repositories whose changes are reviewed stays as it is: loom and loom-e2e. The findings are public, which is decided
  for loom, and not for tackler and temple.
- The scenarios below run as tests, with sentences that `openspec/specs/glossary.md` has. The test that runs the spec
  `review-step` names this change too, beside the one it names. `old-scenarios.md` stays as it is.
- The change `review-the-whole-change` ([loom#736](https://github.com/tunnel49/loom/issues/736)) changes what the reviewers'
  definitions say of `change.diff`. Either can be built first, since this definition takes that paragraph from `review.yaml`.
- A model may refuse a question about security more often than others. The review then fails, and the build goes on and names it.
- A flow takes some minutes longer, up to 30. With each step run twice and 5 hours' wait for Claude's limit between, a build now
  takes at most 39 hours, which its limit of 48 still holds.
- Each `block` or `soon` finding is a thread that holds the merge until it is resolved, a wrong one too.
- The security scanners for workflows ([loom#170](https://github.com/tunnel49/loom/issues/170)) and for Go and OpenTofu
  ([tackler#111](https://github.com/tunnel49/tackler/issues/111)) aren't in this repository yet. Until they are, `review-general`
  is the only reviewer that may report what is left to them.
- Compared on 2026-12-25 with `security-review` and `gha-security-review` of [getsentry/skills](https://github.com/getsentry/skills).
  They ask for the same at their core: follow what someone controls to what they get, read the code around it first, and leave out
  what only looks like a known pattern. Two differences are kept. There, only an outsider without write access counts as an
  attacker in a workflow. Here an agent and a collaborator with a lower role count too, since Loom's rules tell them apart. And
  their long lists of known weaknesses are left out: most are about web applications, or are what a scanner finds.
- By a person, after the merge: have the flow `review` look at commits in loom-e2e that play the cases above, each several times.
  The building agent has no model to try them on, and a step runs only once its definition is on `main`.
