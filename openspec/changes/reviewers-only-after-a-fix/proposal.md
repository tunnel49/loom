## Why

When the Step `fix` has put a pull request right, its agent says which findings are fixed, and none of the three reviewers is asked to
check that. The factory is to try one more that does, beside the three, for 50 rounds. Today that can't be set up: every definition in
`config/sandbox/` whose result is findings runs in every review, also in the first one, where there is no fix to check, and it goes on
until somebody removes it. Each of its runs costs as much as another reviewer's.

Task: [loom#1248](https://github.com/tunnel49/loom/issues/1248), part of [loom#1241](https://github.com/tunnel49/loom/issues/1241).

## What Changes

- A reviewer's definition can say that it runs only after a fix, for how many rounds, and on which issue in loom the rounds are counted:

  ```yaml
  after-fix:
    rounds: 50
    count-on: 1241
  ```

- After a fix, such a reviewer starts with the others until its rounds are used up. Then it stops by itself.
- The flows `build`, `task` and `review` leave it out.
- The count is a comment of the factory's on that issue, with a line for each round.
- No definition asks for it yet, so nobody sees a difference.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `pull-request-fix`
- `change-build`
- `sandbox-definition`

## Limits to hold to

- No file in `.github/` changes, and none in `config/sandbox/`. The job of a flow can already write comments on loom's issues with its own
  token, and on no other repository's.
- The round is written down before the reviewer is started, and its line is taken out again only when GitHub has said that it refused the
  start. The other way round, a comment that can't be written would let the reviewer go on without an end. When it isn't known whether
  the run was started, or the line can't be taken out, the round stays counted.
- Each fix pushes a commit of its own, so the repository and the commit tell one round from another. A line that is there already isn't written
  again.
- Reading the count is tried for at most 2 minutes, and so is writing a round down. After that the reviewer is left out of the round.
- The factory's comment counts as it stands, also when a person has edited it. So a person can correct the count, and deleting the comment
  starts it again.
- Nothing guards against two fixes that end at the same moment in two repositories. One or two rounds too many are accepted.
- Rounds are counted by the reviewer's name. If reviewers have a second definition for a sandbox by the time this is built, such as
  `review-rust.yaml`, `after-fix` is read from the one without a sandbox.
- The flows `build`, `task` and `review` run the same Activities in the same order, with results of the same form, so that one that is open
  in Temporal when this is merged can go on.

## Impact

- `build/`, `internal/definition` and `docs/factory-loop.md`.
- Tests that need Temporal's server skip themselves in the sandbox of the agent that builds this, and run in ci. Such a task is done when its
  test is written and compiles, and the agent's report says that it hasn't run.

By hand:

- Merge this while no flow `fix` is open in Temporal, since it may not be able to go on with the new code.
- The reviewer itself, with its definition, is a Task of its own.
