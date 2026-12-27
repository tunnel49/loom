## Why

A reviewer gets `change.diff`, which holds what the reviewed commit changed from its parent. For a build that is the whole
change, since a build makes one commit. After the step `fix` it is the fix alone, while the reviewer is still told what the whole
change was meant to do. A fault that the fix left alone, or that it repaired in one of two places, isn't in what the reviewer
is shown, so it is likely to go unreported. The review of
[PR 735](https://github.com/tunnel49/loom/pull/735#discussion_r5055423378), which has fixes reviewed, found this. The factory is
soon to resolve a finding's thread once it has fixed it, and then only this second review shows that it didn't.

Task: [loom#736](https://github.com/tunnel49/loom/issues/736), part of [loom#169](https://github.com/tunnel49/loom/issues/169).

## What Changes

- `change.diff` holds everything that the pull request changes: from the commit where it left `main` to the reviewed one.
- For a commit that is on `main` itself it stays what that commit changed.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `review-step`: modifies "The review step reads one commit and what it changed".

## Impact

- `internal/prepare`, the test steps in `internal/act` that run this spec, the reviewers' definitions in `config/sandbox/`, which say
  what `change.diff` is, and `docs/sandbox.md`. No workflow file changes.
- The prepare job's checkout holds the reviewed commit and its parent alone, and no `main`. `GET
  /repos/{owner}/{repo}/compare/main...{commit}` gives the commit where they parted as `merge_base_commit.sha`. For a commit on
  `main` that is the commit itself. The job has `GH_TOKEN` for GitHub's API already.
- `git fetch --depth=1 origin <commit>` in the checkout then gets that commit. All repositories are public, so it needs no sign-in.
- When `main` was merged into the pull request, the two part at the newest commit of `main` that was merged. So the diff holds
  nothing that came from `main`.
- The scenarios below run as tests. The sentences they need are in `openspec/specs/glossary.md` with this proposal.
- The reviewers read more after a fix than today, and as much as they did after the build.
