# New issues get onto the project without approval

**Decided:** the intake workflow adds every open issue of loom's repos to the Weave Project, and gives it the
Status Backlog if it has none. Nobody approves its runs.

**For your change**
- An issue in loom is added when it is opened. Issues in other repos wait for the sweep, which GitHub starts
  only a few times a day.
- intake never changes a Status that is set.
- Its App can edit the whole Project, since GitHub has nothing narrower. So its key is open to `main` only,
  and no text from an issue reaches a command.
- The Project's own "Auto-add" and "Item added" workflows stay off.

**Turned down**
- Leaving it to planning: it waits for an approval, so new issues were missing.
- GitHub's "Auto-add to project": covers one repo, skips issues that exist, and is set only by hand.

**Look again when** an event in the other repos can start it, or Tackler takes over the Project's items.

**Evidence:** 2026-12-10, amended up to 2026-12-23, [the first version in full](evidence.md).
