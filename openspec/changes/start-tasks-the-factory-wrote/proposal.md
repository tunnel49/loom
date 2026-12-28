## Why

The factory makes Tasks from a Story, and these are the Tasks it is meant to work on. Today it refuses each of them. A Step works on an issue
only when the last one to write it has Write in loom, and the factory files its Tasks as `github-actions[bot]`, which has no role there.

On 2026-12-28 the factory split [loom#975](https://github.com/tunnel49/loom/issues/975) into Tasks. The designs of three of them stopped before
their agent started ([run](https://github.com/tunnel49/loom/actions/runs/52350905359)):

```text
prepare: tunnel49/loom#996 was last written by github-actions, whose role in tunnel49/loom can't be read: GitHub answered 404 Not Found: github-actions is not a user
```

So far somebody got past this by editing each Task by hand, for example by adding a line that says it was looked through. Such a line shows
nothing about the text.

Task: [loom#1007](https://github.com/tunnel49/loom/issues/1007), part of [loom#471](https://github.com/tunnel49/loom/issues/471).

## What Changes

- Every Step works on an issue in loom that `github-actions[bot]` opened and whose text and title nobody has changed since.
- Once anybody has changed the text or the title, the rule of today holds: the last one to write the issue needs Write in loom, or the Step stops
  before its agent starts and the log names them. That also goes for an issue with a stranger's text that a job changed afterwards.

## Why that name is enough in loom

`github-actions[bot]` is what a workflow writes as when it uses its job's own token. In loom every workflow is loom's, so an issue that this name
opened, and that nobody has changed, holds only what the factory wrote. In another repository the workflows aren't loom's, and the name says nothing.

That the name was the last to change an issue isn't enough. A job that renames an issue leaves its text as it was, and that can be a stranger's. So
the exception isn't the one for sub-issues (`factoryWrote` in `internal/prepare/subissues.go`), which asks only who wrote last.

The text of a Task that the factory files comes from an agent that was given a Story last written by someone with Write, and what the factory or
someone with Write wrote below it. A person still approves every design and every build.

## Limits to hold to

- The exception takes all three: `github-actions[bot]` opened the issue, its text was never edited, and it was never renamed. An edit or a new title by
  anybody ends it, `github-actions[bot]` included.
- For every other issue only the last one to write it counts, as today, and who that is is found as today.
- The issue has to be in the repository of the run, `GITHUB_REPOSITORY`, which is loom. `REPOSITORY` names the issue's.
- GitHub's GraphQL API, which `internal/prepare/issue.go` asks, gives this user the login `github-actions`, without `[bot]`, and the `__typename`
  `Bot`. An account with the login `github-actions` that isn't a `Bot` isn't the factory.
- The stand-in for GitHub in `internal/prepare/githubtest` has to answer for the issue as GitHub does. Today it gives an issue's writers no
  `__typename`, and would give the login with `[bot]` in it.
- What is refused today for any other writer is still refused, with the message it has today. That goes for every other App, for
  `github-actions[bot]` in another repository, and for `github-actions[bot]` as the last to change an issue in loom that isn't covered above.
- Who may start a Step, which Tasks a Flow starts, and which comments and sub-issues an agent is given stay as they are.
- A test runs every line of Go that changes.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-sandbox`: modifies "Only an issue from someone with Write in loom reaches the agent". Its text gets the exception, and it gets five
  scenarios. The five that it has stay as they are.

## Impact

- `internal/prepare`, `docs/sandbox.md` and `docs/factory-loop.md`.
- Nobody has to touch a Task before the factory works on it. It still doesn't start by being filed: somebody sets the label `loom:active` or fills
  in the form.

By hand:

- Decision record 0007 says that Write in loom is what it takes to be the last to write a Step's issue. It gets a line on this exception in a pull
  request of its own.
- The comment at the top of `.github/workflows/sandbox.yaml`, and the description of the input `issue` there and in
  `.github/workflows/build.yaml`, name only someone with Write. The factory's agent can't change workflows.
- Once this is on `main`, start the design of [loom#996](https://github.com/tunnel49/loom/issues/996) without editing it first. It is written.
