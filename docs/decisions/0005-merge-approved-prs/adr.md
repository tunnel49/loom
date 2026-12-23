# The merge agent merges, not GitHub's auto-merge

**Decided:** loom's merge workflow merges an implement pull request when an operator's latest review
approves its head commit and ci passed on that commit.

**For your change**
- A push after the approval needs a new approval.
- merge checks approval and ci itself, so it is safe in a repo without branch rules.
- It closes the issue and clears the `loom:*` labels in the same job, since its merge starts no other
  workflow.
- For the same reason a `push` workflow on `main` doesn't run after it. A repo that has to deploy on merge
  needs an App's token there.

**Turned down**
- GitHub's auto-merge: enabled from a workflow it starts no follow-up run to clear the labels, and in a
  repo without rules it merges at once, unreviewed.

**Look again when** the factory merges changes that no person approved.

**Evidence:** 2026-12-09, [what auto-merge does here](evidence.md).
