## Why

In a repository whose Tasks are signed, such as [dialekt](https://github.com/tunnel49/dialekt), a Task is approved together with its change to
the specifications, and its pull request has to bring that change with the code. Nothing puts it there. The agents are told the approved change
as text, so somebody copies it into `dialekt/spec/` by hand, and what ends up in the pull request need not be what was approved. In the sandbox
`rust` the agent can also edit the specifications that its work is measured by.

`dialekt put` writes an approved change into the specifications. With it, the factory can do this itself.

Task: [loom#1237](https://github.com/tunnel49/loom/issues/1237), part of [loom#1200](https://github.com/tunnel49/loom/issues/1200).

## What Changes

- The agents of `implement` and `fix` and the reviewers find the approved change in the specifications when they start, and are told that there
  is nothing to copy. A change that doesn't fit stops the Step before that.
- The pull request brings the specifications as `dialekt put` wrote them. `finalize` puts the same change in again on its own checkout, so nothing
  of them comes from the sandbox.
- The agents of `implement` and `fix` can read the specifications and not change them. In a Go repository that goes for all of `dialekt/`, which
  they don't find at all today.
- When a Task is approved again while its pull request is open, the Step `fix` brings the specifications there to the newest approval. That
  alone is reason enough for it to run.

## Where the change is put in

Always into the files of a commit on `main`, and never into those of a pull request. For `implement` that is the Step's own commit. For
`fix` and a review it is the commit where the pull request left `main`. So a change is never put in twice, and one from an earlier approval
is gone from `dialekt/spec/` when a newer one comes. From there, all of `dialekt/spec/` goes into the Step's files, and every other file that
the program added, changed or took away. Those are "the files that the change gives": loom doesn't read dialekt's format itself.

## What the jobs get

The workflow lines that hand these over are written by a person (see Impact). The code relies on these names:

| Job | Name | What it is |
|---|---|---|
| `prepare`, `finalize` | `PUT_CHANGE`, in the environment | The path of a program that runs `dialekt put`; empty when there is nothing to put in. It is started in the root of a repository's files with two arguments, the number of the Task and the absolute path of a file with the approved change, and changes the files there. When the change doesn't fit, its exit code isn't 0, and dialekt's message is on its standard error |
| `prepare` | `approved-change`, an output of the job's step `seal` | The SHA-256, in hex, of what `prepare` hands on for `finalize` to put in. Set only for a Step that hands back a patch and whose copy has a change |
| `finalize` | `APPROVED_CHANGE`, in the environment of the part that checks the patch | That SHA-256 |

What `prepare` hands on holds the approved text and the commit on `main` that it goes into. It is encrypted, and the act job passes it on
unchanged, as it does with `change.md.sealed`.

## Limits to hold to

- `finalize` never asks for the signed copy itself: by then, a newer one may be there.
- No file in `.github/` changes, and no test asks for the new workflow lines, since they come after the agent's work.
- What is asked of the agents in the `instructions` in `config/sandbox/` stays as it is.
- The approved change may give files that the Step's policy doesn't allow. The policy is for the agent's patch alone.

## What to know when building it

- In a definition, an exception can't close a file below a folder that is open as a whole (spec `sandbox-definition`). So
  `!/dialekt/spec/` after `/dialekt/` does nothing, and neither does naming a file that the change gives below an open folder.
- The agent can delete and rename what is in a folder that is open as a whole, whatever the mode of the file.
- `prepare` finds out already where a reviewed commit left `main`, and fetches that commit, for `change.diff`. The checkout in `finalize` holds only
  the Step's commit, and the part that checks the patch has no token for GitHub. The repositories are public, so the fetch needs none.
- Tests use a stand-in for the program. Those that start the agent's container skip themselves in the sandbox of the agent that builds this,
  and run in ci. Such a task is done when its test is written and compiles, and the agent's report says that it hasn't run.

## Capabilities

### New Capabilities

- `approved-change`

### Modified Capabilities

- `implement-step`
- `fix-step`
- `step-result`

## Impact

- `internal/prepare`, `internal/act`, `internal/finalize`, what they use to open files to the agent, the definitions of `implement` and `fix` in
  `config/sandbox/`, and `docs/`.
- **By a person, in the pull request that builds this and before its merge:** the workflow lines and the new action in `design.md`, and the
  headers of `sandbox.yaml` and `finalize.yaml`, which say what those jobs do. The action is the one place that names dialekt's version and knows
  how to call it. If the lines are missing, every Step with an approved change stops and says so.
- **After the merge, by hand:** build a dialekt Task with a change. Its pull request has the change in `dialekt/spec/` as `dialekt put` writes it,
  and dialekt's ci accepts it with no correction. Then approve a Task again while its pull request is open, and start the flow `fix`.
- **What somebody changed in `dialekt/spec/` of an open pull request by hand** is gone after the next `fix`, unless it was approved.
- **What stays of an earlier approval:** a file outside `dialekt/spec/` that only that one gave, and all of its change when the newest approval has none.
  A person takes that out of the pull request.
- **A score falls.** `The factory may change every file of it` goes by the files that the agent may change, so a pull request that brings a file in
  `dialekt/spec/` no longer counts as good there. Changing how it counts isn't part of this.
