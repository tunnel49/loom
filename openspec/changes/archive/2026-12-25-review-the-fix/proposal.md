## Why

The flow `fix` has a pull request of the factory's put right, and ends as soon as the new commit is pushed. No AI reviewer looks
at that commit: the reviewers run only after a build, or when someone starts the flow `review` by hand with the commit's ID.
So whether the fix is one, or broke something else, is left to the person who approves the pull request. In a build the same
agent's code gets that look. In the first ten pull requests that three reviewers looked at, they found 22 faults that weigh
`block` or `soon`.

Task: [loom#726](https://github.com/tunnel49/loom/issues/726), part of [loom#169](https://github.com/tunnel49/loom/issues/169).

## What Changes

- After its step has pushed a commit, the flow `fix` runs the reviewers on that commit, as a build does after `implement`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `pull-request-fix`: adds "A fixed pull request is reviewed", and modifies "A flow has a Task's pull request fixed", which says
  today that no other step runs.

## Impact

- `build/` and `docs/factory-loop.md`. No workflow file changes.
- `BuildChange` in `build/` has all of it already: which repositories are reviewed, the reviewers from loom's definitions, their
  limit of 30 minutes each, and what the run page says of them. The flow `fix` is to use the same code, not a copy.
- The run of the step `fix` hands on the pull request and the commit it pushed in its artifact `pull-request`, as a run of
  `implement` does.
- A review's findings already become threads and a comment on the pull request whose newest commit it looked at. Nothing
  changes there.
- The reviewers aren't told what earlier reviews found. So a fault that is still there gets a new thread beside its old one,
  and so does a finding that a person has turned down and resolved.
- The flow takes longer by the reviews, one after the other. Three of them took 17 minutes on 2026-12-25, and there are four
  now. The repository's next flow waits for that long.
- The flow still runs once for each start. A review that finds something starts no other fix.
