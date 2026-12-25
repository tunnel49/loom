**Replaced by [0036](../0036-low-risk-merges-without-a-person/adr.md)**, 2026-12-24.

# An App merges the factory's own pull requests in factory repositories

**Decided:** in a repository on loom's list, a factory pull request is merged without a person's approval, by
an App that only merges, once a workflow in loom has found that every condition holds. Everyone else needs an
approval everywhere.

**For your change**
- A repository joins by hand: the list in loom, and the App installed on it. Never loom or tackler.
- What may be merged is decided in the workflow `factory-merge` and its spec. GitHub doesn't know the
  conditions, so each one has a test.
- Everything else still goes by [0005](../0005-merge-approved-prs/adr.md).

**Turned down**
- An exception from the approval for whole repositories: everyone with write access would skip it.
- A bypass for `tunnel49-loom-finalize`: its job handles the agent's patch.
- Updating a branch that is behind: the update is a commit nobody checked. The step is done again.

**Look again when** a review check has a record, or a repository that matters is to join.

**Evidence:** 2026-12-23, [the ways compared](https://github.com/tunnel49/weave/issues/38).
