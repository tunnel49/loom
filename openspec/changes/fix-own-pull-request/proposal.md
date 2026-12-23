## Why

When something is wrong with a pull request that the factory opened, nothing in the factory can go on with it. Somebody
finishes the code by hand, or closes it and starts over. In
[loom PR 499](https://github.com/tunnel49/loom/pull/499), a test that the agent wrote failed in ci, where the agent
couldn't see it, and it was put right by hand.

Task: [loom#459](https://github.com/tunnel49/loom/issues/459), part of
[loom#453](https://github.com/tunnel49/loom/issues/453).

## What Changes

- A step `fix` in the sandbox. It works on the newest commit of a pull request that the step `implement` opened, and its
  agent is told what people with Write in loom have written on the pull request since that commit.
- Its patch becomes one more commit on the same pull request.

The step's definition is `config/sandbox/fix.yaml`. It opens the same files as `config/sandbox/implement.yaml`, and its
instructions are, word for word:

> The change below is already built in this repository, and something is wrong with it. Put right what is said about it after the change, and have tests that show it.

## Capabilities

### New Capabilities

- `fix-step`: which pull request the fix step works on, and what its agent is told.

### Modified Capabilities

- `step-result`: modifies "A step on an issue ends in a pull request" and "Pushed only to the step's own branch", and adds
  "A fix goes to the pull request it fixes".

## Impact

- `config/sandbox/`, `internal/prepare`, `internal/finalize`, and `internal/definition` if the definition is to say that
  its step works on a pull request. A definition with a name it doesn't know is refused.
- It is built after `propose-changes` and `report-on-the-pull-request`. The first requirement modified here is written
  as `propose-changes` leaves it.
- No workflow file changes. `sandbox.yaml` takes the step, the repository, the issue, and `refs/pull/<number>/head` or a
  commit's ID as the commit. The step is used only once a Temporal flow starts it, which is
  [loom#536](https://github.com/tunnel49/loom/issues/536) and not part of this change.
- The prepare job checks that commit out in `COMMIT_DIR`, where git gives its ID, and finalize gets the same ID.
- The pull request is the open one whose head is that commit. Finalize opens its pull requests as
  `tunnel49-loom-finalize[bot]`, from a branch `<step>/<issue>-<slug>`.
- The prepare job's token has only `contents: read` and `issues: read`. Tried on loom, loom-e2e and tackler, which are
  public: it reads pull requests, their comments, reviews and review comments, over REST and GraphQL. Asked for the role
  of an App's user, `GET /repos/{owner}/{repo}/collaborators/{user}/permission` answers 200 with the role `none`.
- GraphQL gives the last editor of a comment, a review and a review comment, as it does for an issue. REST doesn't.
- What `issue.md` holds is what the agent is told, and the act job shows it in its log as it is. So the act job doesn't
  change.
- Finalize's token may read and write the repository's contents and pull requests, and nothing else.
- The workflow `factory-merge` merges only a commit whose parent is on `main`, so a fixed pull request waits for a
  person. That is to stay so in this change.
- What failed in ci is not told yet. That is [loom#483](https://github.com/tunnel49/loom/issues/483).
- `docs/sandbox.md` and `docs/factory-loop.md`.
