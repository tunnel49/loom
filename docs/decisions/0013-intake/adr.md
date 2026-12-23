# Issues and pull requests get onto the project without approval

**Decided:** the intake workflow adds every open issue and pull request of loom's repos to the Weave Project. An
issue without a Status gets Backlog. A pull request is In progress as a draft and In review once it is ready.
Nobody approves its runs.

**For your change**
- An issue in loom is added when it is opened. Issues in other repos wait for the sweep, which GitHub starts
  only a few times a day.
- Pull requests of all repos are handled in the sweep and whenever the title check finishes on one in loom.
- intake never changes an issue's Status that is set. A pull request's Status always follows its draft state.
- Its App can edit the whole Project, since GitHub has nothing narrower. So its key is open to `main` only,
  and no text from an issue or pull request reaches a command.
- The Project's own "Auto-add" and "Item added" workflows stay off.

**Turned down**
- Leaving it to planning: it waits for an approval, so new issues were missing.
- GitHub's "Auto-add to project": covers one repo, skips what is there already, and is set only by hand.
- `pull_request_target` to start on a pull request: GitHub blocks it by default since December 2026.

**Look again when** an event in the other repos can start it, or Tackler takes over the Project's items.

**Evidence:** 2026-12-10, amended up to 2026-12-23, [the first version in full](evidence.md).
