# Issues and pull requests get onto the project without approval

**Decided:** the intake workflow adds every open issue and pull request of loom's repos to the Weave Project. An
issue without a Status gets Backlog, and one that an open pull request closes is In progress. A pull request is In
progress as a draft and In review once it is ready. Nobody approves its runs.

**For your change**
- An issue in loom is added when it is opened. Issues in other repos wait for the sweep, which GitHub starts
  only a few times a day.
- Pull requests of all repos are handled in the sweep and whenever the title check finishes on one in loom.
- An issue is In progress exactly while an open pull request closes it, and never In review. Without one it goes back
  to Backlog, also when a person set In progress. intake changes no other Status that is set on an issue.
- A pull request's Status always follows its draft state.
- What kind of pull request it is goes in the Project's field `PR kind`, worked out from the files it changes. The kinds
  are a list in `config/planning.json`, since they follow from how we work, not from the factory. The field informs
  people, and nothing may merge because of it.
- Its App can edit the whole Project and every issue: GitHub has nothing narrower for the Project, and undoes a Status
  set by whoever can't write the issue. So its key is open to `main` only, and no text from an issue or pull request
  reaches a command.
- The Project's own "Auto-add" and "Item added" workflows stay off.

**Turned down**
- Leaving it to planning: it waits for an approval, so new issues were missing.
- GitHub's "Auto-add to project": covers one repo, skips what is there already, and is set only by hand.
- `pull_request_target` to start on a pull request: GitHub blocks it by default since December 2026.
- Leaving an issue's Status to GitHub, which documents that it follows linked pull requests: on 2026-12-25 it didn't on
  ours, and it would use In review for issues too.
- Labels for the kind of a pull request: every repository needs its own, and the board is where people look.

**Look again when** an event in the other repos can start it, or Tackler takes over the Project's items.

**Evidence:** 2026-12-10, amended up to 2026-12-24, [the first version in full](evidence.md).
